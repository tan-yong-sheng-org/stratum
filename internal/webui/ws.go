package webui

// A minimal RFC 6455 server: one text stream in each direction, no
// extensions, no compression, no subprotocols.
//
// The repository has three pure-Go dependencies and no websocket library,
// so the framing is written out here rather than pulled in. It is
// deliberately small: text and binary frames, ping, pong and close.

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	wsGUID     = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	wsMaxFrame = 4 << 20
)

const (
	opText   = 0x1
	opBinary = 0x2
	opClose  = 0x8
	opPing   = 0x9
	opPong   = 0xA
)

// wsConn is one websocket connection. Writes are serialized: a browser
// sends frames while the server is pushing output, and two writers on one
// socket interleave their bytes into garbage.
type wsConn struct {
	conn net.Conn
	br   *bufio.Reader
	mu   sync.Mutex
}

// upgrade turns an HTTP request into a websocket connection. Every check
// that can refuse the request happens before the connection is hijacked,
// because after the hijack there is no way to send an HTTP status.
func upgrade(w http.ResponseWriter, r *http.Request) (*wsConn, error) {
	if !strings.EqualFold(strings.TrimSpace(r.Header.Get("Upgrade")), "websocket") {
		return nil, errors.New("this endpoint speaks websocket only")
	}
	if !headerHasToken(r.Header, "Connection", "upgrade") {
		return nil, errors.New("this endpoint speaks websocket only")
	}
	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if key == "" {
		return nil, errors.New("missing websocket key")
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		return nil, errors.New("this connection cannot be upgraded")
	}
	conn, brw, err := hj.Hijack()
	if err != nil {
		return nil, err
	}
	sum := sha1.Sum([]byte(key + wsGUID))
	accept := base64.StdEncoding.EncodeToString(sum[:])
	resp := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + accept + "\r\n\r\n"
	if _, err := conn.Write([]byte(resp)); err != nil {
		conn.Close()
		return nil, err
	}
	return &wsConn{conn: conn, br: brw.Reader}, nil
}

// headerHasToken reports whether a comma separated header carries token.
func headerHasToken(h http.Header, name, token string) bool {
	for _, v := range h.Values(name) {
		for _, part := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(part), token) {
				return true
			}
		}
	}
	return false
}

// ReadMessage reads one message. Continuation frames are joined, because a
// large paste arrives split. A control frame in the middle of a split
// message does not throw the message away.
func (c *wsConn) ReadMessage() (byte, []byte, error) {
	var payload []byte
	dataOp := byte(0)
	for {
		fin, op, frame, err := c.readFrame()
		if err != nil {
			return 0, nil, err
		}
		switch op {
		case opPing, opPong, opClose:
			if dataOp == 0 {
				return op, frame, nil
			}
			// The control frame arrived between two halves of a split
			// message. A ping is answered and the message carries on; a
			// close ends the connection and the half message is dropped.
			switch op {
			case opPing:
				if err := c.WriteMessage(opPong, frame); err != nil {
					return 0, nil, err
				}
				continue
			case opClose:
				return opClose, frame, nil
			default:
				continue
			}
		}
		if dataOp == 0 {
			dataOp = op
		}
		payload = append(payload, frame...)
		if len(payload) > wsMaxFrame {
			return 0, nil, errors.New("websocket message too large")
		}
		if fin {
			return dataOp, payload, nil
		}
	}
}

func (c *wsConn) readFrame() (bool, byte, []byte, error) {
	var hdr [2]byte
	if _, err := io.ReadFull(c.br, hdr[:]); err != nil {
		return false, 0, nil, err
	}
	fin := hdr[0]&0x80 != 0
	op := hdr[0] & 0x0F
	masked := hdr[1]&0x80 != 0
	size := uint64(hdr[1] & 0x7F)
	switch size {
	case 126:
		var b [2]byte
		if _, err := io.ReadFull(c.br, b[:]); err != nil {
			return false, 0, nil, err
		}
		size = uint64(binary.BigEndian.Uint16(b[:]))
	case 127:
		var b [8]byte
		if _, err := io.ReadFull(c.br, b[:]); err != nil {
			return false, 0, nil, err
		}
		size = binary.BigEndian.Uint64(b[:])
	}
	// The size is checked as a uint64, before it becomes an int. A length
	// with its top bit set would be negative once it is an int, and a
	// negative length panics the reader.
	if size > wsMaxFrame {
		return false, 0, nil, errors.New("websocket frame too large")
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(c.br, mask[:]); err != nil {
			return false, 0, nil, err
		}
	}
	payload := make([]byte, size)
	if _, err := io.ReadFull(c.br, payload); err != nil {
		return false, 0, nil, err
	}
	if masked {
		for i := range payload {
			payload[i] ^= mask[i%4]
		}
	}
	return fin, op, payload, nil
}

// WriteMessage writes one unfragmented frame.
func (c *wsConn) WriteMessage(op byte, payload []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.conn.SetWriteDeadline(time.Now().Add(30 * time.Second))
	defer c.conn.SetWriteDeadline(time.Time{})

	n := len(payload)
	var hdr []byte
	switch {
	case n < 126:
		hdr = []byte{0x80 | op, byte(n)}
	case n < 65536:
		hdr = []byte{0x80 | op, 126, byte(n >> 8), byte(n)}
	default:
		hdr = make([]byte, 10)
		hdr[0] = 0x80 | op
		hdr[1] = 127
		binary.BigEndian.PutUint64(hdr[2:], uint64(n))
	}
	if _, err := c.conn.Write(hdr); err != nil {
		return err
	}
	if n > 0 {
		if _, err := c.conn.Write(payload); err != nil {
			return err
		}
	}
	return nil
}

// Close sends a close frame and hangs up.
func (c *wsConn) Close() error {
	c.WriteMessage(opClose, []byte{0x03, 0xe8}) // 1000, normal closure
	return c.conn.Close()
}
