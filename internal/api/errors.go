package api

import (
	"fmt"
	"strings"
)

type TopicSuggestion struct {
	Topic      string  `json:"topic"`
	Similarity float64 `json:"similarity"`
	Priority   string  `json:"priority"`
	Lifecycle  string  `json:"lifecycle"`
}

type APIError struct {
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
