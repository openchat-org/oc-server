package model

type AccessTokenPayload struct {
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	Role     string `json:"role"`
}

type RefreshTokenPayload struct {
	UserID  string `json:"user_id"`
	TokenID string `json:"token_id"`
}
