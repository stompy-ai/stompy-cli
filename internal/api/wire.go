package api

import "encoding/json"

// wireResponse retains the sanitized response alongside the typed view used
// by human formatters. Keep it private so marshaling a nested item or a
// different command's typed result never adds a second copy of the payload.
type wireResponse struct {
	data json.RawMessage
}

func (r *wireResponse) WireJSON() json.RawMessage { return r.data }
func (r *wireResponse) retainJSON(data []byte)    { r.data = data }

func decodeResponse(data []byte, result any) error {
	if err := json.Unmarshal(data, result); err != nil {
		return err
	}
	if r, ok := result.(interface{ retainJSON([]byte) }); ok {
		r.retainJSON(data)
	}
	return nil
}
