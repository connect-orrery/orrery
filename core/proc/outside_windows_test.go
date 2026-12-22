package proc

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestMain also is the program that TestRunOutside starts.
func TestMain(m *testing.M) {
	if os.Getenv("ORRERY_TEST_PROGRAM") == "" {
		os.Exit(m.Run())
	}
	if code, ok := RunOutside(); ok {
		os.Exit(code)
	}
	in, _ := io.ReadAll(os.Stdin)
	fmt.Fprintf(os.Stderr, "marked: %q", os.Getenv(wentOutside))
	fmt.Printf("contained: %v, arguments: %q, input: %s", contained(), os.Args[1:], in)
	os.Exit(7)
}

// It holds wherever the tests run. From inside a packaged app it shows that the
// program leaves it.
func TestRunOutside(t *testing.T) {
	t.Logf("this test runs inside a packaged app: %v", contained())
	cmd := exec.Command(os.Args[0], "add", "two words", `a "quote"`)
	cmd.Env = append(os.Environ(), "ORRERY_TEST_PROGRAM=1")
	cmd.Stdin = strings.NewReader("schöne Grüße")
	var problems strings.Builder
	cmd.Stderr = &problems
	out, _ := cmd.Output()
	if want := `contained: false, arguments: ["add" "two words" "a \"quote\""], input: schöne Grüße`; string(out) != want {
		t.Errorf("got  %s\nwant %s", out, want)
	}
	if problems.String() != `marked: ""` {
		t.Errorf("stderr: %s", problems.String())
	}
	if code := cmd.ProcessState.ExitCode(); code != 7 {
		t.Errorf("exit code %d, want 7", code)
	}
}
