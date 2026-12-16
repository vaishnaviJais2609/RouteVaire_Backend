package services

import (
	"context"
	"errors"
	"strings"

	"RouteVaire/internal/dto"
	"RouteVaire/internal/models"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/security"
	"RouteVaire/pkg/apperror"

	"gorm.io/gorm"
)

type APIKeyService struct {
	orgs        *repository.OrgRepository
	memberships *repository.MembershipRepository
	apps        *repository.AppRepository
	apiKeys     *repository.APIKeyRepository
}

func NewAPIKeyService(orgs *repository.OrgRepository, memberships *repository.MembershipRepository, apps *repository.AppRepository, apiKeys *repository.APIKeyRepository) *APIKeyService {
	return &APIKeyService{
		orgs:        orgs,
		memberships: memberships,
		apps:        apps,
		apiKeys:     apiKeys,
	}
}

func (s *APIKeyService) Generate(ctx context.Context, userID, orgID uint, appID string, req dto.GenerateAPIKeyRequest) (*dto.GenerateAPIKeyResponse, error) {
	if err := authorizeOrgManage(ctx, s.orgs, s.memberships, userID, orgID); err != nil {
		return nil, err
	}

	app, err := s.apps.FindByAppIDAndOrg(ctx, strings.TrimSpace(appID), orgID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrAppNotFound
	}
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	exists, err := s.apiKeys.ExistsByAppAndName(ctx, app.ID, name)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperror.ErrAPIKeyNameTaken
	}

	keyID, err := security.GenerateKeyID()
	if err != nil {
		return nil, err
	}

	rawKey, err := security.GenerateAPIKey(app.Environment)
	if err != nil {
		return nil, err
	}

	keyPrefix := security.APIKeyPrefix(app.Environment)
	lastFour := rawKey[len(rawKey)-4:]
	maskedKey := keyPrefix + "************" + lastFour

	apiKey := &models.APIKey{
		KeyID:          keyID,
		OrganizationID: orgID,
		ApplicationID:  app.ID,
		CreatedBy:      userID,
		Name:           name,
		Environment:    app.Environment,
		KeyPrefix:      keyPrefix,
		LastFour:       lastFour,
		KeyHash:        security.HashToken(rawKey),
	}
	if err := s.apiKeys.Create(ctx, apiKey); err != nil {
		return nil, err
	}

	return &dto.GenerateAPIKeyResponse{
		ID:              apiKey.ID,
		KeyID:           apiKey.KeyID,
		ApplicationID:   app.AppID,
		ApplicationName: app.Name,
		Name:            apiKey.Name,
		Environment:     apiKey.Environment,
		Key:             rawKey,
		MaskedKey:       maskedKey,
		CreatedAt:       apiKey.CreatedAt,
	}, nil
}
