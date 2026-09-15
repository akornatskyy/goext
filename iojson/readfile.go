// Package iojson provides JSON file I/O utilities.
package iojson

import (
	"encoding/json"
	"fmt"
	"os"
)

// ReadFile reads the file named by filename as JSON-encoded
// value and stores it in the value pointed to by v.
func ReadFile(filename string, v any) error {
	value, err := os.ReadFile(filename) // #nosec G304
	if err != nil {
		return err
	}
	if err := json.Unmarshal(value, v); err != nil {
		return fmt.Errorf("%s: %w", filename, err)
	}
	return nil
}
