package service

import (
	"context"
	"errors"

	"cloudflare-caching-purge/backend/internal/auth"
	"cloudflare-caching-purge/backend/internal/model"
	"cloudflare-caching-purge/backend/internal/repository"
)

type ConfigService struct {
	configs repository.PurgeConfigRepository
	users   repository.UserRepository
}

func NewConfigService(configs repository.PurgeConfigRepository, users repository.UserRepository) *ConfigService {
	return &ConfigService{
		configs: configs,
		users:   users,
	}
}

type ConfigCenterResponse struct {
	Items []model.PurgeConfig `json:"items"`
	Users []model.User        `json:"users"`
}

func (s *ConfigService) List(ctx context.Context, user auth.SessionUser) (ConfigCenterResponse, error) {
	if user.Role != model.RoleAdmin {
		return ConfigCenterResponse{}, errors.New("仅管理员可查看配置中心")
	}
	items, err := s.configs.ListAll(ctx)
	if err != nil {
		return ConfigCenterResponse{}, err
	}
	users, err := s.users.List(ctx)
	if err != nil {
		return ConfigCenterResponse{}, err
	}
	return ConfigCenterResponse{
		Items: items,
		Users: users,
	}, nil
}

func (s *ConfigService) Save(ctx context.Context, user auth.SessionUser, cfg model.PurgeConfig) (model.PurgeConfig, error) {
	if user.Role != model.RoleAdmin {
		return model.PurgeConfig{}, errors.New("仅管理员可修改配置")
	}
	return s.configs.Save(ctx, cfg)
}

func (s *ConfigService) Delete(ctx context.Context, user auth.SessionUser, id int64) error {
	if user.Role != model.RoleAdmin {
		return errors.New("仅管理员可删除配置")
	}
	return s.configs.Delete(ctx, id)
}

func (s *ConfigService) SaveUser(ctx context.Context, operator auth.SessionUser, user model.User) (model.User, error) {
	if operator.Role != model.RoleAdmin {
		return model.User{}, errors.New("仅管理员可维护用户")
	}
	return s.users.Save(ctx, user)
}

func (s *ConfigService) DeleteUser(ctx context.Context, operator auth.SessionUser, id int64) error {
	if operator.Role != model.RoleAdmin {
		return errors.New("仅管理员可删除用户")
	}
	if id == 0 {
		return errors.New("用户 ID 非法")
	}
	users, err := s.users.List(ctx)
	if err != nil {
		return err
	}
	var target *model.User
	for i := range users {
		if users[i].ID == id {
			target = &users[i]
			break
		}
	}
	if target == nil {
		return repository.ErrUserNotFound
	}
	if target.Username == operator.Username {
		return errors.New("不允许删除当前登录账号")
	}
	if target.Role == model.RoleAdmin {
		total, err := s.users.CountByRole(ctx, model.RoleAdmin)
		if err != nil {
			return err
		}
		if total <= 1 {
			return errors.New("至少保留一个管理员账号")
		}
	}
	return s.users.Delete(ctx, id)
}
