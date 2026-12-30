package kasa

import (
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"
)

// serveOnce starts a fake Kasa device that reads one framed request and then
// runs respond against the connection.
func serveOnce(t *testing.T, respond func(net.Conn)) *KasaClient {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()

		// Consume the framed request before responding.
		header := make([]byte, 4)
		if _, err := io.ReadFull(conn, header); err != nil {
			return
		}
		payload := make([]byte, binary.BigEndian.Uint32(header))
		if _, err := io.ReadFull(conn, payload); err != nil {
			return
		}
		respond(conn)
	}()

	return &KasaClient{addr: ln.Addr().String()}
}

func framed(payload string) []byte {
	return append(packInt(int32(len(payload))), encrypt([]byte(payload))...)
}

func TestRequestSingleWriteResponse(t *testing.T) {
	const want = `{"system":{"get_sysinfo":{"err_code":0}}}`
	client := serveOnce(t, func(conn net.Conn) {
		_, _ = conn.Write(framed(want))
	})

	got, err := client.Request(map[string]string{"x": "y"})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	if string(got) != want {
		t.Fatalf("Request = %s, want %s", got, want)
	}
}

// TCP is a byte stream: the 4-byte length header (and the payload) may be
// split across reads. The client must not assume the first Read returns the
// whole header.
func TestRequestFragmentedResponse(t *testing.T) {
	const want = `{"system":{"get_sysinfo":{"err_code":0,"alias":"plug"}}}`
	client := serveOnce(t, func(conn net.Conn) {
		frame := framed(want)
		// Split inside the length header, then drip the payload.
		for _, chunk := range [][]byte{frame[:2], frame[2:4], frame[4:10], frame[10:]} {
			if _, err := conn.Write(chunk); err != nil {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	})

	got, err := client.Request(map[string]string{"x": "y"})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	if string(got) != want {
		t.Fatalf("Request = %s, want %s", got, want)
	}
}

func TestRequestTruncatedResponseReturnsError(t *testing.T) {
	client := serveOnce(t, func(conn net.Conn) {
		// Header promises 100 payload bytes; only a few arrive.
		_, _ = conn.Write(append(packInt(100), encrypt([]byte("short"))...))
	})

	if _, err := client.Request(map[string]string{"x": "y"}); err == nil {
		t.Fatal("Request succeeded on a truncated response, want error")
	}
}

func TestRequestInvalidLengthReturnsError(t *testing.T) {
	for _, header := range [][]byte{
		{0xff, 0xff, 0xff, 0xff}, // negative when read as int32
		packInt(1 << 30),         // implausibly large for a plug response
	} {
		client := serveOnce(t, func(conn net.Conn) {
			_, _ = conn.Write(header)
		})

		if _, err := client.Request(map[string]string{"x": "y"}); err == nil {
			t.Fatalf("Request succeeded with length header % x, want error", header)
		}
	}
}

func TestPackIntRoundTrip(t *testing.T) {
	for _, n := range []int32{0, 1, 255, 256, 65535, 1 << 24, 0x01020304} {
		if got := unpackInt(packInt(n)); got != n {
			t.Errorf("unpackInt(packInt(%d)) = %d", n, got)
		}
	}
}
