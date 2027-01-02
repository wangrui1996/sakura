package platform

import "errors"

// Retryable describes a transient failure, never permission to replay a write.
type responseError struct {
	Invalid   []int  `json:"invalid_indices,omitempty"`
	Code      string `json:"code"`
	Message   string `json:"error"`
	Retryable bool   `json:"retryable"`
}

func problem(err error, status int, message string) responseError {
	var coded CodedFailure
	code := defaultCodes[status]
	if errors.As(err, &coded) {
		code = coded.Code
	}
	if code == "" {
		code = "REQUEST_FAILED"
	}
	payload := responseError{Code: code, Message: message, Retryable: status == 408 || status == 429 || status >= 500}
	var rows InvalidRows
	if errors.As(err, &rows) {
		payload.Invalid = rows.Indices
	}
	return payload
}

var defaultCodes = map[int]string{
	400: "INVALID_ARGUMENT", 401: "UNAUTHORIZED", 403: "FORBIDDEN", 404: "NOT_FOUND",
	408: "TIMEOUT", 409: "CONFLICT", 413: "BODY_TOO_LARGE", 429: "RATE_LIMITED", 500: "INTERNAL_ERROR",
}

func BusinessError(status int, code, message string) error {
	return CodedFailure{Failure: Failure{status, message}, Code: code}
}

type InvalidRows struct {
	Indices []int
}

func (e InvalidRows) Error() string { return "部分浏览位置无效" }
func (e InvalidRows) Unwrap() error { return Bad(e.Error()) }
