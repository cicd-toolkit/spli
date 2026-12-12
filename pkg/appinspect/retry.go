package appinspect

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"time"
)

// ErrUnauthorized is returned when the API rejects the credentials or the
// token. It is never retried.
var ErrUnauthorized = errors.New("authentication failed")

// APIError is an error status returned by the API.
type APIError struct {
	Code    int
	Message string // the API's explanation
}

func (e *APIError) Error() string {
	return fmt.Sprintf("status %d: %s", e.Code, e.Message)
}

// retryable reports whether the request may succeed if sent again: the server
// failed or asked for patience. A request the server refused will be refused
// again.
func (e *APIError) retryable() bool {
	return e.Code >= http.StatusInternalServerError ||
		e.Code == http.StatusTooManyRequests || e.Code == http.StatusRequestTimeout
}

// policy describes how often a request is attempted and how long to wait
// before attempt n+1 (n counts the attempts already made, starting at 1).
type policy struct {
	attempts int
	delay    func(n int) time.Duration
}

var once = policy{attempts: 1}

// backoff waits n seconds plus up to one second of jitter.
func backoff(n int) time.Duration {
	return time.Duration((rand.Float64() + float64(n)) * float64(time.Second))
}

// pollDelay is the wait before status check n+1: five seconds at first, as
// most validations take seconds, then longer, up to half a minute.
func pollDelay(n int) time.Duration {
	return min(time.Duration(n)*5*time.Second, 30*time.Second)
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// do sends a request until it succeeds, fails for good or the policy is
// exhausted, and returns the body of the successful reply. build makes a
// fresh request for each attempt. A reply counts as a success when its status
// is below 400.
func (c *Client) do(ctx context.Context, p policy, build func() (*http.Request, error)) ([]byte, error) {
	var lastErr error
	for n := range p.attempts {
		if n > 0 {
			wait := p.delay(n)
			c.logf("Attempt %d of %d failed: %v; trying again in %s", n, p.attempts, lastErr, wait.Round(time.Millisecond))
			if err := c.sleep(ctx, wait); err != nil {
				return nil, err
			}
		}

		body, err := c.attempt(build)
		if err == nil {
			return body, nil
		}
		if statusErr, ok := errors.AsType[*APIError](err); errors.Is(err, ErrUnauthorized) || ctx.Err() != nil || (ok && !statusErr.retryable()) {
			return nil, err
		}
		lastErr = err
	}

	if p.attempts == 1 {
		return nil, lastErr
	}
	return nil, fmt.Errorf("giving up after %d attempts: %w", p.attempts, lastErr)
}

// attempt sends one request and returns its body, or an error for a failed
// exchange or an error status.
func (c *Client) attempt(build func() (*http.Request, error)) ([]byte, error) {
	req, err := build()
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	return body, statusError(resp.StatusCode, body)
}

// statusError turns an HTTP error status into an error carrying the message
// the API put in the response body.
func statusError(code int, body []byte) error {
	if code < http.StatusBadRequest {
		return nil
	}

	var reply struct {
		Msg         string `json:"msg"`
		Message     string `json:"message"`
		Description string `json:"description"`
	}
	_ = json.Unmarshal(body, &reply) // a non-JSON body just leaves the message unknown
	message := cmp.Or(reply.Msg, reply.Message, reply.Description, "unknown error")
	if code == http.StatusUnauthorized {
		return fmt.Errorf("%w: %s", ErrUnauthorized, message)
	}
	return &APIError{Code: code, Message: message}
}
