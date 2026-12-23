/*
 * SPDX-FileCopyrightText: The migadu-client.go Authors
 * SPDX-License-Identifier: 0BSD
 */

package client_test

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metio/migadu-client.go/client"
	"github.com/metio/migadu-client.go/model"
)

// stall blocks the handler for d or until the client gives up on the request,
// so that closing the server never waits for a stalled handler.
func stall(r *http.Request, d time.Duration) {
	select {
	case <-time.After(d):
	case <-r.Context().Done():
	}
}

func newRetryClient(t *testing.T, endpoint string, timeout time.Duration, opts ...client.Option) *client.MigaduClient {
	t.Helper()
	username := "username"
	token := "token"
	c, err := client.New(&endpoint, &username, &token, timeout, opts...)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestRetry_RetriesPerAttemptTimeout(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		stall(r, 300*time.Millisecond)
	}))
	defer server.Close()

	c := newRetryClient(t, server.URL, 100*time.Millisecond, client.WithRetry(2, 10*time.Millisecond))
	_, err := c.GetMailboxes(context.Background(), "example.com")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
	if got := requests.Load(); got != 3 {
		t.Errorf("requests = %d, want 3", got)
	}
}

func TestRetry_SucceedsAfterPerAttemptTimeout(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) == 1 {
			stall(r, 2*time.Second)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	c := newRetryClient(t, server.URL, 100*time.Millisecond, client.WithRetry(2, 10*time.Millisecond))
	if _, err := c.GetMailboxes(context.Background(), "example.com"); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
	if got := requests.Load(); got != 2 {
		t.Errorf("requests = %d, want 2", got)
	}
}

func TestRetry_ReplaysBodyAfterTimeout(t *testing.T) {
	var (
		mu     sync.Mutex
		bodies []string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(body))
		n := len(bodies)
		mu.Unlock()
		if n == 1 {
			stall(r, 2*time.Second)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	c := newRetryClient(t, server.URL, 100*time.Millisecond, client.WithRetry(2, 10*time.Millisecond))
	alias := &model.Alias{LocalPart: "alias", Destinations: []string{"someone@example.com"}}
	if _, err := c.CreateAlias(context.Background(), "example.com", alias); err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(bodies) != 2 {
		t.Fatalf("requests = %d, want 2", len(bodies))
	}
	if bodies[0] == "" || bodies[0] != bodies[1] {
		t.Errorf("bodies = %q, want two equal non-empty bodies", bodies)
	}
}

func TestRetry_CallerDeadlineNotRetried(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		stall(r, 2*time.Second)
	}))
	defer server.Close()

	c := newRetryClient(t, server.URL, 10*time.Second, client.WithRetry(3, 10*time.Millisecond))
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_, err := c.GetMailboxes(ctx, "example.com")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
	if got := requests.Load(); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}
}

func TestRetry_CallerCancelNotRetried(t *testing.T) {
	var requests atomic.Int32
	arrived := make(chan struct{}, 4)
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		arrived <- struct{}{}
		stall(r, 2*time.Second)
	}))
	defer server.Close()

	c := newRetryClient(t, server.URL, 10*time.Second, client.WithRetry(3, 10*time.Millisecond))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		<-arrived
		cancel()
	}()
	_, err := c.GetMailboxes(ctx, "example.com")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if got := requests.Load(); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}
}

func TestRetry_DeadlineDuringBackoffNotRetried(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	c := newRetryClient(t, server.URL, 10*time.Second, client.WithRetry(3, time.Second))
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err := c.GetMailboxes(ctx, "example.com")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
	if got := requests.Load(); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}
}

func TestRetry_MaxIntRetriesSendsRequest(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	c := newRetryClient(t, server.URL, 10*time.Second, client.WithRetry(math.MaxInt, 10*time.Millisecond))
	if _, err := c.GetMailboxes(context.Background(), "example.com"); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
	if got := requests.Load(); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}
}

func TestRetry_ZeroRetriesSendsOnce(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	c := newRetryClient(t, server.URL, 10*time.Second, client.WithRetry(0, 0))
	_, err := c.GetMailboxes(context.Background(), "example.com")
	var requestErr *client.RequestError
	if !errors.As(err, &requestErr) || requestErr.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("err = %v, want a RequestError with status 503", err)
	}
	if got := requests.Load(); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}
}
