/*
 * SPDX-FileCopyrightText: The migadu-client.go Authors
 * SPDX-License-Identifier: 0BSD
 */

package model

// Domain represents the fields returned by the domain API.
// Pointers distinguish omitted update fields from explicit zero values.
type Domain struct {
	Name                             string    `json:"name,omitempty"`
	ActivatedAt                      *string   `json:"activated_at,omitempty"`
	DeactivatedAt                    *string   `json:"deactivated_at,omitempty"`
	State                            *string   `json:"state,omitempty"`
	Tags                             *[]string `json:"tags,omitempty"`
	Description                      *string   `json:"description,omitempty"`
	CanSend                          *bool     `json:"can_send,omitempty"`
	CanReceive                       *bool     `json:"can_receive,omitempty"`
	CanAccess                        *bool     `json:"can_access,omitempty"`
	MXProxyEnabled                   *bool     `json:"mx_proxy_enabled,omitempty"`
	SpamAggressiveness               *string   `json:"spam_aggressiveness,omitempty"`
	GreylistingEnabled               *bool     `json:"greylisting_enabled,omitempty"`
	SubjectRewritingEnabled          *bool     `json:"subject_rewriting_enabled,omitempty"`
	JunkSubjectKeywordSpam           *bool     `json:"junk_subject_keyword_spam,omitempty"`
	SenderDenylist                   *[]string `json:"sender_denylist,omitempty"`
	SenderAllowlist                  *[]string `json:"sender_allowlist,omitempty"`
	RecipientDenylist                *[]string `json:"recipient_denylist,omitempty"`
	CatchallDestinations             *[]string `json:"catchall_destinations,omitempty"`
	HostedDNS                        *bool     `json:"hosted_dns,omitempty"`
	CreateDefaultAddresses           *bool     `json:"create_default_addresses,omitempty"`
	MailboxDefaultIncomingLimit      *int64    `json:"mailbox_default_incoming_limit,omitempty"`
	MailboxDefaultOutgoingLimit      *int64    `json:"mailbox_default_outgoing_limit,omitempty"`
	MailboxDefaultStorageLimit       *int64    `json:"mailbox_default_storage_limit,omitempty"`
	MailboxDefaultSendingEnabled     *bool     `json:"mailbox_default_sending_enabled,omitempty"`
	MailboxDefaultReceivingEnabled   *bool     `json:"mailbox_default_receiving_enabled,omitempty"`
	MailboxDefaultIMAPEnabled        *bool     `json:"mailbox_default_imap_enabled,omitempty"`
	MailboxDefaultPOP3Enabled        *bool     `json:"mailbox_default_pop3_enabled,omitempty"`
	MailboxDefaultManageSieveEnabled *bool     `json:"mailbox_default_managesieve_enabled,omitempty"`
}

// Domains wraps a list of domains returned by the API.
type Domains struct {
	Domains []Domain `json:"domains"`
}
