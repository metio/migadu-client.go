/*
 * SPDX-FileCopyrightText: The migadu-client.go Authors
 * SPDX-License-Identifier: 0BSD
 */

package client_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/metio/migadu-client.go/model"
)

// Dot segments must never reach the server: url.JoinPath would collapse them
// onto the parent resource, so ".." as an identity id would address the mailbox.
func TestMigaduClient_RejectsDotSegments(t *testing.T) {
	ctx := context.Background()
	for _, seg := range []string{".", ".."} {
		calls := map[string]func(*testing.T) error{
			"GetMailboxes": func(*testing.T) error { _, err := clientFor(t).GetMailboxes(ctx, seg); return err },
			"GetMailbox":   func(*testing.T) error { _, err := clientFor(t).GetMailbox(ctx, "example.com", seg); return err },
			"UpdateMailbox": func(*testing.T) error {
				_, err := clientFor(t).UpdateMailbox(ctx, "example.com", seg, &model.Mailbox{})
				return err
			},
			"DeleteMailbox": func(*testing.T) error { _, err := clientFor(t).DeleteMailbox(ctx, "example.com", seg); return err },
			"GetAliases":    func(*testing.T) error { _, err := clientFor(t).GetAliases(ctx, seg); return err },
			"GetAlias":      func(*testing.T) error { _, err := clientFor(t).GetAlias(ctx, "example.com", seg); return err },
			"UpdateAlias": func(*testing.T) error {
				_, err := clientFor(t).UpdateAlias(ctx, "example.com", seg, &model.Alias{})
				return err
			},
			"DeleteAlias":   func(*testing.T) error { _, err := clientFor(t).DeleteAlias(ctx, "example.com", seg); return err },
			"GetIdentities": func(*testing.T) error { _, err := clientFor(t).GetIdentities(ctx, "example.com", seg); return err },
			"GetIdentity": func(*testing.T) error {
				_, err := clientFor(t).GetIdentity(ctx, "example.com", "alice", seg)
				return err
			},
			"UpdateIdentity": func(*testing.T) error {
				_, err := clientFor(t).UpdateIdentity(ctx, "example.com", "alice", seg, &model.Identity{})
				return err
			},
			"DeleteIdentity": func(*testing.T) error {
				_, err := clientFor(t).DeleteIdentity(ctx, "example.com", "alice", seg)
				return err
			},
			"DeleteIdentityLP": func(*testing.T) error {
				_, err := clientFor(t).DeleteIdentity(ctx, "example.com", seg, "id")
				return err
			},
			"GetRewriteRules": func(*testing.T) error { _, err := clientFor(t).GetRewriteRules(ctx, seg); return err },
			"GetRewriteRule":  func(*testing.T) error { _, err := clientFor(t).GetRewriteRule(ctx, "example.com", seg); return err },
			"UpdateRewriteRule": func(*testing.T) error {
				_, err := clientFor(t).UpdateRewriteRule(ctx, "example.com", seg, &model.RewriteRule{})
				return err
			},
			"DeleteRewriteRule": func(*testing.T) error { _, err := clientFor(t).DeleteRewriteRule(ctx, "example.com", seg); return err },
		}
		for name, call := range calls {
			t.Run(name+"/"+seg, func(t *testing.T) {
				if err := call(t); err == nil {
					t.Errorf("%s(%q) returned no error", name, seg)
				}
			})
		}
	}
}

