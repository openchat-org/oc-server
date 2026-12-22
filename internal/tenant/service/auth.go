package service

import (
	"context"

	"github.com/openchat-org/oc-server/internal/tenant/config"
	"github.com/openchat-org/oc-server/internal/tenant/model"
	"github.com/openchat-org/oc-server/pkg/jwtx"
)

type AuthService struct {
	cfg                   *config.Config
	accessTokenGenerator  *jwtx.JWT[model.AccessToken]
	refreshTokenGenerator *jwtx.JWT[model.RefreshToken]
}

func NewAuthService(cfg *config.Config) *AuthService {
	return &AuthService{
		cfg:                   cfg,
		accessTokenGenerator:  jwtx.New[model.AccessToken]([]byte(cfg.JWT.AccessSecret), cfg.JWT.Issuer, cfg.JWT.AccessExpire),
		refreshTokenGenerator: jwtx.New[model.RefreshToken]([]byte(cfg.JWT.RefreshSecret), cfg.JWT.Issuer, cfg.JWT.RefreshExpire),
	}
}

func (s *AuthService) Login(ctx context.Context, userID string) (string, error) {
	return s.accessTokenGenerator.Generate(model.AccessToken{UserID: userID})
}

func (s *AuthService) Refresh(ctx context.Context, userID string) (string, error) {
	return s.refreshTokenGenerator.Generate(model.RefreshToken{UserID: userID})
}
