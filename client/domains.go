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

	"github.com/metio/migadu-client.go/idn"
	"github.com/metio/migadu-client.go/model"
)

// GetDomains returns domains visible to the authenticated user.
func (c *MigaduClient) GetDomains(ctx context.Context) (*model.Domains, error) {
	return do[model.Domains](ctx, c, "GetDomains", http.MethodGet, nil, "domains")
}

// GetDomain returns a domain by name.
func (c *MigaduClient) GetDomain(ctx context.Context, domain string) (*model.Domain, error) {
	ascii, err := idn.ConvertDomainToASCII(domain)
	if err != nil {
		return nil, fmt.Errorf("GetDomain: %w", err)
	}
	return do[model.Domain](ctx, c, "GetDomain", http.MethodGet, nil, "domains", url.PathEscape(ascii))
}

// CreateDomain creates a domain.
func (c *MigaduClient) CreateDomain(ctx context.Context, domain *model.Domain) (*model.Domain, error) {
	if domain == nil {
		return nil, fmt.Errorf("CreateDomain: %w", ErrNilModel)
	}
	ascii, err := idn.ConvertDomainToASCII(domain.Name)
	if err != nil {
		return nil, fmt.Errorf("CreateDomain: %w", err)
	}
	if ascii == "" || ascii == "." || ascii == ".." {
		return nil, fmt.Errorf("CreateDomain: %w: %q", ErrInvalidPathSegment, ascii)
	}
	converted := *domain
	converted.Name = ascii
	return do[model.Domain](ctx, c, "CreateDomain", http.MethodPost, &converted, "domains")
}

// UpdateDomain updates the supplied fields of an existing domain.
func (c *MigaduClient) UpdateDomain(ctx context.Context, name string, domain *model.Domain) (*model.Domain, error) {
	if domain == nil {
		return nil, fmt.Errorf("UpdateDomain: %w", ErrNilModel)
	}
	ascii, err := idn.ConvertDomainToASCII(name)
	if err != nil {
		return nil, fmt.Errorf("UpdateDomain: %w", err)
	}
	return do[model.Domain](ctx, c, "UpdateDomain", http.MethodPatch, domain, "domains", url.PathEscape(ascii))
}
