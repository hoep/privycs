package services

// Service-layer sentinel error types. Handlers map them to HTTP status codes via
// errors.As; any error that is none of these maps to 500.

// ValidationError marks a service-level input-validation failure. Handlers map
// it to HTTP 400 (with Msg verbatim). Err optionally carries the underlying
// detail (e.g. a parser error) that a handler wants to surface in the response
// body; it is nil when there is no detail.
type ValidationError struct {
	Msg string
	Err error
}

func (e *ValidationError) Error() string { return e.Msg }

func (e *ValidationError) Unwrap() error { return e.Err }

// ConflictError marks a uniqueness/duplicate conflict. Handlers map it to HTTP
// 409 (with Msg verbatim).
type ConflictError struct {
	Msg string
}

func (e *ConflictError) Error() string { return e.Msg }

// NotFoundError marks a missing entity. Handlers map it to HTTP 404 (with Msg
// verbatim).
type NotFoundError struct {
	Msg string
}

func (e *NotFoundError) Error() string { return e.Msg }
