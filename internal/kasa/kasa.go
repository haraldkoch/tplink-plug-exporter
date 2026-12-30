package kasa

import (
	"encoding/binary"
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

const (
	// dialTimeout leaves room for DNS and for the kernel to retry a lost SYN,
	// which typically takes about a second.
	dialTimeout = 3 * time.Second
	ioTimeout   = time.Second

	// maxFrameSize is far above any real response (a few KiB). It stops a bad
	// length prefix from causing a huge allocation.
	maxFrameSize = 1 << 20
)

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

// encodeFrame encrypts a payload and prefixes it with its big-endian length.
func encodeFrame(payload []byte) []byte {
	frame := binary.BigEndian.AppendUint32(nil, uint32(len(payload)))
	return append(frame, encrypt(payload)...)
}

// readFrame reads one length-prefixed message from r and decrypts it. A message
// can be split across any number of reads; one that ends early is an error.
func readFrame(r io.Reader) ([]byte, error) {
	var size uint32
	if err := binary.Read(r, binary.BigEndian, &size); err != nil {
		return nil, fmt.Errorf("error reading response length: %w", err)
	}
	if size == 0 || size > maxFrameSize {
		return nil, fmt.Errorf("invalid response length: %d", size)
	}

	body := make([]byte, size)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}
	return decrypt(body), nil
}

func (c *KasaClient) Request(payload interface{}) ([]byte, error) {
	jpayload, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("error marshaling payload: %w", err)
	}

	conn, err := net.DialTimeout("tcp", c.addr, dialTimeout)
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()

	// the tcp server on smart plug can only handle one connection
	// at a time, make sure we don't wait too long to block others
	if err := conn.SetWriteDeadline(time.Now().Add(ioTimeout)); err != nil {
		return nil, err
	}
	if _, err := conn.Write(encodeFrame(jpayload)); err != nil {
		return nil, err
	}

	if err := conn.SetReadDeadline(time.Now().Add(ioTimeout)); err != nil {
		return nil, err
	}
	return readFrame(conn)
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
