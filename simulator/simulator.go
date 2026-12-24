/*
 * SPDX-FileCopyrightText: The migadu-client.go Authors
 * SPDX-License-Identifier: 0BSD
 */

package simulator

import (
	"net/http"
	"sync"
	"testing"

	"github.com/metio/migadu-client.go/model"
)

// State is the optional state of the Migadu API. Use this to populate the simulator before a test.
//
// The handler returned by MigaduAPI serves one request at a time per State, also across several
// handlers sharing the same State. Read or change the fields, StatusCode included, only while no
// request is in flight: before the server starts, or after httptest.Server.Close has returned.
// Pass State by pointer and do not copy it once a handler uses it.
type State struct {
	Mailboxes  []model.Mailbox
	Aliases    []model.Alias
	Identities []model.Identity
	Rewrites   []model.RewriteRule
	StatusCode int

	mu sync.Mutex
}

// MigaduAPI returns a handler function that simulates the Migadu API.
func MigaduAPI(t *testing.T, state *State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		state.mu.Lock()
		// Deferred so that a panicking handler, which net/http recovers, does not leave the lock held.
		defer state.mu.Unlock()

		if aliasesUrlPattern.MatchString(r.URL.Path) {
			handleAliases(t, &state.Aliases, state.StatusCode).ServeHTTP(w, r)
		} else if identitiesUrlPattern.MatchString(r.URL.Path) {
			handleIdentities(t, &state.Identities, state.StatusCode).ServeHTTP(w, r)
		} else if rewritesPattern.MatchString(r.URL.Path) {
			handleRewriteRules(t, &state.Rewrites, state.StatusCode).ServeHTTP(w, r)
		} else if mailboxesPattern.MatchString(r.URL.Path) {
			handleMailboxes(t, &state.Mailboxes, state.StatusCode).ServeHTTP(w, r)
		} else {
			t.Errorf("No Handler for URL: %s", r.URL.Path)
		}
	}
}
