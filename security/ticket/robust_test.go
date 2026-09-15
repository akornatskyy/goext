package ticket_test

import (
	"crypto/sha256"
	"testing"

	"github.com/akornatskyy/goext/security/ticket"
)

func TestCipherShortInput(t *testing.T) {
	c := ticket.NewCipher([]byte("1234567890123456"))
	if _, err := c.DecodeString("AAAA"); err == nil {
		t.Fatal("expected error")
	}
}

func TestSignerDoesNotMutateInput(t *testing.T) {
	s := ticket.NewSigner(sha256.New, []byte("k"))
	src := make([]byte, 3, 100)
	copy(src, "abc")
	if _, err := s.EncodeToString(src); err != nil {
		t.Fatal(err)
	}
	for _, b := range src[3:100] { //nolint:gosec // cap is 100
		if b != 0 {
			t.Fatal("caller backing array modified")
		}
	}
}
