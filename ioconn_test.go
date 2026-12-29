package ioconn

import (
	"bytes"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

var (
	_ io.Closer = CloserFunc(nil)
	_ net.Addr  = FileAddr("")
	_ net.Addr  = Addr{}
	_ net.Conn  = &Conn{}
)

func TestWriteDeadline(t *testing.T) {
	t.Run("expired write deadline without read deadline", func(t *testing.T) {
		var buf bytes.Buffer
		c := &Conn{Writer: &buf}
		if err := c.SetWriteDeadline(time.Now().Add(-time.Second)); err != nil {
			t.Fatal(err)
		}
		if _, err := c.Write([]byte("x")); err != ErrTimeout {
			t.Fatalf("Write error = %v, want ErrTimeout; wrote %q", err, buf.String())
		}
		if buf.Len() != 0 {
			t.Fatalf("wrote %q, want empty buffer", buf.String())
		}
	})

	t.Run("nonzero read deadline does not fail write when write deadline is zero", func(t *testing.T) {
		var buf bytes.Buffer
		c := &Conn{Writer: &buf}
		if err := c.SetReadDeadline(time.Now().Add(-time.Second)); err != nil {
			t.Fatal(err)
		}
		if n, err := c.Write([]byte("ok")); err != nil || n != 2 {
			t.Fatalf("Write = (%d, %v), want (2, nil)", n, err)
		}
		if buf.String() != "ok" {
			t.Fatalf("buf = %q, want %q", buf.String(), "ok")
		}
	})

	t.Run("future write deadline succeeds", func(t *testing.T) {
		var buf bytes.Buffer
		c := &Conn{Writer: &buf}
		if err := c.SetWriteDeadline(time.Now().Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
		if n, err := c.Write([]byte("ok")); err != nil || n != 2 {
			t.Fatalf("Write = (%d, %v), want (2, nil)", n, err)
		}
	})
}

func TestReadDeadline(t *testing.T) {
	c := &Conn{Reader: strings.NewReader("abc")}
	if err := c.SetReadDeadline(time.Now().Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 3)
	if _, err := c.Read(buf); err != ErrTimeout {
		t.Fatalf("Read error = %v, want ErrTimeout", err)
	}
}
