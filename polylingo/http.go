package polylingo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const defaultBaseURL = "https://api.usepolylingo.com/v1"

type apiClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func newAPIClient(apiKey, baseURL string, timeout time.Duration) *apiClient {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	baseURL = strings.TrimSuffix(baseURL, "/")
	return &apiClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (a *apiClient) doJSON(ctx context.Context, method, path string, reqBody any, expectStatus int, respBody any) error {
	var bodyReader io.Reader
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, a.baseURL+path, bodyReader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+a.apiKey)
	req.Header.Set("Accept", "application/json")
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := a.httpClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return &PolyLingoError{
				Status:  408,
				Code:    "timeout",
				Message: fmt.Sprintf("Request timed out after %s", a.httpClient.Timeout),
			}
		}
		return err
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if res.StatusCode != expectStatus {
		return errorFromResponse(res.StatusCode, raw, res.Header)
	}

	if respBody == nil || len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, respBody); err != nil {
		return err
	}
	return nil
}

type apiErrJSON struct {
	Error      string          `json:"error"`
	Message    string          `json:"message"`
	RetryAfter json.RawMessage `json:"retry_after"`
}

func errorFromResponse(status int, body []byte, hdr http.Header) error {
	var obj apiErrJSON
	if len(body) > 0 {
		if err := json.Unmarshal(body, &obj); err != nil {
			obj = apiErrJSON{
				Error:   "unknown_error",
				Message: string(body),
			}
		}
	} else {
		obj = apiErrJSON{
			Error:   "unknown_error",
			Message: fmt.Sprintf("Request failed with status %d", status),
		}
	}
	code := obj.Error
	if code == "" {
		code = "unknown_error"
	}
	msg := obj.Message
	if msg == "" {
		msg = fmt.Sprintf("Request failed with status %d", status)
	}
	base := PolyLingoError{Status: status, Code: code, Message: msg}

	switch status {
	case http.StatusUnauthorized:
		return &AuthError{PolyLingoError: base}
	case http.StatusTooManyRequests:
		ra := parseRetryAfter(obj.RetryAfter, hdr.Get("Retry-After"))
		return &RateLimitError{PolyLingoError: base, RetryAfter: ra}
	default:
		return &base
	}
}

func parseRetryAfter(raw json.RawMessage, header string) *int {
	if len(raw) > 0 {
		var n int
		if err := json.Unmarshal(raw, &n); err == nil && n >= 0 {
			return &n
		}
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			if v, err := strconv.Atoi(strings.TrimSpace(s)); err == nil && v >= 0 {
				return &v
			}
		}
	}
	if header != "" {
		if v, err := strconv.Atoi(strings.TrimSpace(header)); err == nil && v >= 0 {
			return &v
		}
	}
	return nil
}
