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

// GetAliases returns all aliases for a single domain
func (c *MigaduClient) GetAliases(ctx context.Context, domain string) (*model.Aliases, error) {
	ascii, err := idn.ConvertDomainToASCII(domain)
	if err != nil {
		return nil, fmt.Errorf("GetAliases: %w", err)
	}
	return do[model.Aliases](ctx, c, "GetAliases", http.MethodGet, nil,
		"domains", ascii, "aliases")
}

// GetAlias returns specific alias
func (c *MigaduClient) GetAlias(ctx context.Context, domain string, localPart string) (*model.Alias, error) {
	ascii, err := idn.ConvertDomainToASCII(domain)
	if err != nil {
		return nil, fmt.Errorf("GetAlias: %w", err)
	}
	return do[model.Alias](ctx, c, "GetAlias", http.MethodGet, nil,
		"domains", ascii, "aliases", url.PathEscape(localPart))
}

// CreateAlias creates a new alias
func (c *MigaduClient) CreateAlias(ctx context.Context, domain string, alias *model.Alias) (*model.Alias, error) {
	if alias == nil {
		return nil, fmt.Errorf("CreateAlias: %w", ErrNilModel)
	}
	ascii, err := idn.ConvertDomainToASCII(domain)
	if err != nil {
		return nil, fmt.Errorf("CreateAlias: %w", err)
	}
	converted, err := aliasToASCII(alias)
	if err != nil {
		return nil, fmt.Errorf("CreateAlias: %w", err)
	}
	return do[model.Alias](ctx, c, "CreateAlias", http.MethodPost, converted,
		"domains", ascii, "aliases")
}

// UpdateAlias updates an existing alias
func (c *MigaduClient) UpdateAlias(ctx context.Context, domain string, localPart string, alias *model.Alias) (*model.Alias, error) {
	if alias == nil {
		return nil, fmt.Errorf("UpdateAlias: %w", ErrNilModel)
	}
	ascii, err := idn.ConvertDomainToASCII(domain)
	if err != nil {
		return nil, fmt.Errorf("UpdateAlias: %w", err)
	}
	converted, err := aliasToASCII(alias)
	if err != nil {
		return nil, fmt.Errorf("UpdateAlias: %w", err)
	}
	return do[model.Alias](ctx, c, "UpdateAlias", http.MethodPut, converted,
		"domains", ascii, "aliases", url.PathEscape(localPart))
}

// DeleteAlias deletes an existing alias
func (c *MigaduClient) DeleteAlias(ctx context.Context, domain string, localPart string) (*model.Alias, error) {
	ascii, err := idn.ConvertDomainToASCII(domain)
	if err != nil {
		return nil, fmt.Errorf("DeleteAlias: %w", err)
	}
	return do[model.Alias](ctx, c, "DeleteAlias", http.MethodDelete, nil,
		"domains", ascii, "aliases", url.PathEscape(localPart))
}

// aliasToASCII returns a copy of alias with converted destinations. It only
// reads alias, so callers can share one model between goroutines.
func aliasToASCII(alias *model.Alias) (*model.Alias, error) {
	destinations, err := idn.ConvertEmailsToASCII(alias.Destinations)
	if err != nil {
		return nil, err
	}
	converted := *alias
	converted.Destinations = destinations
	return &converted, nil
}
