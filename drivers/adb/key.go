package adb

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"slices"

	"github.com/connect-orrery/orrery/core/secret"
	"github.com/connect-orrery/orrery/core/state"
)

// keyBits is the size Android expects.
const keyBits = 2048

// loadKey returns the key that TVs know this PC by. The first call makes it.
// It is saved beside Orrery's state, encrypted for this Windows user. One that
// can no longer be read, as after Windows' password was reset, is replaced, and
// the TVs ask their owner again.
func loadKey() (*rsa.PrivateKey, error) {
	path, err := state.Path()
	if err != nil {
		return nil, err
	}
	path = filepath.Join(filepath.Dir(path), state.TVKeyFile)
	key, err := readKey(path)
	if errors.Is(err, errKeyLost) {
		if err := os.Remove(path); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return key, err
	}
	if err := newKey(path); err != nil {
		return nil, err
	}
	return readKey(path)
}

var errKeyLost = errors.New("it cannot be read any more")

func readKey(path string) (*rsa.PrivateKey, error) {
	sealed, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	der, err := secret.Unprotect(sealed)
	if err != nil {
		return nil, errKeyLost
	}
	key, err := x509.ParsePKCS1PrivateKey(der)
	if err != nil {
		return nil, errKeyLost
	}
	return key, nil
}

// newKey writes a new key to path, unless another process is first.
func newKey(path string) error {
	key, err := rsa.GenerateKey(rand.Reader, keyBits)
	if err != nil {
		return err
	}
	sealed, err := secret.Protect(x509.MarshalPKCS1PrivateKey(key))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tv-key-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(sealed)
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	// Link fails if the file is there, unlike Rename.
	if err := os.Link(tmp.Name(), path); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	return nil
}

// publicKey is key in Android's own format: the number of 32-bit words, the
// negative inverse of the modulus, the modulus, the square of 2^2048 modulo
// it, and the exponent.
func publicKey(key *rsa.PublicKey) []byte {
	const words = keyBits / 32
	word := new(big.Int).Lsh(big.NewInt(1), 32)
	inverse := new(big.Int).ModInverse(key.N, word)
	inverse.Sub(word, inverse)
	square := new(big.Int).Lsh(big.NewInt(1), 2*keyBits)
	square.Mod(square, key.N)
	little := func(n *big.Int) []byte {
		b := n.FillBytes(make([]byte, keyBits/8))
		slices.Reverse(b)
		return b
	}
	le := binary.LittleEndian
	raw := le.AppendUint32(nil, words)
	raw = le.AppendUint32(raw, uint32(inverse.Uint64()))
	raw = append(raw, little(key.N)...)
	raw = append(raw, little(square)...)
	raw = le.AppendUint32(raw, uint32(key.E))
	return append([]byte(base64.StdEncoding.EncodeToString(raw)), " orrery"...)
}
