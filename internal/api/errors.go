package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type TopicSuggestion struct {
	Topic      string  `json:"topic"`
	Similarity float64 `json:"similarity"`
	Priority   string  `json:"priority"`
	Lifecycle  string  `json:"lifecycle"`
}

type APIError struct {
	payload    json.RawMessage
	DidYouMean []TopicSuggestion `json:"did_you_mean,omitempty"`
	StatusCode int               `json:"status_code"`
	Message    string            `json:"message"`
	Detail     string            `json:"detail,omitempty"`
	// ErrorCode is the STOMPY-1870 sibling beside `detail` (e.g.
	// UNIT_CAP_REACHED, STOMPY-2202). It rides next to the sentence, never
	// nested inside it, so a script can branch on the code without parsing
	// prose while a human still reads the sentence.
	ErrorCode string `json:"error_code,omitempty"`
}

func (e *APIError) Error() string {
	prefix := fmt.Sprintf("API error %d", e.StatusCode)
	if e.ErrorCode != "" {
		prefix += fmt.Sprintf(" [%s]", e.ErrorCode)
	}
	message := prefix + ": " + e.Message
	if e.Detail != "" {
		message += " — " + e.Detail
	}
	var topics []string
	for _, suggestion := range e.DidYouMean {
		if suggestion.Topic != "" {
			topics = append(topics, fmt.Sprintf("%q", suggestion.Topic))
		}
	}
	if len(topics) > 0 {
		message += ". Did you mean " + strings.Join(topics, ", ") + "?"
	}
	return message
}

// Keep the response for commands that expose REST JSON on refusals too.
// The disposition writer uses code on 503 and error_code on domain refusals.
func responseError(method string, status int, body []byte) *APIError {
	e := &APIError{}
	wire := struct {
		*APIError
		Code json.RawMessage `json:"code"`
	}{APIError: e}
	if err := json.Unmarshal(body, &wire); err != nil && !isRetryableStatus(status) {
		e.Message = string(body)
	}
	if e.ErrorCode == "" && wire.Code != nil {
		_ = json.Unmarshal(wire.Code, &e.ErrorCode)
	}
	e.StatusCode = status
	// A typed refusal describes a known outcome. A bare gateway error does not.
	if !isRead(method) && isRetryableStatus(status) && e.Detail == "" && e.ErrorCode == "" {
		e.Message = http.StatusText(status) + ". " + uncertainWrite
	}
	if json.Valid(body) {
		e.payload = body
	}
	return e
}

// File and account-key routes put the human refusal inside FastAPI's detail.
func nestedDetail(body []byte) (string, string) {
	var wire struct {
		Detail struct{ Code, Message string }
	}
	if json.Unmarshal(body, &wire) != nil {
		return "", ""
	}
	return wire.Detail.Code, wire.Detail.Message
}
