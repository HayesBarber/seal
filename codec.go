package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"filippo.io/age"
	"fmt"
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
	if !bytes.HasPrefix(data, []byte("SEAL")) {
		return len(data), nil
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
	payload := len(body) - len(header) - 16 // Exclude the age nonce.
	if payload < 18 {
		return 0, damaged
	}
	tags := (payload + chunk + 16 - 1) / (chunk + 16)
	if payload-(tags-1)*(chunk+16) <= 16 {
		return 0, damaged
	}
	return payload - tags*16 - 2, nil
}

func encode(data, password []byte) ([]byte, error) {
	return encodeNamed(data, password, "")
}
func encodeNamed(data, password []byte, name string) ([]byte, error) {
	if len(data) > limit {
		return nil, fmt.Errorf("size %d exceeds 256 MiB", len(data))
	}
	recipient, err := age.NewScryptRecipient(string(password))
	if err != nil {
		return nil, err
	}
	recipient.SetWorkFactor(18)
	out := bytes.NewBuffer(make([]byte, 0, len(data)+len(data)/4096+512))
	out.WriteString(magic)
	w, err := age.Encrypt(out, recipient)
	if err != nil {
		return nil, err
	}
	if _, err = w.Write(binary.BigEndian.AppendUint16(nil, uint16(len(name)))); err != nil {
		return nil, err
	}
	if _, err = io.WriteString(w, name); err != nil {
		return nil, err
	}
	if _, err = w.Write(data); err != nil {
		return nil, err
	}
	if err = w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func decode(data, password []byte) ([]byte, error) {
	result, _, err := decodeNamed(data, password)
	return result, err
}
func decodeNamed(data, password []byte) ([]byte, string, error) {
	size, err := originalSize(data)
	if err != nil || size > limit+255 || !bytes.HasPrefix(data, []byte(magic)) {
		return nil, "", damaged
	}
	id, err := age.NewScryptIdentity(string(password))
	if err != nil {
		return nil, "", damaged
	}
	id.SetMaxWorkFactor(18)
	r, err := age.Decrypt(bytes.NewReader(data[len(magic):]), id)
	if err != nil {
		return nil, "", damaged
	}
	plain := make([]byte, size+2)
	_, err = io.ReadFull(r, plain)
	var extra [1]byte
	if err != nil {
		clear(plain)
		return nil, "", damaged
	}
	if n, end := r.Read(extra[:]); n != 0 || end != io.EOF {
		clear(plain)
		return nil, "", damaged
	}
	length := int(binary.BigEndian.Uint16(plain))
	if length > 255 || length > size || size-length > limit {
		clear(plain)
		return nil, "", damaged
	}
	name := string(plain[2 : 2+length])
	if name != "" && (name == "." || name == ".." || strings.ContainsAny(name, "/\x00")) {
		clear(plain)
		return nil, "", damaged
	}
	return plain[2+length:], name, nil
}
