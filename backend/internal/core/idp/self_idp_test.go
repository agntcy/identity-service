// Copyright 2025 AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

package idp_test

import (
	"context"
	"testing"

	"github.com/agntcy/identity-service/internal/core/idp"
	identitycontext "github.com/agntcy/identity-service/internal/pkg/context"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestSelfIdp_CreateClientCredentialsPair(t *testing.T) {
	t.Parallel()

	userID := uuid.NewString()
	ctx := identitycontext.InsertUserID(context.Background(), userID)
	sut := idp.NewSelfIdp()

	clientCred, err := sut.CreateClientCredentialsPair(ctx)

	assert.NoError(t, err)
	assert.NotNil(t, clientCred)
	assert.Equal(t, userID, clientCred.Issuer)
	assert.NotEmpty(t, clientCred.ClientID)
}

func TestTenantScopedSelfIssuer(t *testing.T) {
	t.Parallel()

	tenantID := "3f2b6c1e-1111-4a2b-9c3d-123456789abc"

	testCases := map[string]*struct {
		userID   string
		expected string
	}{
		"should add the tenant ID to the local part of an email": {
			userID:   "owner@example.com",
			expected: "owner+" + tenantID + "@example.com",
		},
		"should keep an existing sub-address": {
			userID:   "owner+work@example.com",
			expected: "owner+work+" + tenantID + "@example.com",
		},
		"should append the tenant ID when the user ID is not an email": {
			userID:   "owner",
			expected: "owner+" + tenantID,
		},
	}

	for tn, tc := range testCases {
		t.Run(tn, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.expected, idp.TenantScopedSelfIssuer(tc.userID, tenantID))
		})
	}
}

func TestTenantScopedSelfIssuer_should_differ_per_tenant(t *testing.T) {
	t.Parallel()

	userID := "owner@example.com"

	assert.NotEqual(
		t,
		idp.TenantScopedSelfIssuer(userID, uuid.NewString()),
		idp.TenantScopedSelfIssuer(userID, uuid.NewString()),
	)
}
