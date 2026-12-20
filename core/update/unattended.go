package update

import (
	"bytes"
	"encoding/xml"
	"errors"
	"text/template"
)

// An unattended update is one the owner starts from a phone. Windows would ask
// for permission at the PC, where nobody is, so the owner gives it once, ahead
// of time. Windows then keeps a task that updates Orrery with administrator
// rights. Every program of the owner's may start it, so it takes no input: it
// only ever installs the newest signed release, if that is newer than the one
// that is there.
const updateTask = "Orrery Update"

// UnattendedCommand is what the task runs, as an argument of orrery-desktop.exe.
const UnattendedCommand = "update"

var (
	// ErrNotFinished means an unattended update ended without a new version.
	ErrNotFinished  = errors.New("the update did not finish. Try again, or update at the PC")
	errNothingNewer = errors.New("there is no update to install")
	errNotInstalled = errors.New("Orrery is not installed. Run OrrerySetup")
)

// task describes the task to Windows.
type task struct {
	// User is the owner's SID.
	User, Program, Arguments string
}

// Only an administrator may change the task. The owner may read and start it.
// The priority is that of a program somebody opens, which tasks do not have.
var taskXML = template.Must(template.New("task").Funcs(template.FuncMap{"x": escapeXML}).Parse(`<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.4" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Author>Orrery</Author>
    <Description>Installs the newest signed release of Orrery when its owner asks for it from a phone. Orrery's settings turn this off.</Description>
    <SecurityDescriptor>O:BAG:BAD:P(A;;FA;;;SY)(A;;FA;;;BA)(A;;GRGX;;;{{x .User}})</SecurityDescriptor>
  </RegistrationInfo>
  <Principals>
    <Principal id="Owner">
      <UserId>{{x .User}}</UserId>
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>HighestAvailable</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <ExecutionTimeLimit>PT30M</ExecutionTimeLimit>
    <Priority>5</Priority>
  </Settings>
  <Actions Context="Owner">
    <Exec>
      <Command>{{x .Program}}</Command>
      <Arguments>{{x .Arguments}}</Arguments>
    </Exec>
  </Actions>
</Task>
`))

func escapeXML(s string) (string, error) {
	var b bytes.Buffer
	err := xml.EscapeText(&b, []byte(s))
	return b.String(), err
}

func (t task) xml() (string, error) {
	var b bytes.Buffer
	err := taskXML.Execute(&b, t)
	return b.String(), err
}
