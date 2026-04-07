package service

import (
	"context"

	"cloudflare-caching-purge/backend/internal/auth"
	"cloudflare-caching-purge/backend/internal/model"
	"cloudflare-caching-purge/backend/internal/repository"
)

type DomainService struct {
	appName string
	repo    repository.PurgeConfigRepository
}

func NewDomainService(appName string, repo repository.PurgeConfigRepository) *DomainService {
	return &DomainService{
		appName: appName,
		repo:    repo,
	}
}

type DomainsResponse struct {
	AppName string              `json:"appName"`
	Items   []model.PurgeConfig `json:"items"`
}

func (s *DomainService) List(ctx context.Context, user auth.SessionUser) (DomainsResponse, error) {
	var (
		items []model.PurgeConfig
		err   error
	)
	if user.Role == model.RoleAdmin {
		items, err = s.repo.ListAll(ctx)
	} else {
		items, err = s.repo.ListByUsername(ctx, user.Username)
	}
	if err != nil {
		return DomainsResponse{}, err
	}
	if items == nil {
		items = []model.PurgeConfig{}
	}
	return DomainsResponse{
		AppName: s.appName,
		Items:   items,
	}, nil
}
