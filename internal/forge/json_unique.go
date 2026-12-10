package forge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"unicode/utf8"
)

// rejectDuplicateJSONKeys prevents silently replacing earlier contract definitions.
// A duplicate at any nested depth is an ambiguous specification, not a valid override.
func rejectDuplicateJSONKeys(data []byte) error {
	if !utf8.Valid(data) {
		return fmt.Errorf("input is not valid UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	var value func(depth int) error
	value = func(depth int) error {
		if depth > 128 {
			return fmt.Errorf("JSON nesting exceeds 128")
		}
		token, err := dec.Token()
		if err != nil {
			return err
		}
		delim, ok := token.(json.Delim)
		if !ok {
			return nil
		}
		switch delim {
		case '{':
			seen := map[string]bool{}
			for dec.More() {
				token, e := dec.Token()
				if e != nil {
					return e
				}
				key, ok := token.(string)
				if !ok {
					return fmt.Errorf("expected object key")
				}
				if seen[key] {
					return fmt.Errorf("duplicate JSON key %q", key)
				}
				seen[key] = true
				if e = value(depth + 1); e != nil {
					return e
				}
			}
			_, err = dec.Token()
			return err
		case '[':
			for dec.More() {
				if e := value(depth + 1); e != nil {
					return e
				}
			}
			_, err = dec.Token()
			return err
		default:
			return fmt.Errorf("unexpected JSON closing delimiter")
		}
	}
	if err := value(0); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		if err == nil {
			return fmt.Errorf("multiple JSON root values")
		}
		return err
	}
	return nil
}
