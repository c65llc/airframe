// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Package figmarest is the CLI's bounded Figma Variables REST transport.
// It performs no project reads or writes and never reports response bodies.
package figmarest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	figmaOrigin      = "https://api.figma.com"
	maxBatchBytes    = 16 << 20
	maxResponseBytes = 32 << 20
	maxRetryAfter    = 60 * time.Second
	requestTimeout   = 45 * time.Second
)

var fileKeyPattern = regexp.MustCompile(`^[a-zA-Z0-9]{1,128}$`)

// Client reads and applies variable batches at Figma's official API origin.
// Credentials are supplied by the CLI at runtime and never persisted.
type Client struct {
	token   string
	baseURL string
	http    *http.Client
	wait    func(context.Context, time.Duration) error
}

// String describes the client without its runtime credential.
func (Client) String() string { return "Figma Variables REST client" }

// GoString keeps debug representations credential-free.
func (Client) GoString() string { return "figmarest.Client{}" }

// RequestError is a safe, actionable transport refusal. Its message does not
// include request headers, rejected input, provider response bodies or URLs.
type RequestError struct {
	Status     int
	RetryAfter time.Duration
	reason     string
	cause      error
}

// Error returns the fixed reason and next step.
func (e RequestError) Error() string { return e.reason }

// GoString describes the safe error without expanding its retained cause.
func (e RequestError) GoString() string { return e.Error() }

// Unwrap retains the underlying local transport or decoder cause.
func (e *RequestError) Unwrap() error { return e.cause }

// NewClient prepares an authenticated Variables client. A token must be a
// nonempty, bounded value without whitespace or control characters.
func NewClient(token string) (*Client, error) {
	if token == "" || len(token) > 4096 || strings.ContainsFunc(token, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) {
		return nil, &RequestError{reason: "Figma authentication is missing or invalid. Set FIGMA_TOKEN to a valid personal access token and retry"}
	}
	return &Client{
		token: token, baseURL: figmaOrigin, wait: waitForRetry,
		http: &http.Client{
			Timeout: requestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

// LocalVariables reads one file's Variables REST metadata. The raw metadata
// preserves variable types, values, collections and native identifiers for the
// importer to validate. Only authentication, response shape and size are
// validated by this transport.
func (c *Client) LocalVariables(ctx context.Context, key string) (json.RawMessage, error) {
	return c.request(ctx, http.MethodGet, key, "/local", nil)
}

// ApplyVariables sends one already planned atomic batch. It returns Figma's
// metadata, including assigned IDs. Only a server rate-limit refusal may
// trigger a retry; an ambiguous transport or server error is never replayed.
func (c *Client) ApplyVariables(ctx context.Context, key string, batch json.RawMessage) (json.RawMessage, error) {
	if len(batch) > maxBatchBytes || !jsonObject(batch) {
		return nil, &RequestError{reason: "Figma variables batch must be a JSON object at most 16 MiB. Check the generated plan and retry"}
	}
	return c.request(ctx, http.MethodPost, key, "", batch)
}

func (c *Client) request(ctx context.Context, method, key, suffix string, data []byte) (json.RawMessage, error) {
	if !fileKeyPattern.MatchString(key) {
		return nil, &RequestError{reason: "Figma file key is invalid. Copy the file or branch key from its Figma URL and retry"}
	}
	endpoint := c.baseURL + "/v1/files/" + key + "/variables" + suffix
	for attempt := 0; ; attempt++ {
		meta, err := c.send(ctx, method, endpoint, data)
		var failure *RequestError
		if err == nil || attempt > 0 || !errors.As(err, &failure) ||
			failure.Status != http.StatusTooManyRequests || failure.RetryAfter < 0 || failure.RetryAfter > maxRetryAfter {
			return meta, err
		}
		if err := c.wait(ctx, failure.RetryAfter); err != nil {
			return nil, &RequestError{reason: "Figma retry was canceled. Run the command again when ready", cause: err}
		}
	}
}

func (c *Client) send(ctx context.Context, method, endpoint string, data []byte) (json.RawMessage, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, &RequestError{reason: "Figma request could not be prepared. Check the configuration and retry", cause: err}
	}
	req.Header.Set("X-Figma-Token", c.token)
	req.Header.Set("Accept", "application/json")
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(req)
	if err != nil {
		return nil, &RequestError{reason: "Figma request did not complete. Check the connection and current file state before attempting another sync", cause: err}
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, statusError(response.StatusCode, response.Header.Get("Retry-After"))
	}
	return readMetadata(response.Body)
}

func readMetadata(body io.Reader) (json.RawMessage, error) {
	data, err := io.ReadAll(io.LimitReader(body, maxResponseBytes+1))
	if err != nil || len(data) > maxResponseBytes {
		return nil, &RequestError{reason: "Figma response could not be read within the 32 MiB limit. Check the connection or reduce the file's variables and retry", cause: err}
	}
	var envelope struct {
		Status int             `json:"status"`
		Error  bool            `json:"error"`
		Meta   json.RawMessage `json:"meta"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil || envelope.Status != http.StatusOK ||
		envelope.Error || !jsonObject(envelope.Meta) {
		return nil, &RequestError{reason: "Figma returned an invalid variables response. Check file access and the current file state before retrying", cause: err}
	}
	return envelope.Meta, nil
}

func jsonObject(data []byte) bool {
	trimmed := bytes.TrimSpace(data)
	return len(trimmed) > 0 && trimmed[0] == '{' && json.Valid(trimmed)
}

func statusError(status int, retryHeader string) *RequestError {
	failure := &RequestError{Status: status}
	switch status {
	case http.StatusUnauthorized:
		failure.reason = "Figma refused authentication. Check FIGMA_TOKEN and retry"
	case http.StatusForbidden:
		failure.reason = "Figma Variables REST requires Enterprise access, an eligible seat and variable scopes. Check file permissions or use the suite Figma plugin (#146)"
	case http.StatusNotFound:
		failure.reason = "Figma file was not found. Check the file key and token's access"
	case http.StatusBadRequest:
		failure.reason = "Figma rejected the variables request. Check the file key and generated batch before retrying"
	case http.StatusTooManyRequests:
		failure.RetryAfter = -1
		failure.reason = "Figma rate limit reached. Wait until the provider allows another request and retry"
		if seconds, err := strconv.ParseUint(retryHeader, 10, 32); err == nil {
			failure.RetryAfter = time.Duration(seconds) * time.Second
			failure.reason = fmt.Sprintf("Figma rate limit reached. Wait %s before retrying", failure.RetryAfter)
		}
	default:
		if status >= 300 && status < 400 {
			failure.reason = "Figma returned an unexpected redirect. Check provider availability and retry"
		} else {
			failure.reason = fmt.Sprintf("Figma returned HTTP %d. Check provider availability and the current file state before retry", status)
		}
	}
	return failure
}

func waitForRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
