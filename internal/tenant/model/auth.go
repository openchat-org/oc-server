package model

type AccessToken struct {
	UserID string `json:"user_id"`
}

type RefreshToken struct {
	UserID string `json:"user_id"`
}
