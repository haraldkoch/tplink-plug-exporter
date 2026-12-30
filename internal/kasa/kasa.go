package kasa

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/mitchellh/mapstructure"
)

type KasaClient struct {
	addr string
}

type KasaClientConfig struct {
	Host string
}

type KasaRequestContext struct {
	ChildIDs []string `json:"child_ids"`
}

type RPCResponse struct {
	ErrCode int `json:"err_code"`
}

func New(c *KasaClientConfig) *KasaClient {
	return &KasaClient{
		addr: c.Host + ":9999",
	}
}

const key = 171

func packInt(in int32) []byte {
	out := make([]byte, 4)
	for i := 3; i >= 0; i-- {
		out[i] = byte(in & 0xFF)
		in >>= 8
	}
	return out
}

func unpackInt(in []byte) int32 {
	length := 0
	for i := 0; i < 4; i++ {
		length <<= 8
		length += int(in[i])
	}
	return int32(length)
}

func encrypt(in []byte) []byte {
	length := len(in)
	out := make([]byte, length)

	key := key
	for i, r := range in {
		key = key ^ int(r)
		out[i] = byte(key)
	}
	return out
}

func decrypt(in []byte) []byte {
	length := len(in)
	out := make([]byte, length)
	key := key
	for i := 0; i < length; i++ {
		b := int(in[i])
		out[i] = byte(key ^ b)
		key = b
	}
	return out
}

// maxResponseSize bounds the payload length accepted from a device. Real
// sysinfo/emeter responses are a few KiB at most; anything far larger means
// a malformed or misbehaving peer, not a plug.
const maxResponseSize = 1 << 20

func (c *KasaClient) Request(payload interface{}) ([]byte, error) {
	jpayload, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("error marshaling payload: %v", err)
	}

	// the tcp server on smart plug can only handle one connection
	// at a time, make sure we don't wait too long to block others
	conn, err := net.DialTimeout("tcp", c.addr, time.Second)
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()

	if err := conn.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		return nil, err
	}
	if _, err := conn.Write(append(packInt(int32(len(jpayload))), encrypt(jpayload)...)); err != nil {
		return nil, err
	}

	if err := conn.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		return nil, err
	}

	// TCP is a byte stream: the header and payload may arrive split across
	// any number of reads, so read exact counts instead of assuming the
	// first Read returns the whole 4-byte header.
	header := make([]byte, 4)
	if _, err := io.ReadFull(conn, header); err != nil {
		return nil, fmt.Errorf("reading response header: %w", err)
	}
	length := unpackInt(header)
	if length <= 0 || length > maxResponseSize {
		return nil, fmt.Errorf("invalid response length %d", length)
	}

	buf := make([]byte, length)
	if _, err := io.ReadFull(conn, buf); err != nil {
		return nil, fmt.Errorf("reading response payload: %w", err)
	}

	return decrypt(buf), nil
}

func (c *KasaClient) RPC(service string, cmd string,
	ctx *KasaRequestContext, payload interface{}, out interface{}) error {

	errmsgPrefix := fmt.Sprintf("%s.%s", service, cmd)

	body := map[string]interface{}{
		service: map[string]interface{}{
			cmd: payload,
		},
	}
	if ctx != nil {
		body["context"] = ctx
	}

	response, err := c.Request(body)
	if err != nil {
		return fmt.Errorf("%s: %v", errmsgPrefix, err)
	}

	var outMarshal map[string]map[string]map[string]interface{}

	err = json.Unmarshal(response, &outMarshal)
	if err != nil {
		return fmt.Errorf("%s: %v", errmsgPrefix, err)
	}

	if outMarshal[service] == nil || outMarshal[service][cmd] == nil {
		return fmt.Errorf("%s: malformed response: %v", errmsgPrefix, outMarshal)
	}
	var r RPCResponse
	if err := mapstructure.Decode(outMarshal[service][cmd], &r); err != nil {
		return fmt.Errorf("%s: %v", errmsgPrefix, err)
	}
	if r.ErrCode != 0 {
		return fmt.Errorf("%s: rpc error: %v", errmsgPrefix, outMarshal)
	}

	if err := mapstructure.Decode(outMarshal[service][cmd], &out); err != nil {
		return fmt.Errorf("%s: %v", errmsgPrefix, err)
	}

	return nil

}

func (c *KasaClient) SystemService(ctx *KasaRequestContext) *KasaClientSystemService {
	return &KasaClientSystemService{
		c:   c,
		ctx: ctx,
	}
}

func (c *KasaClient) EmeterService(ctx *KasaRequestContext) *KasaClientEmeterService {
	return &KasaClientEmeterService{
		c:   c,
		ctx: ctx,
	}
}
