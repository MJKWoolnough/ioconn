package ioconn

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"
)

var (
	_ io.Closer = CloserFunc(nil)
	_ net.Addr  = FileAddr("")
	_ net.Addr  = Addr{}
	_ net.Conn  = &Conn{}
)

func TestT(*testing.T) {
	// Added to stop go test complaining about no tests
}

func TestWriteDeadlineExpiresWithoutReadDeadline(t *testing.T) {
	var buf bytes.Buffer
	c := &Conn{Writer: &buf}
	if err := c.SetWriteDeadline(time.Now().Add(-time.Second)); err != nil {
		t.Fatal(err)
	}

	n, err := c.Write([]byte("hello"))
	if err != ErrTimeout {
		t.Fatalf("Write error = %v, want %v", err, ErrTimeout)
	}
	if n != 0 || buf.Len() != 0 {
		t.Fatalf("Write wrote %d bytes, buffer %q", n, buf.String())
	}
}

func TestWriteSucceedsBeforeWriteDeadline(t *testing.T) {
	var buf bytes.Buffer
	c := &Conn{Writer: &buf}
	if err := c.SetWriteDeadline(time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	n, err := c.Write([]byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if n != 5 || buf.String() != "hello" {
		t.Fatalf("Write = %d, buffer %q", n, buf.String())
	}
}

func TestWriteIgnoresReadDeadline(t *testing.T) {
	var buf bytes.Buffer
	c := &Conn{Writer: &buf}
	if err := c.SetReadDeadline(time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	n, err := c.Write([]byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if n != 5 || buf.String() != "hello" {
		t.Fatalf("Write = %d, buffer %q", n, buf.String())
	}
}
