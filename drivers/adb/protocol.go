package adb

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rsa"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"time"
)

// The messages of the protocol, as Android's protocol.txt describes them.
const (
	cmdConnect = 0x4e584e43 // CNXN
	cmdAuth    = 0x48545541 // AUTH
	cmdTLS     = 0x534c5453 // STLS
	cmdOpen    = 0x4e45504f // OPEN
	cmdOkay    = 0x59414b4f // OKAY
	cmdClose   = 0x45534c43 // CLSE
	cmdWrite   = 0x45545257 // WRTE

	authToken     = 1
	authSignature = 2
	authPublicKey = 3

	protocolVersion = 0x01000001
	maxPayload      = 256 << 10
	// maxOutput bounds what one command may print.
	maxOutput = 16 << 20
)

type message struct {
	command, arg0, arg1 uint32
	data                []byte
}

func writeMessage(w io.Writer, m message) error {
	var sum uint32
	for _, b := range m.data {
		sum += uint32(b)
	}
	le := binary.LittleEndian
	buf := make([]byte, 0, 24+len(m.data))
	for _, v := range []uint32{m.command, m.arg0, m.arg1, uint32(len(m.data)), sum, ^m.command} {
		buf = le.AppendUint32(buf, v)
	}
	_, err := w.Write(append(buf, m.data...))
	return err
}

func readMessage(r io.Reader) (message, error) {
	var head [6]uint32
	if err := binary.Read(r, binary.LittleEndian, &head); err != nil {
		return message{}, err
	}
	if head[5] != ^head[0] || head[3] > maxPayload {
		return message{}, errors.New("the device does not speak Android's debugging protocol")
	}
	m := message{command: head[0], arg0: head[1], arg1: head[2], data: make([]byte, head[3])}
	_, err := io.ReadFull(r, m.data)
	return m, err
}

// Device is a connected device. It runs one command at a time.
type Device struct {
	conn net.Conn
	// shellV2 says that the device reports exit codes and errors.
	shellV2 bool
	streams uint32
}

// Close ends the connection.
func (d *Device) Close() { d.conn.Close() }

// handshake introduces this PC to the device and proves that it has key. A
// device that does not know the key yet asks its owner.
func handshake(ctx context.Context, conn net.Conn, key *rsa.PrivateKey, prompted func(), wait time.Duration) (*Device, error) {
	defer context.AfterFunc(ctx, func() { conn.SetDeadline(time.Unix(1, 0)) })()
	fail := func(err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("the device ended the connection: %w", err)
	}
	conn.SetDeadline(time.Now().Add(answerTimeout))
	if err := writeMessage(conn, message{cmdConnect, protocolVersion, maxPayload, []byte("host::features=shell_v2,cmd")}); err != nil {
		return nil, fail(err)
	}
	for tried, asked := false, false; ; {
		m, err := readMessage(conn)
		if err != nil {
			if asked && ctx.Err() == nil {
				// The owner said no, or did not answer.
				return nil, ErrUnauthorized
			}
			return nil, fail(err)
		}
		switch {
		case m.command == cmdConnect:
			_, features, _ := strings.Cut(string(m.data), "features=")
			return &Device{conn: conn, shellV2: slices.Contains(strings.Split(strings.TrimRight(features, ";\x00"), ","), "shell_v2")}, nil
		case m.command == cmdTLS:
			return nil, errors.New("this port is for wireless debugging with a pairing code. Turn on USB debugging or network debugging on the TV, and use port 5555")
		case m.command != cmdAuth || m.arg0 != authToken:
			continue
		case !tried:
			tried = true
			signature, err := rsa.SignPKCS1v15(nil, key, crypto.SHA1, m.data)
			if err != nil {
				return nil, err
			}
			err = writeMessage(conn, message{cmdAuth, authSignature, 0, signature})
			if err != nil {
				return nil, fail(err)
			}
		case !asked:
			asked = true
			if err := writeMessage(conn, message{cmdAuth, authPublicKey, 0, append(publicKey(&key.PublicKey), 0)}); err != nil {
				return nil, fail(err)
			}
			if prompted != nil {
				prompted()
			}
			if ctx.Err() == nil {
				conn.SetDeadline(time.Now().Add(wait))
			}
		}
	}
}

// Shell runs a command line in the device's shell. Never build one from text
// that came from a device or a user.
func (d *Device) Shell(ctx context.Context, command string) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	d.conn.SetDeadline(time.Time{})
	stop := context.AfterFunc(ctx, func() { d.conn.SetDeadline(time.Unix(1, 0)) })
	defer stop()
	raw, err := d.stream(command)
	if err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return "", err
	}
	if !d.shellV2 {
		return string(raw), nil
	}
	return parseShell(raw)
}

// stream opens command on the device and returns all it sends.
func (d *Device) stream(command string) ([]byte, error) {
	service := "shell:"
	if d.shellV2 {
		service = "shell,v2,raw:"
	}
	d.streams++
	id := d.streams
	if err := writeMessage(d.conn, message{cmdOpen, id, 0, []byte(service + command + "\x00")}); err != nil {
		return nil, err
	}
	var out []byte
	opened := false
	for {
		m, err := readMessage(d.conn)
		if err != nil {
			return nil, err
		}
		// Messages about an earlier command may still arrive.
		if m.arg1 != id {
			continue
		}
		switch m.command {
		case cmdOkay:
			opened = true
		case cmdWrite:
			if len(out)+len(m.data) > maxOutput {
				return nil, errors.New("the device sent too much")
			}
			out = append(out, m.data...)
			if err := writeMessage(d.conn, message{cmdOkay, id, m.arg0, nil}); err != nil {
				return nil, err
			}
		case cmdClose:
			if !opened {
				return nil, errors.New("the device did not run the command")
			}
			// The output is complete, even if the device is already gone.
			writeMessage(d.conn, message{cmdClose, id, m.arg0, nil})
			return out, nil
		}
	}
}

// parseShell takes the output and the exit code from what the second version
// of the shell service sends: packets of a kind, a length and the content.
func parseShell(raw []byte) (string, error) {
	const stdout, stderr, exit = 1, 2, 3
	var out, errOut bytes.Buffer
	code := -1
	for len(raw) >= 5 {
		kind, size := raw[0], binary.LittleEndian.Uint32(raw[1:5])
		if uint64(size) > uint64(len(raw)-5) {
			break
		}
		content := raw[5 : 5+size]
		switch kind {
		case stdout:
			out.Write(content)
		case stderr:
			errOut.Write(content)
		case exit:
			if size > 0 {
				code = int(content[0])
			}
		}
		raw = raw[5+size:]
	}
	switch {
	case code < 0:
		return out.String(), errors.New("the device stopped the command")
	case code > 0:
		return out.String(), fmt.Errorf("the command failed with code %d: %s", code, strings.TrimSpace(errOut.String()))
	}
	return out.String(), nil
}
