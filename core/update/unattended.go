package update

import (
	"bytes"
	"encoding/xml"
	"errors"
	"text/template"
	"time"
)

// Job is something that needs administrator rights and that the owner may start
// from a phone. Windows would ask for permission at the PC, where nobody is, so
// the owner gives it once, ahead of time. Windows then keeps a task for each job.
// Every program of the owner's may start it, so a job takes no input: it only
// ever does the one thing it is for.
type Job struct {
	// Command is what the task runs, as an argument of orrery-desktop.exe. The
	// folder for the job's files has the same name.
	Command string
	task    string
	about   string
	// patience is how long the job may take.
	patience time.Duration
	// closes means that the job closes Orrery when it goes well.
	closes bool
}

// The jobs that a phone may start.
var (
	// UpdateJob updates Orrery to the newest signed release.
	UpdateJob = Job{Command: "update", task: "Orrery Update", patience: 5 * time.Minute, closes: true,
		about: "Installs the newest signed release of Orrery when its owner asks for it from a phone. Orrery's settings turn this off."}
	// RestartEngineJob restarts the streaming engine.
	RestartEngineJob = Job{Command: "restart-engine", task: "Orrery Streaming Restart", patience: 4 * time.Minute,
		about: "Restarts the streaming engine when its owner asks for it from a phone. Orrery's settings turn this off."}
	// UpdateEngineJob updates the streaming engine to the newest version that
	// Orrery is tested with.
	UpdateEngineJob = Job{Command: "update-engine", task: "Orrery Streaming Update", patience: 25 * time.Minute,
		about: "Installs the newest tested version of the streaming engine when its owner asks for it from a phone. Orrery's settings turn this off."}

	jobs = []Job{UpdateJob, RestartEngineJob, UpdateEngineJob}
)

var (
	// ErrNotFinished means that a job took too long.
	ErrNotFinished = errors.New("this did not finish. Try again, or do it at the PC")
	// ErrNothingNewer means that the newest version is installed.
	ErrNothingNewer = errors.New("there is no update to install")
	// ErrNotInstalled means that this is a copy of Orrery that somebody only
	// downloaded.
	ErrNotInstalled = errors.New("Orrery is not installed. Run OrrerySetup")
)

// asError turns what a job wrote about its end into the error it was.
func asError(text string) error {
	for _, known := range []error{ErrOffline, ErrNotGenuine, ErrRestart, ErrBusy, ErrNothingNewer} {
		if text == known.Error() {
			return known
		}
	}
	return errors.New(text)
}

// task describes the task to Windows.
type task struct {
	// User is the owner's SID.
	User, Program, Arguments, About string
}

// Only an administrator may change the task. The owner may read and start it.
// The priority is that of a program somebody opens, which tasks do not have.
var taskXML = template.Must(template.New("task").Funcs(template.FuncMap{"x": escapeXML}).Parse(`<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.4" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Author>Orrery</Author>
    <Description>{{x .About}}</Description>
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
