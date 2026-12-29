package main

import (
	"bytes"
	"encoding/binary"
	"sync"
	"testing"
)

func TestCodec(t *testing.T) {
	p := []byte("secret")
	for _, input := range [][]byte{nil, bytes.Repeat([]byte{0, 255}, 40000)} {
		b, e := encode(input, p)
		if e != nil {
			t.Fatal(e)
		}
		if n, err := originalSize(b); err != nil || n != len(input) {
			t.Fatal(n, err)
		}
		for _, length := range []uint16{0, 1, 4097, 65535} {
			bad := bytes.Clone(b)
			binary.BigEndian.PutUint16(bad[len(magic):], length)
			if _, err := originalSize(bad); err != damaged {
				t.Fatal(length, err)
			}
			if _, err := decode(bad, p); err != damaged {
				t.Fatal(length, err)
			}
		}
		got, e := decode(b, p)
		if e != nil || !bytes.Equal(got, input) {
			t.Fatal(e, len(b), string(b[:150]))
		}
		if _, e = decode(b, []byte("wrong")); e != damaged {
			t.Fatal(e)
		}
		b[len(b)-1] ^= 1
		if _, e = decode(b, p); e != damaged {
			t.Fatal(e)
		}
		b[7] ^= 1
		if _, e = originalSize(b); e != damaged {
			t.Fatal(e)
		}
	}
}

func encode(data, password []byte) ([]byte, error) { return encodeNamed(data, password, "") }
func encodeNamed(data, password []byte, name string) ([]byte, error) {
	var out bytes.Buffer
	err := newCommandKeys(password).encryptStream(&out, bytes.NewReader(data), name)
	return out.Bytes(), err
}
func decode(data, password []byte) ([]byte, error) {
	b, _, err := decodeNamed(data, password)
	return b, err
}
func decodeNamed(data, password []byte) ([]byte, string, error) {
	var out bytes.Buffer
	name, err := newCommandKeys(password).decryptStream(&out, bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}
	return out.Bytes(), name, nil
}

func TestBatchReuse(t *testing.T) {
	password := []byte("test")
	reader := newCommandKeys(password)
	for batchNumber := 1; batchNumber <= 2; batchNumber++ {
		writer := newCommandKeys(password)
		var files [55]bytes.Buffer
		var group sync.WaitGroup
		workers := make(chan struct{}, 4)
		for i := range files {
			workers <- struct{}{}
			group.Go(func() {
				defer func() { <-workers }()
				data := []byte{byte(i)}
				if err := writer.encryptStream(&files[i], bytes.NewReader(data), ""); err != nil {
					t.Error(err)
					return
				}
				var out bytes.Buffer
				if _, err := reader.decryptStream(&out, bytes.NewReader(files[i].Bytes())); err != nil || !bytes.Equal(data, out.Bytes()) {
					t.Error(i, err)
				}
			})
		}
		group.Wait()
		if len(reader.cache) != batchNumber {
			t.Fatalf("got %d derivations, want %d", len(reader.cache), batchNumber)
		}
	}
}
