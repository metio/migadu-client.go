/*
 * SPDX-FileCopyrightText: The migadu-client.go Authors
 * SPDX-License-Identifier: 0BSD
 */

package idn

import (
	"reflect"
	"testing"
)

func TestConvertEmailsToASCII(t *testing.T) {
	testCases := map[string]struct {
		emails []string
		want   []string
	}{
		"single": {
			emails: []string{
				"test@example.com",
			},
			want: []string{
				"test@example.com",
			},
		},
		"multiple": {
			emails: []string{
				"test@example.com",
				"test@another.com",
			},
			want: []string{
				"test@example.com",
				"test@another.com",
			},
		},
		"idna": {
			emails: []string{
				"test@hoß.de",
			},
			want: []string{
				"test@xn--ho-hia.de",
			},
		},
		"mixed": {
			emails: []string{
				"test@hoß.de",
				"test@example.com",
			},
			want: []string{
				"test@xn--ho-hia.de",
				"test@example.com",
			},
		},
		"punycode": {
			emails: []string{
				"test@xn--ho-hia.de",
			},
			want: []string{
				"test@xn--ho-hia.de",
			},
		},
		"upper case umlaut": {
			emails: []string{"x@Über.de"},
			want:   []string{"x@xn--ber-goa.de"},
		},
		"all caps": {
			emails: []string{"x@ÜBER.DE"},
			want:   []string{"x@xn--ber-goa.de"},
		},
		"ideographic full stop": {
			emails: []string{"x@hoß。de"},
			want:   []string{"x@xn--ho-hia.de"},
		},
		"wildcard": {
			emails: []string{"*@*.de"},
			want:   []string{"*@*.de"},
		},
		"underscore": {
			emails: []string{"x@_dmarc.example.com"},
			want:   []string{"x@_dmarc.example.com"},
		},
		"stored invalid A-label": {
			emails: []string{"x@xn--ber-ska.de"},
			want:   []string{"x@xn--ber-ska.de"},
		},
		"empty": {
			emails: []string{},
			want:   []string{},
		},
		"nil": {
			emails: nil,
			want:   nil,
		},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			got, err := ConvertEmailsToASCII(testCase.emails)
			if err != nil {
				t.Errorf("ConvertEmailsToASCII() error = %v", err)
			}
			if !reflect.DeepEqual(got, testCase.want) {
				t.Errorf("ConvertEmailsToASCII() got = %#v, want %#v", got, testCase.want)
			}
		})
	}
}

func TestConvertDomainToASCII(t *testing.T) {
	testCases := map[string]struct {
		domain  string
		want    string
		wantErr bool
	}{
		"upper case umlaut":     {domain: "Über.de", want: "xn--ber-goa.de"},
		"all caps":              {domain: "ÜBER.DE", want: "xn--ber-goa.de"},
		"ideographic full stop": {domain: "hoß。de", want: "xn--ho-hia.de"},
		"ascii upper case":      {domain: "EXAMPLE.COM", want: "example.com"},
		"punycode":              {domain: "xn--ho-hia.de", want: "xn--ho-hia.de"},
		"wildcard":              {domain: "*.de", wantErr: true},
		"underscore":            {domain: "_dmarc.example.com", wantErr: true},
		"double hyphen":         {domain: "ab--cd.de", wantErr: true},
		"invalid A-label":       {domain: "xn--ber-ska.de", wantErr: true},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			got, err := ConvertDomainToASCII(testCase.domain)
			if testCase.wantErr {
				if err == nil {
					t.Errorf("ConvertDomainToASCII(%q) = %q, want error", testCase.domain, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ConvertDomainToASCII(%q) error = %v", testCase.domain, err)
			}
			if got != testCase.want {
				t.Errorf("ConvertDomainToASCII(%q) = %q, want %q", testCase.domain, got, testCase.want)
			}
		})
	}
}
