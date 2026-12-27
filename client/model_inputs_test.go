/*
 * SPDX-FileCopyrightText: The migadu-client.go Authors
 * SPDX-License-Identifier: 0BSD
 */

package client_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/metio/migadu-client.go/client"
	"github.com/metio/migadu-client.go/model"
)

// bodyRecorder keeps the body of every request a test server receives.
type bodyRecorder struct {
	mu     sync.Mutex
	bodies []string
}

func (r *bodyRecorder) all() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.bodies...)
}

func newRecordingClient(t *testing.T) (*client.MigaduClient, *bodyRecorder) {
	t.Helper()
	recorder := &bodyRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("could not read body: %v", err)
		}
		recorder.mu.Lock()
		recorder.bodies = append(recorder.bodies, string(body))
		recorder.mu.Unlock()
		_, _ = w.Write([]byte("{}"))
	}))
	t.Cleanup(server.Close)
	return newTestClient(server.URL), recorder
}

func aliasWith(emails []string) *model.Alias {
	return &model.Alias{LocalPart: "test", Destinations: emails}
}

func mailboxWith(emails []string) *model.Mailbox {
	return &model.Mailbox{
		LocalPart:         "test",
		SenderDenyList:    emails,
		SenderAllowList:   emails,
		RecipientDenyList: emails,
	}
}

func rewriteRuleWith(emails []string) *model.RewriteRule {
	return &model.RewriteRule{Name: "test", LocalPartRule: "rule-*", Destinations: emails}
}

func TestMigaduClient_LeavesModelUntouched(t *testing.T) {
	ctx := context.Background()
	idnEmails := func() []string { return []string{"a@hoß.de"} }
	tests := map[string]struct {
		model any
		want  any
		lists int
		call  func(c *client.MigaduClient, m any) error
	}{
		"CreateAlias": {
			model: aliasWith(idnEmails()), want: aliasWith(idnEmails()), lists: 1,
			call: func(c *client.MigaduClient, m any) error {
				_, err := c.CreateAlias(ctx, "example.com", m.(*model.Alias))
				return err
			},
		},
		"UpdateAlias": {
			model: aliasWith(idnEmails()), want: aliasWith(idnEmails()), lists: 1,
			call: func(c *client.MigaduClient, m any) error {
				_, err := c.UpdateAlias(ctx, "example.com", "test", m.(*model.Alias))
				return err
			},
		},
		"CreateMailbox": {
			model: mailboxWith(idnEmails()), want: mailboxWith(idnEmails()), lists: 3,
			call: func(c *client.MigaduClient, m any) error {
				_, err := c.CreateMailbox(ctx, "example.com", m.(*model.Mailbox))
				return err
			},
		},
		"UpdateMailbox": {
			model: mailboxWith(idnEmails()), want: mailboxWith(idnEmails()), lists: 3,
			call: func(c *client.MigaduClient, m any) error {
				_, err := c.UpdateMailbox(ctx, "example.com", "test", m.(*model.Mailbox))
				return err
			},
		},
		"CreateRewriteRule": {
			model: rewriteRuleWith(idnEmails()), want: rewriteRuleWith(idnEmails()), lists: 1,
			call: func(c *client.MigaduClient, m any) error {
				_, err := c.CreateRewriteRule(ctx, "example.com", m.(*model.RewriteRule))
				return err
			},
		},
		"UpdateRewriteRule": {
			model: rewriteRuleWith(idnEmails()), want: rewriteRuleWith(idnEmails()), lists: 1,
			call: func(c *client.MigaduClient, m any) error {
				_, err := c.UpdateRewriteRule(ctx, "example.com", "test", m.(*model.RewriteRule))
				return err
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			c, recorder := newRecordingClient(t)
			if err := tt.call(c, tt.model); err != nil {
				t.Fatalf("%s() error = %v", name, err)
			}
			if !reflect.DeepEqual(tt.model, tt.want) {
				t.Errorf("%s() changed the caller's model to %+v, want %+v", name, tt.model, tt.want)
			}
			bodies := recorder.all()
			if len(bodies) != 1 {
				t.Fatalf("%s() sent %d requests, want 1", name, len(bodies))
			}
			if got := strings.Count(bodies[0], "a@xn--ho-hia.de"); got != tt.lists {
				t.Errorf("%s() sent %d converted lists, want %d: %s", name, got, tt.lists, bodies[0])
			}
		})
	}
}

