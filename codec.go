package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"filippo.io/age"

	"io"
	"regexp"

	"strings"
	"sync"
)

const magic = "SEAL"
const maxEnvelope = 4096
const prefixSize = len(magic) + 2
const chunk = 65536

var damaged = errors.New("Incorrect password or damaged file.")
var envelope = regexp.MustCompile(`^age-encryption.org/v1
-> scrypt [A-Za-z0-9+/]{22} 18
[A-Za-z0-9+/]{43}
--- [A-Za-z0-9+/]{43}
`)

var payloadHeader = regexp.MustCompile(`^age-encryption.org/v1
-> X25519 [A-Za-z0-9+/]{43}
[A-Za-z0-9+/]{43}
--- [A-Za-z0-9+/]{43}
`)

func envelopeSize(prefix []byte) (int, error) {
	if len(prefix) < prefixSize || string(prefix[:len(magic)]) != magic {
		return 0, damaged
	}
	n := int(binary.BigEndian.Uint16(prefix[len(magic):]))
	if n == 0 || n > maxEnvelope {
		return 0, damaged
	}
	return n, nil
}

func validEnvelope(data []byte) bool {
	match := envelope.FindIndex(data)
	if match == nil || len(data) != match[1]+16+74+16 {
		return false
	}
	header, err := age.ExtractHeader(bytes.NewReader(data))
	return err == nil && bytes.Equal(header, data[:match[1]])
}

func originalSize(data []byte) (int, error) {
	n, err := inspect(data, int64(len(data)))
	return int(n), err
}

func inspect(data []byte, total int64) (int64, error) {
	if !bytes.HasPrefix(data, []byte("SEAL")) {
		return total, nil
	}
	n, err := envelopeSize(data)
	if err != nil || len(data) < prefixSize+n || !validEnvelope(data[prefixSize:prefixSize+n]) {
		return 0, damaged
	}
	body := data[prefixSize+n:]
	match := payloadHeader.FindIndex(body)
	if match == nil {
		return 0, damaged
	}
	header, err := age.ExtractHeader(bytes.NewReader(body[:match[1]]))
	if err != nil || !bytes.Equal(header, body[:match[1]]) {
		return 0, damaged
	}
	payload := total - int64(prefixSize+n+len(header)) - 16 // Exclude the age nonce.
	if payload < 18 {
		return 0, damaged
	}
	tags := 1 + (payload-1)/(chunk+16)
	if payload-(tags-1)*(chunk+16) <= 16 {
		return 0, damaged
	}
	return payload - tags*16 - 2, nil
}

type batch struct {
	envelope  []byte
	recipient *age.X25519Recipient
}

func newBatch(password []byte) (*batch, error) {
	id, err := age.GenerateX25519Identity()
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer

	recipient, err := age.NewScryptRecipient(string(password))
	if err != nil {
		return nil, err
	}
	recipient.SetWorkFactor(18)
	wrap, err := age.Encrypt(&buf, recipient)
	if err != nil {
		return nil, err
	}
	if _, err = io.WriteString(wrap, id.String()); err != nil {
		return nil, err
	}
	if err = wrap.Close(); err != nil {
		return nil, err
	}
	if !validEnvelope(buf.Bytes()) {
		return nil, damaged
	}
	return &batch{buf.Bytes(), id.Recipient()}, nil
}

type commandKeys struct {
	batch    func() (*batch, error)
	password []byte
	mu       sync.Mutex
	cache    map[string]identityResult
}

func newCommandKeys(password []byte) *commandKeys {
	return &commandKeys{
		password: password,
		cache:    make(map[string]identityResult),
		batch:    sync.OnceValues(func() (*batch, error) { return newBatch(password) }),
	}
}

type identityResult struct {
	key *age.X25519Identity
	err error
}

func (keys *commandKeys) resolve(data []byte) (*age.X25519Identity, error) {
	// Serialize scrypt to bound memory even when batches differ.
	keys.mu.Lock()
	defer keys.mu.Unlock()
	entry, ok := keys.cache[string(data)]
	if !ok {
		entry.key, entry.err = unwrap(keys.password, data)
		keys.cache[string(data)] = entry
	}
	return entry.key, entry.err
}

func (keys *commandKeys) encryptStream(out io.Writer, src io.Reader, name string) error {
	b, err := keys.batch()
	if err != nil {
		return err
	}
	return b.encrypt(out, src, name)
}

func (b *batch) encrypt(out io.Writer, src io.Reader, name string) error {
	prefix := binary.BigEndian.AppendUint16([]byte(magic), uint16(len(b.envelope)))
	if _, err := out.Write(prefix); err != nil {
		return err
	}
	if _, err := out.Write(b.envelope); err != nil {
		return err
	}
	w, err := age.Encrypt(out, b.recipient)
	if err != nil {
		return err
	}
	if _, err = w.Write(binary.BigEndian.AppendUint16(nil, uint16(len(name)))); err != nil {
		return err
	}
	if _, err = io.WriteString(w, name); err != nil {
		return err
	}
	if _, err = io.Copy(w, src); err != nil {
		return err
	}
	if err = w.Close(); err != nil {
		return err
	}
	return nil
}

func unwrap(password, data []byte) (*age.X25519Identity, error) {
	id, err := age.NewScryptIdentity(string(password))
	if err != nil {
		return nil, err
	}
	id.SetMaxWorkFactor(18)
	r, err := age.Decrypt(bytes.NewReader(data), id)
	if err != nil {
		return nil, damaged
	}
	secret, err := io.ReadAll(r)
	defer clear(secret)
	if err != nil {
		return nil, damaged
	}
	key, err := age.ParseX25519Identity(string(secret))
	if err != nil {
		return nil, damaged
	}
	return key, nil
}

func (keys *commandKeys) decryptStream(out io.Writer, src io.Reader) (string, error) {

	var prefix [prefixSize]byte
	if _, err := io.ReadFull(src, prefix[:]); err != nil {
		return "", damaged
	}
	n, err := envelopeSize(prefix[:])
	if err != nil {
		return "", damaged
	}
	data := make([]byte, n)
	if _, err = io.ReadFull(src, data); err != nil || !validEnvelope(data) {
		return "", damaged
	}
	key, err := keys.resolve(data)
	if err != nil {
		return "", err
	}
	r, err := age.Decrypt(src, key)
	if err != nil {
		return "", damaged
	}
	var length uint16
	if binary.Read(r, binary.BigEndian, &length) != nil || length > 255 {
		return "", damaged
	}
	field := make([]byte, length)
	if _, err = io.ReadFull(r, field); err != nil {
		return "", damaged
	}
	name := string(field)
	if name == "." || name == ".." || strings.ContainsAny(name, "/\x00") {
		return "", damaged
	}
	buf := make([]byte, chunk)
	defer clear(buf)
	for {
		n, end := r.Read(buf)
		if n > 0 {
			if _, err = out.Write(buf[:n]); err != nil {
				return "", err
			}
		}
		if end == io.EOF {
			return name, nil
		}
		if end != nil {
			return "", damaged
		}
	}
}
