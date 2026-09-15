package httpjson

import (
	"encoding/json"
	"log"
	"net/http"
)

// Encode writes the JSON encoding of v to the response writer.
// If v can not be encoded, it logs the error and responds with 500.
func Encode(w http.ResponseWriter, v any, code int) {
	b, err := json.Marshal(v)
	if err != nil {
		log.Printf("httpjson: encode: %v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(code)
	if _, err := w.Write(b); err != nil {
		log.Printf("httpjson: write: %v", err)
	}
}
