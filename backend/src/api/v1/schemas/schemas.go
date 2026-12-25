package schemas

import "openfm/src/repo/models"

type LoginParams struct {
	Email    string             `json:"email" binding:"required"`
	Password string             `json:"password" binding:"required"`
	Client   *models.ClientInfo `json:"client"`
}

type SignUpParams struct {
	Email    string             `json:"email" binding:"required"`
	Code     string             `json:"code" binding:"required"`
	Name     string             `json:"name" binding:"required"`
	Password string             `json:"password" binding:"required"`
	Timezone string             `json:"timezone"`
	Client   *models.ClientInfo `json:"client"`
}

type CodeRequestParams struct {
	Email string `json:"email" binding:"required"`
}

type RestoreParams struct {
	Email string `json:"email" binding:"required"`
}

type RestoreVerifyCodeParams struct {
	Code string `json:"code" binding:"required"`
}

type RestorePasswordParams struct {
	Code     string `json:"code" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type SessionResponse struct {
	Session string `json:"session"`
}

type ProfileParams struct {
	Name     string `json:"name"`
	Timezone string `json:"timezone"`
}

type PasswordParams struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
}

type TokenParams struct {
	Name string `json:"name"`
}

type CreatedTokenResponse struct {
	Token  string          `json:"token"`
	Record models.ApiToken `json:"record"`
}

type LoveParams struct {
	TrackId int  `json:"track_id" binding:"required"`
	Loved   bool `json:"loved"`
}

type LastfmImportParams struct {
	LastfmUser string `json:"lastfm_user" binding:"required"`
	ApiKey     string `json:"api_key"`
	ApiUrl     string `json:"api_url"`
	OnlyNew    bool   `json:"only_new"`
}

type WebAuthParams struct {
	ApiKey string `json:"api_key"`
	Cb     string `json:"cb" binding:"required"`
}
