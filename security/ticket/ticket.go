package ticket

import (
	"encoding/binary"
	"errors"
	"math"
	"time"
)

// Ticket is a signed, expiring token.
type Ticket struct {
	MaxAge time.Duration
	Signer *Signer
}

var (
	// ErrExpired is returned when a ticket is past its lifetime.
	ErrExpired = errors.New("expired")
)

func (t *Ticket) EncodeToString(b []byte) (string, error) {
	buf := make([]byte, binary.MaxVarintLen64)
	expires := time.Now().Add(t.MaxAge).Unix()
	n := binary.PutVarint(buf, expires)
	return t.Signer.EncodeToString(append(buf[:n], b...))
}

func (t *Ticket) DecodeString(s string) ([]byte, int, error) {
	b, err := t.Signer.DecodeString(s)
	if err != nil {
		return nil, 0, err
	}
	expires, n := binary.Varint(b)
	if n <= 0 {
		return nil, 0, errInvalidLength
	}
	remaining := expires - time.Now().Unix()
	if remaining <= 0 {
		return nil, int(remaining), ErrExpired
	}
	if remaining > math.MaxInt32 {
		remaining = math.MaxInt32
	}
	return b[n:], int(remaining), nil
}