// A domain that is not a valid host name is refused before any request.
func TestMigaduClient_RejectsInvalidDomains(t *testing.T) {
	ctx := context.Background()
	for _, domain := range []string{"*.de", "_x.de", "ab--cd.de"} {
		calls := map[string]func(*testing.T) error{
			"GetMailboxes": func(*testing.T) error { _, err := clientFor(t).GetMailboxes(ctx, domain); return err },
			"GetMailbox":   func(*testing.T) error { _, err := clientFor(t).GetMailbox(ctx, domain, "alice"); return err },
			"UpdateMailbox": func(*testing.T) error {
				_, err := clientFor(t).UpdateMailbox(ctx, domain, "alice", &model.Mailbox{})
				return err
			},
			"DeleteMailbox": func(*testing.T) error { _, err := clientFor(t).DeleteMailbox(ctx, domain, "alice"); return err },
			"GetAliases":    func(*testing.T) error { _, err := clientFor(t).GetAliases(ctx, domain); return err },
			"GetAlias":      func(*testing.T) error { _, err := clientFor(t).GetAlias(ctx, domain, "alice"); return err },
			"UpdateAlias": func(*testing.T) error {
				_, err := clientFor(t).UpdateAlias(ctx, domain, "alice", &model.Alias{})
				return err
			},
			"DeleteAlias":   func(*testing.T) error { _, err := clientFor(t).DeleteAlias(ctx, domain, "alice"); return err },
			"GetIdentities": func(*testing.T) error { _, err := clientFor(t).GetIdentities(ctx, domain, "alice"); return err },
			"GetIdentity":   func(*testing.T) error { _, err := clientFor(t).GetIdentity(ctx, domain, "alice", "id"); return err },
			"UpdateIdentity": func(*testing.T) error {
				_, err := clientFor(t).UpdateIdentity(ctx, domain, "alice", "id", &model.Identity{})
				return err
			},
			"DeleteIdentity":  func(*testing.T) error { _, err := clientFor(t).DeleteIdentity(ctx, domain, "alice", "id"); return err },
			"GetRewriteRules": func(*testing.T) error { _, err := clientFor(t).GetRewriteRules(ctx, domain); return err },
			"GetRewriteRule":  func(*testing.T) error { _, err := clientFor(t).GetRewriteRule(ctx, domain, "rule"); return err },
			"UpdateRewriteRule": func(*testing.T) error {
				_, err := clientFor(t).UpdateRewriteRule(ctx, domain, "rule", &model.RewriteRule{})
				return err
			},
			"DeleteRewriteRule": func(*testing.T) error { _, err := clientFor(t).DeleteRewriteRule(ctx, domain, "rule"); return err },
		}
		for name, call := range calls {
			t.Run(name+"/"+domain, func(t *testing.T) {
				if err := call(t); err == nil {
					t.Errorf("%s(%q) returned no error", name, domain)
				}
			})
		}
	}
}

func clientFor(t *testing.T) interface {
	GetMailboxes(context.Context, string) (*model.Mailboxes, error)
	GetMailbox(context.Context, string, string) (*model.Mailbox, error)
	UpdateMailbox(context.Context, string, string, *model.Mailbox) (*model.Mailbox, error)
	DeleteMailbox(context.Context, string, string) (*model.Mailbox, error)
	GetAliases(context.Context, string) (*model.Aliases, error)
	GetAlias(context.Context, string, string) (*model.Alias, error)
	UpdateAlias(context.Context, string, string, *model.Alias) (*model.Alias, error)
	DeleteAlias(context.Context, string, string) (*model.Alias, error)
	GetIdentities(context.Context, string, string) (*model.Identities, error)
	GetIdentity(context.Context, string, string, string) (*model.Identity, error)
	UpdateIdentity(context.Context, string, string, string, *model.Identity) (*model.Identity, error)
	DeleteIdentity(context.Context, string, string, string) (*model.Identity, error)
	GetRewriteRules(context.Context, string) (*model.RewriteRules, error)
	GetRewriteRule(context.Context, string, string) (*model.RewriteRule, error)
	UpdateRewriteRule(context.Context, string, string, *model.RewriteRule) (*model.RewriteRule, error)
	DeleteRewriteRule(context.Context, string, string) (*model.RewriteRule, error)
} {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{}"))
	}))
	t.Cleanup(server.Close)
	return newTestClient(server.URL)
}
