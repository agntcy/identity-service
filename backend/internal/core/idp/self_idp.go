// Copyright 2025 AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

package idp

import (
	"context"
	"strings"

	identitycontext "github.com/agntcy/identity-service/internal/pkg/context"
	"github.com/google/uuid"
)

// selfIssuerTenantSeparator separates the user from the tenant ID in a self
// issuer. Plus addressing (RFC 5233) keeps the issuer a valid email address,
// which the identity node requires for the issuer common name.
const selfIssuerTenantSeparator = "+"

// TenantScopedSelfIssuer returns the self issuer of a user within a tenant by
// adding the tenant ID to the local part of the user's email
// (user@example.com -> user+<tenantID>@example.com), so that a user who owns
// several tenants gets a distinct issuer for each of them. A user ID that is
// not an email gets the tenant ID appended (user -> user+<tenantID>).
func TenantScopedSelfIssuer(userID, tenantID string) string {
	at := strings.LastIndex(userID, "@")
	if at < 0 {
		return userID + selfIssuerTenantSeparator + tenantID
	}

	return userID[:at] + selfIssuerTenantSeparator + tenantID + userID[at:]
}

type SelfIdp struct{}

func NewSelfIdp() Idp {
	return &SelfIdp{}
}

// CreateClientCredentialsPair implements Idp.
func (s *SelfIdp) CreateClientCredentialsPair(ctx context.Context) (*ClientCredentials, error) {
	userID, ok := identitycontext.GetUserID(ctx)
	if !ok {
		return nil, identitycontext.ErrUserNotFound
	}

	return &ClientCredentials{
		ClientID: uuid.NewString(),
		Issuer:   userID,
	}, nil
}

// DeleteClientCredentialsPair implements Idp.
func (s *SelfIdp) DeleteClientCredentialsPair(ctx context.Context, clientCredentials *ClientCredentials) error {
	return nil
}

// TestSettings implements Idp.
func (s *SelfIdp) TestSettings(ctx context.Context) error {
	return nil
}
