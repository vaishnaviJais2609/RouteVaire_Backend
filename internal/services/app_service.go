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

type AppService struct {
	orgs        *repository.OrgRepository
	memberships *repository.MembershipRepository
	apps        *repository.AppRepository
}

func NewAppService(orgs *repository.OrgRepository, memberships *repository.MembershipRepository, apps *repository.AppRepository) *AppService {
	return &AppService{
		orgs:        orgs,
		memberships: memberships,
		apps:        apps,
	}
}

func (s *AppService) Register(ctx context.Context, userID, orgID uint, req dto.RegisterAppRequest) (*dto.AppResponse, error) {
	if err := authorizeOrgManage(ctx, s.orgs, s.memberships, userID, orgID); err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	description := strings.TrimSpace(req.Description)
	env := strings.ToLower(strings.TrimSpace(req.Environment))
	appURL := strings.TrimSpace(req.URL)

	exists, err := s.apps.ExistsByNameAndEnv(ctx, orgID, name, env)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperror.ErrAppNameTaken
	}

	appID, err := security.GenerateAppID()
	if err != nil {
		return nil, err
	}

	app := &models.Application{
		AppID:          appID,
		OrganizationID: orgID,
		CreatedBy:      userID,
		Name:           name,
		Description:    description,
		Environment:    env,
		URL:            appURL,
	}
	if err := s.apps.Create(ctx, app); err != nil {
		return nil, err
	}

	return &dto.AppResponse{
		ID:             app.ID,
		AppID:          app.AppID,
		OrganizationID: app.OrganizationID,
		Name:           app.Name,
		Description:    app.Description,
		Environment:    app.Environment,
		URL:            app.URL,
		CreatedAt:      app.CreatedAt,
	}, nil
}

func authorizeOrgManage(ctx context.Context, orgs *repository.OrgRepository, memberships *repository.MembershipRepository, userID, orgID uint) error {
	if _, err := orgs.FindByID(ctx, orgID); errors.Is(err, gorm.ErrRecordNotFound) {
		return apperror.ErrOrgNotFound
	} else if err != nil {
		return err
	}

	membership, err := memberships.Find(ctx, userID, orgID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperror.ErrForbidden
	}
	if err != nil {
		return err
	}

	if !canManageApps(membership.Role) {
		return apperror.ErrForbidden
	}
	return nil
}

func canManageApps(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "owner", "admin", "developer":
		return true
	default:
		return false
	}
}
