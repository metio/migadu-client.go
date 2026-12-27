/*
 * SPDX-FileCopyrightText: The migadu-client.go Authors
 * SPDX-License-Identifier: 0BSD
 */

package idn

import (
	"fmt"
	"strings"

	"golang.org/x/net/idna"
)

// emailDomains maps the domain of an email address like idna.Lookup but
// validates nothing, so wildcards, underscores and A-labels a server already
// stores pass through unchanged.
var emailDomains = idna.New(idna.MapForLookup(), idna.StrictDomainName(false), idna.ValidateLabels(false))

// ConvertDomainToASCII converts a domain name with the UTS 46 lookup mapping
// and returns an error for a name that is not a valid host name.
func ConvertDomainToASCII(domain string) (string, error) {
	return idna.Lookup.ToASCII(domain)
}

// ConvertEmailToASCII converts the domain name of an email address to its punycode representation
func ConvertEmailToASCII(email string) (string, error) {
	return convertEmailWith(email, emailDomains.ToASCII)
}

// ConvertEmailsToASCII converts the domain name of email addresses to their punycode representation
// in a new slice. A nil slice yields nil and an empty slice an empty one.
func ConvertEmailsToASCII(emails []string) ([]string, error) {
	return convertEmailsWith(emails, emailDomains.ToASCII)
}

func convertEmailsWith(originals []string, converter func(string) (string, error)) ([]string, error) {
	if originals == nil {
		return nil, nil
	}
	modified := make([]string, 0, len(originals))
	for _, email := range originals {
		converted, err := convertEmailWith(email, converter)
		if err != nil {
			return nil, err
		}
		modified = append(modified, converted)
	}
	return modified, nil
}

func convertEmailWith(email string, converter func(string) (string, error)) (string, error) {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email, nil
	}
	converted, err := converter(parts[1])
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s@%s", parts[0], converted), nil
}
