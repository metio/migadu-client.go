/*
 * SPDX-FileCopyrightText: The migadu-client.go Authors
 * SPDX-License-Identifier: 0BSD
 */

package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/metio/migadu-client.go/idn"
	"github.com/metio/migadu-client.go/model"
)

type rewriteRuleJson struct {
	*model.RewriteRule
	Destinations string `json:"destinations"`
}

// GetRewriteRules returns rewrite rules for a single domain
func (c *MigaduClient) GetRewriteRules(ctx context.Context, domain string) (*model.RewriteRules, error) {
	ascii, err := idn.ConvertDomainToASCII(domain)
	if err != nil {
		return nil, fmt.Errorf("GetRewriteRules: %w", err)
	}
	return do[model.RewriteRules](ctx, c, "GetRewriteRules", http.MethodGet, nil,
		"domains", ascii, "rewrites")
}

// GetRewriteRule returns a specific rewrite rule
func (c *MigaduClient) GetRewriteRule(ctx context.Context, domain string, slug string) (*model.RewriteRule, error) {
	ascii, err := idn.ConvertDomainToASCII(domain)
	if err != nil {
		return nil, fmt.Errorf("GetRewriteRule: %w", err)
	}
	return do[model.RewriteRule](ctx, c, "GetRewriteRule", http.MethodGet, nil,
		"domains", ascii, "rewrites", url.PathEscape(slug))
}

// CreateRewriteRule creates a new rewrite rule
func (c *MigaduClient) CreateRewriteRule(ctx context.Context, domain string, rewrite *model.RewriteRule) (*model.RewriteRule, error) {
	if rewrite == nil {
		return nil, fmt.Errorf("CreateRewriteRule: %w", ErrNilModel)
	}
	ascii, err := idn.ConvertDomainToASCII(domain)
	if err != nil {
		return nil, fmt.Errorf("CreateRewriteRule: %w", err)
	}
	body, err := encodeRewriteRule(rewrite)
	if err != nil {
		return nil, fmt.Errorf("CreateRewriteRule: %w", err)
	}
	return do[model.RewriteRule](ctx, c, "CreateRewriteRule", http.MethodPost, body,
		"domains", ascii, "rewrites")
}

// UpdateRewriteRule updates an existing rewrite rule
func (c *MigaduClient) UpdateRewriteRule(ctx context.Context, domain string, slug string, rewrite *model.RewriteRule) (*model.RewriteRule, error) {
	if rewrite == nil {
		return nil, fmt.Errorf("UpdateRewriteRule: %w", ErrNilModel)
	}
	ascii, err := idn.ConvertDomainToASCII(domain)
	if err != nil {
		return nil, fmt.Errorf("UpdateRewriteRule: %w", err)
	}
	body, err := encodeRewriteRule(rewrite)
	if err != nil {
		return nil, fmt.Errorf("UpdateRewriteRule: %w", err)
	}
	return do[model.RewriteRule](ctx, c, "UpdateRewriteRule", http.MethodPut, body,
		"domains", ascii, "rewrites", url.PathEscape(slug))
}

// DeleteRewriteRule deletes an existing rewrite rule
func (c *MigaduClient) DeleteRewriteRule(ctx context.Context, domain string, slug string) (*model.RewriteRule, error) {
	ascii, err := idn.ConvertDomainToASCII(domain)
	if err != nil {
		return nil, fmt.Errorf("DeleteRewriteRule: %w", err)
	}
	return do[model.RewriteRule](ctx, c, "DeleteRewriteRule", http.MethodDelete, nil,
		"domains", ascii, "rewrites", url.PathEscape(slug))
}

// encodeRewriteRule returns the request body for a copy of rewrite with
// converted destinations. It only reads rewrite, so callers can share one
// model between goroutines.
func encodeRewriteRule(rewrite *model.RewriteRule) (rewriteRuleJson, error) {
	destinations, err := idn.ConvertEmailsToASCII(rewrite.Destinations)
	if err != nil {
		return rewriteRuleJson{}, err
	}
	converted := *rewrite
	converted.Destinations = destinations
	return rewriteRuleJson{RewriteRule: &converted, Destinations: strings.Join(converted.Destinations, ",")}, nil
}
