package polylingo

import "fmt"

// PolyLingoError is the base error for API failures.
type PolyLingoError struct {
	Status  int
	Code    string
	Message string
}

func (e *PolyLingoError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// AuthError is returned for HTTP 401 responses.
type AuthError struct {
	PolyLingoError
}

// RateLimitError is returned for HTTP 429 responses.
type RateLimitError struct {
	PolyLingoError
	// RetryAfter is seconds until retry, when the API or Retry-After header provides it.
	RetryAfter *int
}

func (e *RateLimitError) Error() string {
	if e == nil {
		return ""
	}
	return e.PolyLingoError.Message
}

// JobFailedError is returned when a job fails, completed payload is invalid, or polling times out.
type JobFailedError struct {
	PolyLingoError
	JobID string
}

func (e *JobFailedError) Error() string {
	if e == nil {
		return ""
	}
	if e.JobID != "" {
		return fmt.Sprintf("%s (job_id=%s)", e.PolyLingoError.Message, e.JobID)
	}
	return e.PolyLingoError.Message
}
