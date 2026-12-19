// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package figmarest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testToken = "invented-token-for-transport-tests"

func localClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := NewClient(testToken)
	if err != nil {
		t.Fatal(err)
	}
	client.baseURL = server.URL
	return client
}

func TestClientVariablesShouldReadAndApplyOneBatch(t *testing.T) {
	var requests []string
	body := `{"variableCollections":[{"action":"CREATE","id":"collection","name":"Tokens","initialModeId":"mode"}],"variables":[{"action":"UPDATE","id":"VariableID:1:2","name":"Renamed"}],"variableModeValues":[{"variableId":"VariableID:1:2","modeId":"mode","value":{"type":"VARIABLE_ALIAS","id":"VariableID:3:4"}}]}`
	client := localClient(t, func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if got := r.Header.Get("X-Figma-Token"); got != testToken {
			t.Error("missing test authentication")
		}
		switch r.Method {
		case http.MethodGet:
			_, _ = io.WriteString(w, `{"status":200,"error":false,"meta":{"variables":{"VariableID:1:2":{"name":"Original","key":"abc"}},"variableCollections":{}}}`)
		case http.MethodPost:
			data, err := io.ReadAll(r.Body)
			if err != nil || string(data) != body || r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("unexpected batch: %s, %v", data, err)
			}
			_, _ = io.WriteString(w, `{"status":200,"error":false,"meta":{"tempIdToRealId":{"collection":"VariableCollectionId:2:4"}}}`)
		default:
			t.Error("unexpected request method")
		}
	})
	if got, err := client.LocalVariables(context.Background(), "DesignKey123"); err != nil || !strings.Contains(string(got), "Original") {
		t.Fatalf("local variables: %s, %v", got, err)
	}
	if got, err := client.ApplyVariables(context.Background(), "DesignKey123", json.RawMessage(body)); err != nil || !strings.Contains(string(got), "VariableCollectionId:2:4") {
		t.Fatalf("apply variables: %s, %v", got, err)
	}
	if actual := strings.Join(requests, ";"); actual != "GET /v1/files/DesignKey123/variables/local;POST /v1/files/DesignKey123/variables" {
		t.Errorf("requests: %s", actual)
	}
}

func TestClientRefusesForbiddenAndNeverEchoesResponse(t *testing.T) {
	for _, item := range []struct {
		status  int
		message string
	}{
		{401, "FIGMA_TOKEN"},
		{403, "Enterprise"},
		{404, "file key"},
		{500, "retry"},
		{400, "batch"},
		{302, "redirect"},
	} {
		t.Run(fmt.Sprint(item.status), func(t *testing.T) {
			client := localClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(item.status)
				_, _ = io.WriteString(w, testToken)
			})
			_, err := client.LocalVariables(context.Background(), "DesignKey")
			var failure *RequestError
			if !errors.As(err, &failure) || failure.Status != item.status || !strings.Contains(err.Error(), item.message) || strings.Contains(err.Error(), testToken) {
				t.Fatalf("unexpected status %d error: %v", item.status, err)
			}
		})
	}
}

func TestClientRateLimitingRespectsRetryAfterWithoutUnboundedWait(t *testing.T) {
	calls := 0
	client := localClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("Retry-After", "3")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, testToken)
			return
		}
		_, _ = io.WriteString(w, `{"status":200,"error":false,"meta":{}}`)
	})
	client.wait = func(_ context.Context, delay time.Duration) error {
		if delay != 3*time.Second {
			t.Errorf("retry delay: %s", delay)
		}
		return nil
	}
	if _, err := client.LocalVariables(context.Background(), "DesignKey"); err != nil || calls != 2 {
		t.Fatalf("retry: %d, %v", calls, err)
	}
	for _, after := range []string{"", "later", "3600", "0"} {
		t.Run(after, func(t *testing.T) {
			calls := 0
			client := localClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Retry-After", after)
				w.WriteHeader(http.StatusTooManyRequests)
			})
			client.wait = func(context.Context, time.Duration) error { return nil }
			_, err := client.ApplyVariables(context.Background(), "DesignKey", json.RawMessage(`{}`))
			var failure *RequestError
			want := 1
			if after == "0" {
				want = 2
			}
			if !errors.As(err, &failure) || failure.Status != 429 || calls != want || strings.Contains(err.Error(), testToken) {
				t.Fatalf("retry %q called %d: %v", after, calls, err)
			}
		})
	}
}

