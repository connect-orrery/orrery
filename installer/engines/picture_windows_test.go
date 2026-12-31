package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The Moonlight that shows this PC's own picture to this PC.
const (
	moonlightURL    = "https://github.com/moonlight-stream/moonlight-qt/releases/download/v6.2.0/MoonlightPortable-x64-6.2.0.zip"
	moonlightSHA256 = "6f91d268b41ed5ca8066d9d7578dc403b8db190991ff48f00b1700465f8f7ebf"
	moonlightName   = "real pc"
)

// realMoonlight unpacks Moonlight into dir and returns its program.
func realMoonlight(ctx context.Context, dir string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, moonlightURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if sum := fmt.Sprintf("%x", sha256.Sum256(data)); sum != moonlightSHA256 {
		return "", fmt.Errorf("%s is not the file it was: %s, %s", moonlightURL, resp.Status, sum)
	}
	files, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Moonlight.exe"), os.CopyFS(dir, files)
}

// pairMoonlight adds a real Moonlight.
func (p *installation) pairMoonlight(ctx context.Context) error {
	dir, err := os.MkdirTemp("", "moonlight")
	if err != nil {
		return err
	}
	if p.moonlight, err = realMoonlight(ctx, dir); err != nil {
		return err
	}
	var said string
	for range 3 {
		// Moonlight 6.2.0 cuts its key off at a zero byte, and then calls the right
		// digits wrong. That happens to about one key in 18. Every attempt has a new key.
		if said, err = p.enterDigits(ctx); err == nil || !strings.Contains(said, "Incorrect PIN") {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("%w\n%s", err, said[max(0, len(said)-3000):])
	}
	return nil
}

// enterDigits has the real Moonlight ask for access and enters the digits that it
// shows. It returns what Moonlight said.
func (p *installation) enterDigits(ctx context.Context) (string, error) {
	const pin = "4321"
	var said bytes.Buffer
	c := exec.CommandContext(ctx, p.moonlight, "pair", "127.0.0.1", "--pin", pin)
	c.Stderr = &said
	if err := c.Start(); err != nil {
		return "", err
	}
	err := within(30*time.Second, func() error {
		return orrery(ctx, p.program, "pair", pin, "--name", moonlightName, "--role", "pc")
	})
	if err == nil {
		time.Sleep(3 * time.Second) // it keeps what it learned
	}
	c.Process.Kill()
	c.Wait()
	return said.String(), err
}

var noPicture = regexp.MustCompile(`has not been paired|handshake failed.*|Connection terminated.*|failed: \d+.*|error \d+.*`)

// watch connects the real Moonlight to the desktop until its picture arrives,
// and leaves as somebody who closes its window.
func (p *installation) watch(ctx context.Context) error {
	said, err := os.CreateTemp("", "moonlight-*.txt")
	if err != nil {
		return err
	}
	defer said.Close()
	c := exec.CommandContext(ctx, p.moonlight, "stream", "127.0.0.1", "Desktop", "--720", "--fps", "30", "--bitrate", "4000",
		"--display-mode", "windowed", "--video-decoder", "software", "--video-codec", "H.264")
	c.Stderr = said
	if err := c.Start(); err != nil {
		return err
	}
	left := make(chan error, 1)
	go func() { left <- c.Wait() }()
	var text []byte
	for end := time.Now().Add(40 * time.Second); ; time.Sleep(500 * time.Millisecond) {
		text, _ = os.ReadFile(said.Name())
		if bytes.Contains(text, []byte("Received first video packet")) {
			break
		}
		if noPicture.Match(text) || time.Now().After(end) {
			c.Process.Kill()
			<-left
			return fmt.Errorf("no picture:\n%s", text[max(0, len(text)-3000):])
		}
	}
	time.Sleep(3 * time.Second)
	exec.CommandContext(ctx, "taskkill.exe", "/pid", strconv.Itoa(c.Process.Pid)).Run()
	select {
	case <-left:
	case <-time.After(10 * time.Second):
		c.Process.Kill()
		<-left
	}
	return nil
}

// pauses are how long the real Moonlight stays away each time. ORRERY_TEST_PAUSES
// says how many more to try, of any length up to the time when Orrery has surely
// ended the desktop that the last one left.
func pauses() []time.Duration {
	list := []time.Duration{0, 0}
	more, _ := strconv.Atoi(os.Getenv("ORRERY_TEST_PAUSES"))
	for range more {
		list = append(list, rand.N(90*time.Second).Round(time.Second))
	}
	return list
}

// picture has the real Moonlight connect again after each of the pauses.
func (p *installation) picture(ctx context.Context, pauses ...time.Duration) error {
	var failed []error
	for _, pause := range pauses {
		time.Sleep(pause)
		err := p.watch(ctx)
		// Orrery ends the desktop about a minute after a device left it. One that comes
		// back at that very moment is cut off, and has its picture the next time.
		if err != nil && pause >= 50*time.Second && pause <= 75*time.Second {
			fmt.Printf("%s after it left, connecting once more: %s\n", pause, noPicture.FindString(err.Error()))
			err = p.watch(ctx)
		}
		if err != nil {
			failed = append(failed, fmt.Errorf("%s after it left: %w", pause, err))
		}
	}
	if len(failed) > 0 {
		log, _ := exec.CommandContext(ctx, p.program, "report").Output()
		return fmt.Errorf("%w\n%s", errors.Join(failed...), strings.TrimSpace(string(log)))
	}
	return nil
}
