package service

import (
	"context"

	"github.com/openchat-org/oc-server/internal/tenant/config"
	"github.com/openchat-org/oc-server/internal/tenant/model"
	"github.com/openchat-org/oc-server/pkg/jwt"
)

type AuthService struct {
	cfg                   *config.Config
	accessTokenGenerator  *jwt.JWT[model.AccessTokenPayload]
	refreshTokenGenerator *jwt.JWT[model.RefreshTokenPayload]
}

func NewAuthService(cfg *config.Config) *AuthService {
	return &AuthService{
		cfg:                   cfg,
		accessTokenGenerator:  jwt.New[model.AccessTokenPayload]([]byte(cfg.JWT.AccessSecret), cfg.JWT.Issuer, cfg.JWT.AccessExpire),
		refreshTokenGenerator: jwt.New[model.RefreshTokenPayload]([]byte(cfg.JWT.RefreshSecret), cfg.JWT.Issuer, cfg.JWT.RefreshExpire),
	}
}

func (s *AuthService) Login(ctx context.Context, userID string) (string, error) {
	return s.accessTokenGenerator.Generate(model.AccessTokenPayload{UserID: userID})
}

func (s *AuthService) Refresh(ctx context.Context, userID string) (string, error) {
	return s.refreshTokenGenerator.Generate(model.RefreshTokenPayload{UserID: userID})
}
