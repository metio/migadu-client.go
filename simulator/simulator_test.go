/*
 * SPDX-FileCopyrightText: The migadu-client.go Authors
 * SPDX-License-Identifier: 0BSD
 */

package simulator_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/metio/migadu-client.go/client"
	"github.com/metio/migadu-client.go/model"
	"github.com/metio/migadu-client.go/simulator"
)

const parallelRequests = 16

func newClient(t *testing.T, url string) *client.MigaduClient {
	t.Helper()
	username := "username"
	token := "token"
	c, err := client.New(&url, &username, &token, 5*time.Second)
	if err != nil {
		t.Fatalf("client.New() error = %v", err)
	}
	return c
}

func inParallel(t *testing.T, n int, call func(i int) error) {
	t.Helper()
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			errs[i] = call(i)
		})
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("request %d: %v", i, err)
		}
	}
}

func TestMigaduAPI_ParallelCreates(t *testing.T) {
	const domain = "example.com"
	tests := []struct {
		name   string
		create func(c *client.MigaduClient, i int) error
		count  func(state *simulator.State) int
	}{
		{
			name: "aliases",
			create: func(c *client.MigaduClient, i int) error {
				_, err := c.CreateAlias(context.Background(), domain, &model.Alias{
					LocalPart:    fmt.Sprintf("alias-%d", i),
					Destinations: []string{"other@example.com"},
				})
				return err
			},
			count: func(state *simulator.State) int { return len(state.Aliases) },
		},
		{
			name: "mailboxes",
			create: func(c *client.MigaduClient, i int) error {
				_, err := c.CreateMailbox(context.Background(), domain, &model.Mailbox{
					LocalPart: fmt.Sprintf("mailbox-%d", i),
					Name:      fmt.Sprintf("Mailbox %d", i),
				})
				return err
			},
			count: func(state *simulator.State) int { return len(state.Mailboxes) },
		},
		{
			name: "identities",
			create: func(c *client.MigaduClient, i int) error {
				_, err := c.CreateIdentity(context.Background(), domain, "m", &model.Identity{
					LocalPart: fmt.Sprintf("identity-%d", i),
					Name:      fmt.Sprintf("Identity %d", i),
				})
				return err
			},
			count: func(state *simulator.State) int { return len(state.Identities) },
		},
		{
			name: "rewrites",
			create: func(c *client.MigaduClient, i int) error {
				_, err := c.CreateRewriteRule(context.Background(), domain, &model.RewriteRule{
					Name:          fmt.Sprintf("rewrite-%d", i),
					LocalPartRule: fmt.Sprintf("prefix-%d-*", i),
					Destinations:  []string{"other@example.com"},
				})
				return err
			},
			count: func(state *simulator.State) int { return len(state.Rewrites) },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := &simulator.State{}
			server := httptest.NewServer(simulator.MigaduAPI(t, state))
			t.Cleanup(server.Close)
			c := newClient(t, server.URL)

			inParallel(t, parallelRequests, func(i int) error { return tt.create(c, i) })
			server.Close()

			if got := tt.count(state); got != parallelRequests {
				t.Errorf("state holds %d %s after %d acknowledged creates", got, tt.name, parallelRequests)
			}
		})
	}
}

func TestMigaduAPI_ParallelDeletes(t *testing.T) {
	const domain = "example.com"
	state := &simulator.State{}
	for i := range parallelRequests {
		localPart := fmt.Sprintf("alias-%d", i)
		state.Aliases = append(state.Aliases, model.Alias{
			LocalPart:    localPart,
			DomainName:   domain,
			Address:      fmt.Sprintf("%s@%s", localPart, domain),
			Destinations: []string{"other@example.com"},
		})
	}
	server := httptest.NewServer(simulator.MigaduAPI(t, state))
	t.Cleanup(server.Close)
	c := newClient(t, server.URL)

	inParallel(t, parallelRequests, func(i int) error {
		_, err := c.DeleteAlias(context.Background(), domain, fmt.Sprintf("alias-%d", i))
		return err
	})
	server.Close()

	if got := len(state.Aliases); got != 0 {
		t.Errorf("state holds %d aliases after deleting all of them", got)
	}
}

func TestMigaduAPI_SharedState(t *testing.T) {
	const domain = "example.com"
	state := &simulator.State{}
	first := httptest.NewServer(simulator.MigaduAPI(t, state))
	t.Cleanup(first.Close)
	second := httptest.NewServer(simulator.MigaduAPI(t, state))
	t.Cleanup(second.Close)
	clients := []*client.MigaduClient{newClient(t, first.URL), newClient(t, second.URL)}

	inParallel(t, parallelRequests, func(i int) error {
		_, err := clients[i%len(clients)].CreateAlias(context.Background(), domain, &model.Alias{
			LocalPart:    fmt.Sprintf("alias-%d", i),
			Destinations: []string{"other@example.com"},
		})
		return err
	})
	first.Close()
	second.Close()

	if got := len(state.Aliases); got != parallelRequests {
		t.Errorf("state holds %d aliases after %d acknowledged creates through two handlers", got, parallelRequests)
	}
}
