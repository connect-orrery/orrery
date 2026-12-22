package adb

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"math/big"
	"net"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestParseAddress(t *testing.T) {
	for in, want := range map[string]string{
		"192.168.1.20":       "192.168.1.20:5555",
		"192.168.1.20:37015": "192.168.1.20:37015",
		"100.101.102.103":    "100.101.102.103:5555",
	} {
		if got, err := ParseAddress(in); err != nil || got != want {
			t.Errorf("%s: got %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "-a", "tv.local", "8.8.8.8", "127.0.0.1", "192.168.1.20:0", "192.168.1.20 shell"} {
		if got, err := ParseAddress(in); err == nil {
			t.Errorf("%q was accepted as %q", in, got)
		}
	}
}

// parsePublicKey reads a key in Android's format, as a device does.
func parsePublicKey(t *testing.T, text string) *rsa.PublicKey {
	t.Helper()
	encoded, _, _ := strings.Cut(text, " ")
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(raw) != 4+4+256+256+4 {
		t.Fatalf("bad public key: %d bytes, %v", len(raw), err)
	}
	le := binary.LittleEndian
	number := func(b []byte) *big.Int {
		b = slices.Clone(b)
		slices.Reverse(b)
		return new(big.Int).SetBytes(b)
	}
	n := number(raw[8:264])
	if le.Uint32(raw) != 64 || uint32(n.Uint64())*le.Uint32(raw[4:])+1 != 0 {
		t.Error("the size or the inverse is wrong")
	}
	square := new(big.Int).Exp(big.NewInt(2), big.NewInt(2*keyBits), n)
	if number(raw[264:520]).Cmp(square) != 0 {
		t.Error("the square is wrong")
	}
	return &rsa.PublicKey{N: n, E: int(le.Uint32(raw[520:]))}
}

// tv is the device's side of a connection.
type tv struct {
	known    bool // the key was accepted before
	accept   bool // the owner accepts it now
	tls      bool
	leaves   bool // it ends the connection after a command
	features string
	// run answers a command with the raw content of the stream.
	run func(service string) []byte
}

func (v tv) serve(t *testing.T, conn net.Conn) {
	defer conn.Close()
	send := func(command, arg0, arg1 uint32, data string) {
		writeMessage(conn, message{command, arg0, arg1, []byte(data)})
	}
	if m, err := readMessage(conn); err != nil || m.command != cmdConnect {
		t.Errorf("expected CNXN, got %+v, %v", m, err)
		return
	}
	if v.tls {
		send(cmdTLS, 0x01000000, 0, "")
		readMessage(conn)
		return
	}
	token := strings.Repeat("t", 20)
	send(cmdAuth, authToken, 0, token)
	signed, _ := readMessage(conn)
	if !v.known {
		send(cmdAuth, authToken, 0, token)
		m, _ := readMessage(conn)
		if m.arg0 != authPublicKey || !strings.HasSuffix(string(m.data), "\x00") {
			t.Errorf("expected the public key, got %+v", m)
			return
		}
		key := parsePublicKey(t, string(m.data))
		if err := rsa.VerifyPKCS1v15(key, crypto.SHA1, []byte(token), signed.data); err != nil {
			t.Errorf("the signature does not belong to the key: %v", err)
		}
		if !v.accept {
			time.Sleep(50 * time.Millisecond)
			return
		}
	}
	send(cmdConnect, protocolVersion, maxPayload, "device::ro.product.name=x;features="+v.features)
	for {
		m, err := readMessage(conn)
		if err != nil {
			return
		}
		if m.command != cmdOpen {
			continue
		}
		const remote = 77
		send(cmdOkay, remote, m.arg0, "")
		content := v.run(strings.TrimSuffix(string(m.data), "\x00"))
		for part := range slices.Chunk(content, 7) {
			send(cmdWrite, remote, m.arg0, string(part))
			if ack, _ := readMessage(conn); ack.command != cmdOkay || ack.arg1 != remote {
				t.Errorf("expected OKAY, got %+v", ack)
			}
		}
		send(cmdClose, remote, m.arg0, "")
		if v.leaves {
			return
		}
	}
}

func packet(kind byte, content string) []byte {
	return append(binary.LittleEndian.AppendUint32([]byte{kind}, uint32(len(content))), content...)
}

func dial(t *testing.T, v tv, prompted func(), wait time.Duration) (*Device, error) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, keyBits)
	if err != nil {
		t.Fatal(err)
	}
	here, there := net.Pipe()
	t.Cleanup(func() { here.Close() })
	go v.serve(t, there)
	return handshake(t.Context(), here, key, prompted, wait)
}

func TestHandshake(t *testing.T) {
	for _, c := range []struct {
		name     string
		tv       tv
		want     string
		prompted int
	}{
		{"known", tv{known: true}, "", 0},
		{"accepted at the prompt", tv{accept: true}, "", 1},
		{"refused at the prompt", tv{}, ErrUnauthorized.Error(), 1},
		{"wireless debugging", tv{tls: true}, "pairing code", 0},
	} {
		prompts := 0
		_, err := dial(t, c.tv, func() { prompts++ }, time.Second)
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
		if prompts != c.prompted {
			t.Errorf("%s: prompted %d times", c.name, prompts)
		}
	}
}

func TestShell(t *testing.T) {
	v := tv{known: true, features: "cmd,shell_v2,abb", run: func(service string) []byte {
		switch service {
		case "shell,v2,raw:echo hi":
			return slices.Concat(packet(1, "hi "), packet(2, "noise"), packet(1, "there\n"), packet(3, "\x00"))
		case "shell,v2,raw:false":
			return slices.Concat(packet(2, "no\n"), packet(3, "\x05"))
		}
		return packet(1, "cut off")
	}}
	d, err := dial(t, v, nil, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	// One connection serves several commands.
	if out, err := d.Shell(t.Context(), "echo hi"); out != "hi there\n" || err != nil {
		t.Errorf("got %q, %v", out, err)
	}
	if _, err := d.Shell(t.Context(), "false"); err == nil || !strings.Contains(err.Error(), "code 5: no") {
		t.Errorf("got %v", err)
	}
	if _, err := d.Shell(t.Context(), "killed"); err == nil {
		t.Error("a command without an exit code counted as done")
	}

	d, err = dial(t, tv{known: true, run: func(service string) []byte { return []byte(service) }}, nil, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := d.Shell(t.Context(), "id"); out != "shell:id" || err != nil {
		t.Errorf("an old device: got %q, %v", out, err)
	}

	d, err = dial(t, tv{known: true, leaves: true, run: func(service string) []byte { return []byte(service) }}, nil, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := d.Shell(t.Context(), "id"); out != "shell:id" || err != nil {
		t.Errorf("a device that leaves: got %q, %v", out, err)
	}
}

func TestShellStopsWithItsContext(t *testing.T) {
	block := make(chan struct{})
	defer close(block)
	d, err := dial(t, tv{known: true, run: func(string) []byte { <-block; return nil }}, nil, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := d.Shell(ctx, "sleep"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v", err)
	}
}

func TestReadMessageRefusesOtherProtocols(t *testing.T) {
	for _, in := range []string{"HTTP/1.1 400 Bad Request\r\n\r\n", strings.Repeat("\x00", 24)} {
		if _, err := readMessage(strings.NewReader(in)); err == nil {
			t.Errorf("%q was accepted", in)
		}
	}
}
