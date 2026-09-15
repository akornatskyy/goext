package httptoken

import (
	"encoding"
	"net/http"
	"time"

	"github.com/akornatskyy/goext/security/ticket"
)

// CookieToken stores a signed ticket in an HTTP cookie.
type CookieToken struct {
	Name   string
	Ticket *ticket.Ticket
	// Secure marks the cookie as HTTPS only (off by default).
	Secure bool
}

// Write marshals p and sets it as a signed cookie.
func (t *CookieToken) Write(w http.ResponseWriter, p encoding.BinaryMarshaler) error {
	b, err := p.MarshalBinary()
	if err != nil {
		return err
	}
	token, err := t.Ticket.EncodeToString(b)
	if err != nil {
		return err
	}
	http.SetCookie(w, t.cookie(token))
	return nil
}

// Authorize validates the cookie, refreshes it when half expired and
// unmarshals the payload into p (p may be an untyped nil).
func (t *CookieToken) Authorize(w http.ResponseWriter, r *http.Request, p encoding.BinaryUnmarshaler) error {
	c, err := r.Cookie(t.Name)
	if err != nil {
		return err
	}
	b, remaining, err := t.Ticket.DecodeString(c.Value)
	if err != nil {
		return err
	}
	if remaining < int(t.Ticket.MaxAge/time.Second)/2 {
		// a failed refresh must not reject a still valid ticket
		if token, err := t.Ticket.EncodeToString(b); err == nil {
			http.SetCookie(w, t.cookie(token))
		}
	}
	if p == nil {
		return nil
	}
	return p.UnmarshalBinary(b)
}

// Invalidate expires the cookie.
func (t *CookieToken) Invalidate(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure is configurable
		Name:     t.Name,
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		Secure:   t.Secure,
		HttpOnly: true,
	})
}

func (t *CookieToken) cookie(value string) *http.Cookie {
	return &http.Cookie{ //nolint:gosec // Secure is configurable
		Name:     t.Name,
		Path:     "/",
		Expires:  time.Now().Add(t.Ticket.MaxAge),
		HttpOnly: true,
		Secure:   t.Secure,
		Value:    value,
	}
}
