package update

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestTask(t *testing.T) {
	text, err := task{User: "S-1-5-21-1", Program: `C:\A & B\orrery-desktop.exe`, Arguments: UnattendedCommand}.xml()
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Security string `xml:"RegistrationInfo>SecurityDescriptor"`
		Level    string `xml:"Principals>Principal>RunLevel"`
		Program  string `xml:"Actions>Exec>Command"`
	}
	if err := xml.Unmarshal([]byte(strings.Replace(text, "UTF-16", "UTF-8", 1)), &got); err != nil {
		t.Fatal(err)
	}
	// The owner may read and start it, and nobody else but an administrator
	// may do anything.
	if got.Security != "O:BAG:BAD:P(A;;FA;;;SY)(A;;FA;;;BA)(A;;GRGX;;;S-1-5-21-1)" || got.Level != "HighestAvailable" || got.Program != `C:\A & B\orrery-desktop.exe` {
		t.Errorf("%+v", got)
	}
}
