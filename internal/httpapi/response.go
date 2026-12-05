package httpapi

import (
	"encoding/json"
	"fmt"
)

const (
	categoryLoading = "loading"
	textLoading     = "waiting for the first poll"
)

type responseError struct {
	Category string `json:"category"`
	Text     string `json:"text"`
}

type response struct {
	OK     bool            `json:"ok"`
	Record json.RawMessage `json:"record,omitempty"`
	Error  *responseError  `json:"error,omitempty"`
}

// BuildLoading returns the response served before the first poll.
func BuildLoading() []byte {
	// can't fail: only strings and a bool
	res, _ := json.Marshal(response{OK: false, Error: &responseError{Category: categoryLoading, Text: textLoading}})
	return res
}

// BuildError returns the response for a failed poll.
// lastRecord is the last successful record, or nil if there was none.
func BuildError(category, text string, lastRecord json.RawMessage) ([]byte, error) {
	res, err := json.Marshal(response{OK: false, Error: &responseError{Category: category, Text: text}, Record: lastRecord})
	if err != nil {
		return nil, fmt.Errorf("build error response: %w", err)
	}
	return res, nil
}

// BuildRecord returns the response for a successful poll.
func BuildRecord(record json.RawMessage) ([]byte, error) {
	res, err := json.Marshal(response{OK: true, Record: record})
	if err != nil {
		return nil, fmt.Errorf("build record response: %w", err)
	}
	return res, nil
}
