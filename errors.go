package serpsu25

import (
	"encoding/json"
	"fmt"
)

// APIError is returned for any non-2xx API response, parsed from GlobalErrorModel.
type APIError struct {
	StatusCode  int             // HTTP status
	Message     string          // errorMessage
	TracingID   string          // errorTracingId
	InvalidData json.RawMessage // invalidData (validation details, may be nil)
}

func (e *APIError) Error() string {
	if e.TracingID != "" {
		return fmt.Sprintf("serpsu25: %d: %s (trace %s)", e.StatusCode, e.Message, e.TracingID)
	}
	return fmt.Sprintf("serpsu25: %d: %s", e.StatusCode, e.Message)
}

type globalErrorModel struct {
	ErrorMessage   string          `json:"errorMessage"`
	ErrorTracingID string          `json:"errorTracingId"`
	InvalidData    json.RawMessage `json:"invalidData"`
}

func parseAPIError(status int, body []byte) *APIError {
	e := &APIError{StatusCode: status}
	var g globalErrorModel
	if len(body) > 0 && json.Unmarshal(body, &g) == nil {
		e.Message = g.ErrorMessage
		e.TracingID = g.ErrorTracingID
		e.InvalidData = g.InvalidData
	}
	if e.Message == "" {
		e.Message = fmt.Sprintf("request failed with status %d", status)
	}
	return e
}