// Under the race detector this fails when a method writes to its argument.
func TestMigaduClient_SharedModelConcurrently(t *testing.T) {
	ctx := context.Background()
	c, _ := newRecordingClient(t)
	alias := aliasWith([]string{"a@hoß.de"})
	mailbox := mailboxWith([]string{"a@hoß.de"})
	rewrite := rewriteRuleWith([]string{"a@hoß.de"})

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if _, err := c.CreateAlias(ctx, "example.com", alias); err != nil {
				t.Errorf("CreateAlias() error = %v", err)
			}
		})
		wg.Go(func() {
			if _, err := c.CreateMailbox(ctx, "example.com", mailbox); err != nil {
				t.Errorf("CreateMailbox() error = %v", err)
			}
		})
		wg.Go(func() {
			if _, err := c.CreateRewriteRule(ctx, "example.com", rewrite); err != nil {
				t.Errorf("CreateRewriteRule() error = %v", err)
			}
		})
	}
	wg.Wait()
}

func TestMigaduClient_SendsEmptyListAsArray(t *testing.T) {
	ctx := context.Background()
	aliasFields := []string{"destinations"}
	mailboxFields := []string{"sender_denylist", "sender_allowlist", "recipient_denylist"}
	calls := map[string]struct {
		fields []string
		call   func(c *client.MigaduClient, emails []string) error
	}{
		"CreateAlias": {aliasFields, func(c *client.MigaduClient, emails []string) error {
			_, err := c.CreateAlias(ctx, "example.com", aliasWith(emails))
			return err
		}},
		"UpdateAlias": {aliasFields, func(c *client.MigaduClient, emails []string) error {
			_, err := c.UpdateAlias(ctx, "example.com", "test", aliasWith(emails))
			return err
		}},
		"CreateMailbox": {mailboxFields, func(c *client.MigaduClient, emails []string) error {
			_, err := c.CreateMailbox(ctx, "example.com", mailboxWith(emails))
			return err
		}},
		"UpdateMailbox": {mailboxFields, func(c *client.MigaduClient, emails []string) error {
			_, err := c.UpdateMailbox(ctx, "example.com", "test", mailboxWith(emails))
			return err
		}},
	}
	lists := map[string]struct {
		emails []string
		want   string
	}{
		"empty": {emails: []string{}, want: "[]"},
		"nil":   {emails: nil, want: "null"},
	}
	for name, tt := range calls {
		for kind, list := range lists {
			t.Run(name+"/"+kind, func(t *testing.T) {
				c, recorder := newRecordingClient(t)
				if err := tt.call(c, list.emails); err != nil {
					t.Fatalf("%s() error = %v", name, err)
				}
				bodies := recorder.all()
				if len(bodies) != 1 {
					t.Fatalf("%s() sent %d requests, want 1", name, len(bodies))
				}
				var sent map[string]json.RawMessage
				if err := json.Unmarshal([]byte(bodies[0]), &sent); err != nil {
					t.Fatalf("could not decode body %q: %v", bodies[0], err)
				}
				for _, field := range tt.fields {
					if got := string(sent[field]); got != list.want {
						t.Errorf("%s() sent %s = %s, want %s", name, field, got, list.want)
					}
				}
			})
		}
	}
}

func TestMigaduClient_RejectsNilModel(t *testing.T) {
	ctx := context.Background()
	calls := map[string]func(c *client.MigaduClient) error{
		"CreateAlias": func(c *client.MigaduClient) error {
			_, err := c.CreateAlias(ctx, "example.com", nil)
			return err
		},
		"UpdateAlias": func(c *client.MigaduClient) error {
			_, err := c.UpdateAlias(ctx, "example.com", "test", nil)
			return err
		},
		"CreateMailbox": func(c *client.MigaduClient) error {
			_, err := c.CreateMailbox(ctx, "example.com", nil)
			return err
		},
		"UpdateMailbox": func(c *client.MigaduClient) error {
			_, err := c.UpdateMailbox(ctx, "example.com", "test", nil)
			return err
		},
		"CreateRewriteRule": func(c *client.MigaduClient) error {
			_, err := c.CreateRewriteRule(ctx, "example.com", nil)
			return err
		},
		"UpdateRewriteRule": func(c *client.MigaduClient) error {
			_, err := c.UpdateRewriteRule(ctx, "example.com", "test", nil)
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s(nil) panicked: %v", name, r)
				}
			}()
			c, recorder := newRecordingClient(t)
			if err := call(c); !errors.Is(err, client.ErrNilModel) {
				t.Errorf("%s(nil) error = %v, want ErrNilModel", name, err)
			}
			if bodies := recorder.all(); len(bodies) != 0 {
				t.Errorf("%s(nil) sent a request with body %q", name, bodies[0])
			}
		})
	}
}
