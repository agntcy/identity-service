// Copyright 2025 AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Issuerentifier: Apache-2.0

package settings_test

import (
	"context"
	"errors"
	"testing"

	"github.com/agntcy/identity-service/internal/core/identity"
	identitymocks "github.com/agntcy/identity-service/internal/core/identity/mocks"
	"github.com/agntcy/identity-service/internal/core/idp"
	idpmocks "github.com/agntcy/identity-service/internal/core/idp/mocks"
	settingscore "github.com/agntcy/identity-service/internal/core/settings"
	settingstypes "github.com/agntcy/identity-service/internal/core/settings/types"
	identitycontext "github.com/agntcy/identity-service/internal/pkg/context"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestIssuerService_SetIssuer_should_succeed(t *testing.T) {
	t.Parallel()

	orgID := uuid.NewString()
	tenantID := uuid.NewString()
	ctx := identitycontext.InsertOrganizationID(context.Background(), orgID)
	ctx = identitycontext.InsertTenantID(ctx, tenantID)
	ctx = identitycontext.InsertUserID(ctx, "owner@example.com")
	issuerSettings := settingstypes.IssuerSettings{
		IdpType: settingstypes.IDP_TYPE_SELF,
	}
	issuer := identity.Issuer{
		CommonName: uuid.NewString(),
		KeyID:      uuid.NewString(),
	}

	idpFactory := idp.NewFactory()

	credStore := idpmocks.NewCredentialStore(t)
	credStore.EXPECT().Put(ctx, mock.Anything, mock.Anything).Return(nil)

	// The self issuer must be scoped to the tenant.
	expectedIssuer := "owner+" + tenantID + "@example.com"

	identityServ := identitymocks.NewService(t)
	identityServ.EXPECT().
		RegisterIssuer(ctx, mock.MatchedBy(func(creds *idp.ClientCredentials) bool {
			return creds.Issuer == expectedIssuer
		}), orgID).
		Return(&issuer, nil)

	sut := settingscore.NewIssuerService(identityServ, idpFactory, credStore)

	err := sut.SetIssuer(ctx, &issuerSettings)

	assert.NoError(t, err)
	assert.Equal(t, issuer.CommonName, issuerSettings.IssuerID)
	assert.Equal(t, issuer.KeyID, issuerSettings.KeyID)
}

func TestIssuerService_SetIssuer_should_return_err_when_ctx_does_not_contain_org(t *testing.T) {
	t.Parallel()

	invalidCtx := context.Background()
	sut := settingscore.NewIssuerService(nil, nil, nil)

	err := sut.SetIssuer(invalidCtx, &settingstypes.IssuerSettings{
		IdpType: settingstypes.IDP_TYPE_SELF,
	})

	assert.Error(t, err)
	assert.ErrorIs(t, err, identitycontext.ErrOrganizationNotFound)
}

func TestIssuerService_SetIssuer_should_return_err_when_ctx_does_not_contain_user_id(t *testing.T) {
	t.Parallel()

	invalidCtx := identitycontext.InsertOrganizationID(context.Background(), uuid.NewString())
	invalidCtx = identitycontext.InsertTenantID(invalidCtx, uuid.NewString())
	idpFactory := idp.NewFactory()
	sut := settingscore.NewIssuerService(nil, idpFactory, nil)

	err := sut.SetIssuer(invalidCtx, &settingstypes.IssuerSettings{
		IdpType: settingstypes.IDP_TYPE_SELF,
	})

	assert.Error(t, err)
	assert.ErrorIs(t, err, identitycontext.ErrUserNotFound)
}

func TestIssuerService_SetIssuer_should_return_err_when_ctx_does_not_contain_tenant_id(t *testing.T) {
	t.Parallel()

	invalidCtx := identitycontext.InsertOrganizationID(context.Background(), uuid.NewString())
	invalidCtx = identitycontext.InsertUserID(invalidCtx, "owner@example.com")
	idpFactory := idp.NewFactory()
	sut := settingscore.NewIssuerService(nil, idpFactory, nil)

	err := sut.SetIssuer(invalidCtx, &settingstypes.IssuerSettings{
		IdpType: settingstypes.IDP_TYPE_SELF,
	})

	assert.Error(t, err)
	assert.ErrorIs(t, err, identitycontext.ErrTenantNotFound)
}

func TestIssuerService_SetIssuer_should_not_require_tenant_id_for_non_self_idp(t *testing.T) {
	t.Parallel()

	ctx := identitycontext.InsertOrganizationID(context.Background(), uuid.NewString())
	issuerSettings := settingstypes.IssuerSettings{
		IdpType: settingstypes.IDP_TYPE_OKTA,
	}

	idpFactory := idpmocks.NewIdpFactory(t)
	idpFactory.EXPECT().Create(ctx, &issuerSettings).Return(nil, errors.New("failed"))

	sut := settingscore.NewIssuerService(nil, idpFactory, nil)

	err := sut.SetIssuer(ctx, &issuerSettings)

	assert.Error(t, err)
	assert.NotErrorIs(t, err, identitycontext.ErrTenantNotFound)
	assert.ErrorContains(t, err, "failed to create an IdP instance")
}

func TestIssuerService_SetIssuer_should_return_err_when_input_is_nil(t *testing.T) {
	t.Parallel()

	sut := settingscore.NewIssuerService(nil, nil, nil)

	err := sut.SetIssuer(context.Background(), nil)

	assert.Error(t, err)
	assert.ErrorContains(t, err, "issuer settings cannot be nil")
}

func TestIssuerService_SetIssuer_should_return_err_when_registration_fails(t *testing.T) {
	t.Parallel()

	orgID := uuid.NewString()
	ctx := identitycontext.InsertOrganizationID(context.Background(), orgID)
	ctx = identitycontext.InsertTenantID(ctx, uuid.NewString())
	ctx = identitycontext.InsertUserID(ctx, uuid.NewString())
	issuerSettings := settingstypes.IssuerSettings{
		IdpType: settingstypes.IDP_TYPE_SELF,
	}

	idpFactory := idp.NewFactory()

	credStore := idpmocks.NewCredentialStore(t)
	credStore.EXPECT().Put(ctx, mock.Anything, mock.Anything).Return(nil)

	identityServ := identitymocks.NewService(t)
	identityServ.EXPECT().
		RegisterIssuer(ctx, mock.Anything, orgID).
		Return(nil, errors.New("failed"))

	sut := settingscore.NewIssuerService(identityServ, idpFactory, credStore)

	err := sut.SetIssuer(ctx, &issuerSettings)

	assert.Error(t, err)
	assert.ErrorContains(t, err, "failed to register issuer")
}
