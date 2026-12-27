package main

import (
	"bytes"
	"testing"
)

func TestCodec(t *testing.T) {
	p := []byte("secret")
	for _, input := range [][]byte{nil, bytes.Repeat([]byte{0, 255}, 40000)} {
		b, e := encode(input, p)
		if e != nil {
			t.Fatal(e)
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
