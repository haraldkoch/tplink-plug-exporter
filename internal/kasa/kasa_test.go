package kasa

import (
	"bytes"
	"errors"
	"io"
	"net"
	"testing"
	"testing/iotest"
	"time"
)

const sysinfoReply = `{"system":{"get_sysinfo":{"err_code":0,"alias":"lamp"}}}`

func TestEncodeFrame(t *testing.T) {
	// Each ciphertext byte is the plaintext XORed with the previous
	// ciphertext byte, starting from 0xab.
	want := []byte{0, 0, 0, 2, 0xab ^ '{', 0xab ^ '{' ^ '}'}
	if got := encodeFrame([]byte("{}")); !bytes.Equal(got, want) {
		t.Errorf("encodeFrame = % x, want % x", got, want)
	}
}

func TestReadFrame(t *testing.T) {
	large := bytes.Repeat([]byte("x"), 5000)

	for name, tc := range map[string]struct {
		in   io.Reader
		want []byte
	}{
		"whole":            {bytes.NewReader(encodeFrame([]byte(sysinfoReply))), []byte(sysinfoReply)},
		"one byte a time":  {iotest.OneByteReader(bytes.NewReader(encodeFrame([]byte(sysinfoReply)))), []byte(sysinfoReply)},
		"several segments": {iotest.HalfReader(bytes.NewReader(encodeFrame(large))), large},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := readFrame(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestReadFrameTruncated(t *testing.T) {
	frame := encodeFrame([]byte(sysinfoReply))
	for n := range frame {
		_, err := readFrame(bytes.NewReader(frame[:n]))
		if !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("first %d of %d bytes: err = %v, want an EOF error", n, len(frame), err)
		}
	}
}

func TestReadFrameBadLength(t *testing.T) {
	for name, prefix := range map[string][]byte{
		"zero":            {0, 0, 0, 0},
		"just over max":   {0, 0x10, 0, 1},
		"high bit is set": {0xff, 0xff, 0xff, 0xff},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := readFrame(bytes.NewReader(prefix))
			if err == nil || errors.Is(err, io.EOF) {
				t.Errorf("err = %v, want an invalid length error", err)
			}
		})
	}
}

// TestRequest talks to a fake plug that splits its reply inside the length
// prefix, then checks that the client hangs up, whether or not the reply is
// valid: a real plug serves only one connection at a time.
func TestRequest(t *testing.T) {
	valid := encodeFrame([]byte(sysinfoReply))

	for name, tc := range map[string]struct {
		reply   []byte
		wantErr bool
	}{
		"valid":      {valid, false},
		"bad length": {[]byte{0xff, 0xff, 0xff, 0xff}, true},
	} {
		t.Run(name, func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = ln.Close() }()

			plug := make(chan error, 1)
			go func() { plug <- fakePlug(ln, tc.reply) }()

			c := &KasaClient{addr: ln.Addr().String()}
			got, err := c.Request(map[string]string{"hello": "plug"})
			if (err != nil) != tc.wantErr {
				t.Errorf("err = %v, wantErr = %v", err, tc.wantErr)
			}
			if !tc.wantErr && string(got) != sysinfoReply {
				t.Errorf("got %q, want %q", got, sysinfoReply)
			}
			if err := <-plug; err != nil {
				t.Errorf("fake plug: %v", err)
			}
		})
	}
}

func fakePlug(ln net.Listener, reply []byte) error {
	conn, err := ln.Accept()
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return err
	}

	req, err := readFrame(conn)
	if err != nil {
		return err
	}
	if string(req) != `{"hello":"plug"}` {
		return errors.New("unexpected request: " + string(req))
	}

	if _, err := conn.Write(reply[:2]); err != nil {
		return err
	}
	time.Sleep(50 * time.Millisecond)
	if _, err := conn.Write(reply[2:]); err != nil {
		return err
	}

	// Only returns without error once the client closes its end.
	_, err = io.Copy(io.Discard, conn)
	return err
}
