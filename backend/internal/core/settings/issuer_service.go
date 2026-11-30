// Copyright 2025 AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Issuerentifier: Apache-2.0

package settings

import (
	"context"
	"errors"
	"fmt"

	"github.com/agntcy/identity-service/internal/core/identity"
	idpcore "github.com/agntcy/identity-service/internal/core/idp"
	settingstypes "github.com/agntcy/identity-service/internal/core/settings/types"
	identitycontext "github.com/agntcy/identity-service/internal/pkg/context"
	"github.com/agntcy/identity-service/pkg/log"
)

type IssuerService interface {
	SetIssuer(ctx context.Context, issuerSettings *settingstypes.IssuerSettings) error
}

type issuerService struct {
	identityService identity.Service
	idpFactory      idpcore.IdpFactory
	credentialStore idpcore.CredentialStore
}

func NewIssuerService(
	identityService identity.Service,
	idpFactory idpcore.IdpFactory,
	credentialStore idpcore.CredentialStore,
) IssuerService {
	return &issuerService{
		identityService: identityService,
		idpFactory:      idpFactory,
		credentialStore: credentialStore,
	}
}

func (s *issuerService) SetIssuer(
	ctx context.Context,
	issuerSettings *settingstypes.IssuerSettings,
) error {
	// Validate the issuer settings.
	if issuerSettings == nil {
		return errors.New("issuer settings cannot be nil")
	}

	// Get organization details
	organizationID, ok := identitycontext.GetOrganizationID(ctx)
	if !ok {
		return identitycontext.ErrOrganizationNotFound
	}

	var (
		clientCredentials *idpcore.ClientCredentials
		idp               idpcore.Idp
	)

	idpCtx, err := idpContext(ctx, issuerSettings)
	if err != nil {
		return fmt.Errorf("unable to prepare the IdP context in SetIssuer: %w", err)
	}

	idp, err = s.idpFactory.Create(ctx, issuerSettings)
	if err != nil {
		return fmt.Errorf("idp factory in SetIssuer failed to create an IdP instance: %w", err)
	}

	clientCredentials, err = idp.CreateClientCredentialsPair(idpCtx)
	if err != nil {
		return fmt.Errorf("idp in SetIssuer failed to create client credentials pair: %w", err)
	}

	defer func() {
		// Clean up client credentials if they were created.
		if err != nil && clientCredentials != nil {
			s.deleteClientCredentialsPair(ctx, idp, clientCredentials)
		}
	}()

	err = s.credentialStore.Put(ctx, clientCredentials, clientCredentials.ClientID)
	if err != nil {
		return fmt.Errorf(
			"credential store in SetIssuer failed to store client credentials %s: %w",
			clientCredentials.ClientID,
			err,
		)
	}

	// Register the issuer with the identity service.
	issuer, err := s.identityService.RegisterIssuer(
		ctx,
		clientCredentials,
		organizationID,
	)
	if err != nil {
		// Clean up client credentials if they were created.
		if clientCredentials != nil {
			s.deleteClientCredentialsPair(ctx, idp, clientCredentials)
		}

		return fmt.Errorf("identity service in SetIssuer failed to register issuer: %w", err)
	}

	// Set the issuer ID and key ID in the issuer settings.
	issuerSettings.IssuerID = issuer.CommonName
	issuerSettings.KeyID = issuer.KeyID
	issuerSettings.ClientID = clientCredentials.ClientID

	return nil
}

// idpContext returns the context used to create the issuer's client credentials.
// The SelfIdp uses the user ID in the context as the issuer, which becomes the
// issuer common name in the identity node. Common names are unique, so for self
// issuers the user ID is scoped to the tenant: otherwise a user who owns several
// tenants could only register the issuer of the first one.
// Only the registration is scoped: afterwards the issuer is read from the
// stored IssuerSettings.IssuerID, so existing tenants keep their issuer.
func idpContext(
	ctx context.Context,
	issuerSettings *settingstypes.IssuerSettings,
) (context.Context, error) {
	if issuerSettings.IdpType != settingstypes.IDP_TYPE_SELF {
		return ctx, nil
	}

	tenantID, ok := identitycontext.GetTenantID(ctx)
	if !ok || tenantID == "" {
		return nil, identitycontext.ErrTenantNotFound
	}

	userID, ok := identitycontext.GetUserID(ctx)
	if !ok || userID == "" {
		return nil, identitycontext.ErrUserNotFound
	}

	return identitycontext.InsertUserID(
		ctx,
		idpcore.TenantScopedSelfIssuer(userID, tenantID),
	), nil
}

func (s *issuerService) deleteClientCredentialsPair(
	ctx context.Context,
	idp idpcore.Idp,
	clientCredentials *idpcore.ClientCredentials,
) {
	err := idp.DeleteClientCredentialsPair(ctx, clientCredentials)
	if err != nil {
		log.FromContext(ctx).
			WithError(err).
			Error("idp in SetIssuer failed to delete client credentials pair")
	}
}
