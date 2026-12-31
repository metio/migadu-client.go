/*
 * SPDX-FileCopyrightText: The migadu-client.go Authors
 * SPDX-License-Identifier: 0BSD
 */

package client_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/metio/migadu-client.go/client"
	"github.com/metio/migadu-client.go/model"
)

func TestDomainRequests(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		user, password, ok := r.BasicAuth()
		if !ok || user != "user" || password != "token" {
			t.Error("missing client authentication")
		}

		if r.Method == http.MethodPost || r.Method == http.MethodPatch {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if body["greylisting_enabled"] != false {
				t.Errorf("explicit false omitted from request: %v", body)
			}
			if r.Method == http.MethodPost && body["name"] != "xn--ho-hia.de" {
				t.Errorf("create name not converted: %v", body)
			}
			if r.Method == http.MethodPatch && len(body["tags"].([]any)) != 0 {
				t.Errorf("empty list not preserved: %v", body)
			}
		}
		if r.URL.Path == "/domains" && r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"domains":[{"name":"xn--ho-hia.de"}]}`))
		} else {
			_, _ = w.Write([]byte(`{"name":"xn--ho-hia.de","greylisting_enabled":false}`))
		}
	}))
	defer server.Close()
	user, token := "user", "token"
	c, err := client.New(&server.URL, &user, &token, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	disabled := false
	empty := []string{}
	domain := &model.Domain{Name: "hoß.de", GreylistingEnabled: &disabled, Tags: &empty}
	ctx := context.Background()
	if _, err := c.CreateDomain(ctx, domain); err != nil {
		t.Fatal(err)
	}
	if domain.Name != "hoß.de" {
		t.Fatal("CreateDomain mutated its input")
	}
	if _, err := c.GetDomain(ctx, "hoß.de"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetDomains(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := c.UpdateDomain(ctx, "hoß.de", &model.Domain{GreylistingEnabled: &disabled, Tags: &empty}); err != nil {
		t.Fatal(err)
	}
	want := []string{"POST /domains", "GET /domains/xn--ho-hia.de", "GET /domains", "PATCH /domains/xn--ho-hia.de"}
	if !reflect.DeepEqual(requests, want) {
		t.Fatalf("requests = %v, want %v", requests, want)
	}
	if _, err := c.CreateDomain(ctx, nil); !errors.Is(err, client.ErrNilModel) {
		t.Fatalf("nil create: %v", err)
	}
	if _, err := c.UpdateDomain(ctx, "example.com", nil); !errors.Is(err, client.ErrNilModel) {
		t.Fatalf("nil update: %v", err)
	}
	if _, err := c.GetDomain(ctx, ".."); err == nil {
		t.Fatal("expected invalid path error")
	}
	if _, err := c.CreateDomain(ctx, &model.Domain{}); err == nil {
		t.Fatal("expected invalid name error")
	}
}

func TestGetDomainReportsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()
	user, token := "user", "token"
	c, err := client.New(&server.URL, &user, &token, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.GetDomain(context.Background(), "example.com")
	var requestError *client.RequestError
	if !errors.As(err, &requestError) || requestError.StatusCode != http.StatusNotFound {
		t.Fatalf("expected a 404 request error, got %v", err)
	}
}
