// Maintain moves Go and the dependencies of Orrery and of its Tailscale to
// versions without the known vulnerabilities that these programs can reach.
// Nothing else changes.
//
//	go run ./installer/maintain <x.y.z>
//
// It prints the version after x.y.z and a commit message, as outputs for GitHub
// Actions, or nothing if x.y.z is fine. It needs govulncheck in the PATH.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "maintain:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: maintain <x.y.z>")
	}
	version, err := next(args[0])
	if err != nil {
		return err
	}
	updates, fixed, err := fix(".", "./...")
	if err != nil {
		return err
	}
	for dir, packages := range map[string]string{"installer/tailscale": "tailscale.com/cmd/tailscaled", "direct": "."} {
		more, ids, err := fix(dir, packages)
		if err != nil {
			return err
		}
		updates, fixed = append(updates, more...), append(fixed, ids...)
	}
	if len(updates) == 0 {
		return nil
	}
	slices.Sort(updates)
	slices.Sort(fixed)
	fmt.Printf("version=%s\nupdates=%s\nfixes=%s\n", version, strings.Join(slices.Compact(updates), ", "), strings.Join(slices.Compact(fixed), ", "))
	return nil
}

// fix updates the module in dir until its packages reach no vulnerability that
// has been fixed.
func fix(dir, packages string) (updates, fixed []string, err error) {
	for {
		report, err := command("govulncheck", "-C", dir, "-tags", "ts_include_cli", "-format", "json", packages)
		if err != nil {
			return nil, nil, err
		}
		update, ids, err := choose(bytes.NewReader(report))
		if err != nil {
			return nil, nil, err
		}
		if update == "" {
			break
		}
		if slices.Contains(updates, update) {
			return nil, nil, fmt.Errorf("%s does not fix %s", update, strings.Join(ids, ", "))
		}
		if _, err := command("go", "-C", dir, "get", update); err != nil {
			return nil, nil, err
		}
		updates, fixed = append(updates, update), append(fixed, ids...)
	}
	if len(updates) > 0 {
		_, err = command("go", "-C", dir, "mod", "tidy")
	}
	return updates, fixed, err
}

// command runs a program on the code as it is built for Windows.
func command(name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), "GOOS=windows")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return out, nil
}

// finding is a vulnerability in the report of govulncheck.
type finding struct {
	ID string `json:"osv"`
	// Fixed is the first version without it, if there is one.
	Fixed string `json:"fixed_version"`
	// Trace leads from the vulnerable code to Orrery's. It starts with a
	// function only if Orrery can reach that.
	Trace []struct {
		Module   string `json:"module"`
		Function string `json:"function"`
	} `json:"trace"`
}

// choose picks an update from a report, and the vulnerabilities that ask for
// it. There is none if Orrery reaches no vulnerability that has been fixed.
func choose(report io.Reader) (update string, ids []string, err error) {
	for d := json.NewDecoder(report); ; {
		var message struct {
			Finding *finding `json:"finding"`
		}
		if err := d.Decode(&message); err == io.EOF {
			return update, ids, nil
		} else if err != nil {
			return "", nil, err
		}
		f := message.Finding
		if f == nil || f.Fixed == "" || len(f.Trace) == 0 || f.Trace[0].Function == "" {
			continue
		}
		target := f.Trace[0].Module + "@" + f.Fixed
		if f.Trace[0].Module == "stdlib" {
			target = "go@" + strings.TrimPrefix(f.Fixed, "v")
		}
		if update == "" {
			update = target
		}
		if target == update && !slices.Contains(ids, f.ID) {
			ids = append(ids, f.ID)
		}
	}
}

var release = regexp.MustCompile(`^(\d+\.\d+\.)(\d+)$`)

func next(version string) (string, error) {
	m := release.FindStringSubmatch(version)
	if m == nil {
		return "", fmt.Errorf("%q is not a version", version)
	}
	patch, err := strconv.Atoi(m[2])
	return m[1] + strconv.Itoa(patch+1), err
}
