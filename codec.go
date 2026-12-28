package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"filippo.io/age"

	"io"
	"regexp"

	"strings"
)

const limit = 256 << 20
const magic = "SEAL\x01"
const chunk = 65536

var damaged = errors.New("Incorrect password or damaged file.")
var envelope = regexp.MustCompile(`^age-encryption.org/v1
-> scrypt [A-Za-z0-9+/]{22} 18
[A-Za-z0-9+/]{43}
--- [A-Za-z0-9+/]{43}
`)

func originalSize(data []byte) (int, error) {
	n, err := inspect(data, int64(len(data)))
	return int(n), err
}

func inspect(data []byte, total int64) (int64, error) {
	if !bytes.HasPrefix(data, []byte("SEAL")) {
		return total, nil
	}
	if !bytes.HasPrefix(data, []byte(magic)) {
		return 0, damaged
	}
	body := data[len(magic):]
	match := envelope.FindIndex(body)
	if match == nil {
		return 0, damaged
	}
	header, err := age.ExtractHeader(bytes.NewReader(body[:match[1]]))
	if err != nil || !bytes.Equal(header, body[:match[1]]) {
		return 0, damaged
	}
	payload := total - int64(len(magic)+len(header)) - 16 // Exclude the age nonce.
	if payload < 18 {
		return 0, damaged
	}
	tags := 1 + (payload-1)/(chunk+16)
	if payload-(tags-1)*(chunk+16) <= 16 {
		return 0, damaged
	}
	return payload - tags*16 - 2, nil
}

func encryptStream(out io.Writer, src io.Reader, password []byte, name string) error {
	recipient, err := age.NewScryptRecipient(string(password))
	if err != nil {
		return err
	}
	recipient.SetWorkFactor(18)
	if _, err = io.WriteString(out, magic); err != nil {
		return err
	}
	w, err := age.Encrypt(out, recipient)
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

func decryptStream(out io.Writer, src io.Reader, password []byte) (string, error) {
	var prefix [len(magic)]byte
	if _, err := io.ReadFull(src, prefix[:]); err != nil || string(prefix[:]) != magic {
		return "", damaged
	}
	id, err := age.NewScryptIdentity(string(password))
	if err != nil {
		return "", damaged
	}
	id.SetMaxWorkFactor(18)
	r, err := age.Decrypt(src, id)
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

func encode(data, password []byte) ([]byte, error) { return encodeNamed(data, password, "") }
func encodeNamed(data, password []byte, name string) ([]byte, error) {
	var out bytes.Buffer
	err := encryptStream(&out, bytes.NewReader(data), password, name)
	return out.Bytes(), err
}
func decode(data, password []byte) ([]byte, error) {
	b, _, err := decodeNamed(data, password)
	return b, err
}
func decodeNamed(data, password []byte) ([]byte, string, error) {
	var out bytes.Buffer
	name, err := decryptStream(&out, bytes.NewReader(data), password)
	if err != nil {
		return nil, "", err
	}
	return out.Bytes(), name, nil
}
