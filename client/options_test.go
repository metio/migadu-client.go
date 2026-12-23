/*
 * SPDX-FileCopyrightText: The migadu-client.go Authors
 * SPDX-License-Identifier: 0BSD
 */

package client_test

import (
	"errors"
	"testing"
	"time"

	"github.com/metio/migadu-client.go/client"
)

// newWithOptions calls New and reports a panic as a test failure, so that one
// panicking option fails its own subtest instead of the whole test binary.
func newWithOptions(t *testing.T, opts ...client.Option) (c *client.MigaduClient, err error) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("New panicked: %v", r)
			c, err = nil, errors.New("panic")
		}
	}()
	endpoint := "http://127.0.0.1:0/"
	username := "username"
	token := "token"
	return client.New(&endpoint, &username, &token, time.Second, opts...)
}

func assertRejected(t *testing.T, opts ...client.Option) {
	t.Helper()
	c, err := newWithOptions(t, opts...)
	if !errors.Is(err, client.ErrInvalidOption) {
		t.Errorf("err = %v, want client.ErrInvalidOption", err)
	}
	if c != nil {
		t.Errorf("client = %v, want nil", c)
	}
}

func TestNew_RejectsInvalidRetry(t *testing.T) {
	cases := map[string]struct {
		maxRetries int
		maxBackoff time.Duration
	}{
		"negative retries": {-1, time.Second},
		"zero backoff":     {2, 0},
		"negative backoff": {2, -time.Second},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assertRejected(t, client.WithRetry(tc.maxRetries, tc.maxBackoff))
		})
	}
}

func TestNew_RejectsInvalidRateLimit(t *testing.T) {
	cases := map[string]struct {
		rateLimit    int
		rateInterval time.Duration
	}{
		"zero limit":         {0, time.Minute},
		"negative limit":     {-5, time.Minute},
		"zero interval":      {5, 0},
		"negative interval":  {5, -time.Minute},
		"interval too short": {1000, 500 * time.Nanosecond},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assertRejected(t, client.WithRateLimit(tc.rateLimit, tc.rateInterval))
		})
	}
}

func TestNew_RejectsInvalidOptionOverriddenLater(t *testing.T) {
	assertRejected(t, client.WithRateLimit(0, time.Minute), client.WithDefaultRateLimit())
}

func TestNew_AcceptsValidOptions(t *testing.T) {
	cases := map[string]client.Option{
		"default retry":      client.WithDefaultRetry(),
		"default rate limit": client.WithDefaultRateLimit(),
		"zero retries":       client.WithRetry(0, 0),
		"one per nanosecond": client.WithRateLimit(1, time.Nanosecond),
		"shortest interval":  client.WithRateLimit(1000, 1000*time.Nanosecond),
	}
	for name, opt := range cases {
		t.Run(name, func(t *testing.T) {
			c, err := newWithOptions(t, opt)
			if err != nil || c == nil {
				t.Errorf("New = %v, %v, want a client and no error", c, err)
			}
		})
	}
}
