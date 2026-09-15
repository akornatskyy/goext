// Package httpjson provides JSON encoding/decoding utilities for HTTP handlers.
package httpjson

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"

	"github.com/akornatskyy/goext/errorstate"
)

var (
	errUnexpectedContentType = errorstate.Single(&errorstate.Detail{
		Domain:   "HTTP",
		Type:     "header",
		Location: "Content-Type",
		Reason:   "unexpected content type",
		Message:  "Expecting 'application/json' content type.",
	})
)

// Decode reads n bytes from request body as JSON-encoded
// value and stores it in the value pointed to by v.
func Decode(r *http.Request, v any, n int64) error {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return errUnexpectedContentType
	}
	reader := &io.LimitedReader{R: r.Body, N: n}
	dec := json.NewDecoder(reader)
	err := dec.Decode(v)
	if err == nil && dec.More() {
		err = errors.New("unexpected data after top-level value")
	}
	if err != nil {
		if reader.N == 0 {
			return errorstate.Single(&errorstate.Detail{
				Domain:   "HTTP",
				Type:     "reader",
				Location: "HTTP request body",
				Reason:   "request entity too large",
				Message:  fmt.Sprintf("Request body size is limited to %d bytes.", n),
			})
		}
		return errorstate.Single(&errorstate.Detail{
			Domain:   "JSON",
			Type:     "decode",
			Location: "HTTP request body",
			Reason:   err.Error(),
			Message:  "Unable to parse JSON.",
		})
	}
	return nil
}