func TestClientRejectsUnconfiguredTokenAndInvalidRequestBeforeNetwork(t *testing.T) {
	for _, token := range []string{"", "\n" + testToken, testToken + "\t", "contains space"} {
		if _, err := NewClient(token); err == nil || strings.Contains(err.Error(), testToken) {
			t.Fatalf("invalid token: %v", err)
		}
	}
	client := localClient(t, func(http.ResponseWriter, *http.Request) { t.Error("invalid request reached server") })
	for _, key := range []string{"", "../key", "https://example.test", "a?b", "a#b", strings.Repeat("x", 129)} {
		if _, err := client.LocalVariables(context.Background(), key); err == nil {
			t.Errorf("accepted invalid key %q", key)
		}
	}
	for _, body := range []json.RawMessage{nil, json.RawMessage("bad"), json.RawMessage("[]"), json.RawMessage("null"), json.RawMessage(strings.Repeat(" ", maxBatchBytes+1))} {
		if _, err := client.ApplyVariables(context.Background(), "DesignKey", body); err == nil {
			t.Error("accepted invalid batch")
		}
	}
}

func TestClientDoesNotFollowRedirectOrExposeInvalidResponse(t *testing.T) {
	sink := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("unexpected destination request") }))
	defer sink.Close()
	for _, response := range []string{"not JSON " + testToken, `{"status":200,"error":true,"meta":{}}`, `{"status":200,"error":false,"meta":null}`, `{"status":200,"error":false,"meta":[]}`, `{"status":400,"error":false,"meta":{}}`, strings.Repeat(" ", maxResponseBytes+1)} {
		client := localClient(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, response) })
		if _, err := client.LocalVariables(context.Background(), "DesignKey"); err == nil || strings.Contains(err.Error(), testToken) {
			t.Errorf("invalid response accepted or exposed: %v", err)
		}
	}
	client := localClient(t, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, sink.URL, http.StatusFound) })
	if _, err := client.LocalVariables(context.Background(), "DesignKey"); err == nil {
		t.Error("redirect accepted")
	}
}

func TestClientCancellationPreservesCauseWithoutReplayingBatch(t *testing.T) {
	client := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "1")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	client.wait = func(context.Context, time.Duration) error { return context.Canceled }
	if _, err := client.ApplyVariables(context.Background(), "DesignKey", json.RawMessage(`{}`)); !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), testToken) {
		t.Fatalf("rate-limit wait cancellation: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.LocalVariables(ctx, "DesignKey"); !errors.Is(err, context.Canceled) {
		t.Fatalf("request cancellation: %v", err)
	}
	if err := waitForRetry(ctx, time.Minute); !errors.Is(err, context.Canceled) {
		t.Fatalf("context-aware delay: %v", err)
	}
	if err := waitForRetry(context.Background(), 0); err != nil {
		t.Fatalf("zero delay: %v", err)
	}
	client.baseURL = "://invalid"
	if _, err := client.LocalVariables(context.Background(), "DesignKey"); err == nil || strings.Contains(err.Error(), "://invalid") {
		t.Fatalf("invalid request preparation: %v", err)
	}
}

func TestClientAndRequestErrorsNeverExposeCredentialsInFormatting(t *testing.T) {
	client, err := NewClient(testToken)
	if err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		for _, value := range []any{client, *client, &RequestError{reason: "Figma request refused", cause: fmt.Errorf("transport refused %s", testToken)}, RequestError{reason: "Figma request refused", cause: fmt.Errorf("transport refused %s", testToken)}} {
			if strings.Contains(fmt.Sprintf(format, value), testToken) {
				t.Errorf("unsafe debug format %s", format)
			}
		}
	}
}
