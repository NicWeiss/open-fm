package session_service

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"time"

	"openfm/src/core"
	"openfm/src/repo/crud"
	"openfm/src/repo/models"
)

const sessionLifetime = 30 * 24 * time.Hour

func newToken() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}

	return hex.EncodeToString(raw), nil
}

// SetSession creates a web session for the user and returns its token.
func SetSession(userId int, client *models.ClientInfo) (string, error) {
	token, err := newToken()
	if err != nil {
		return "", err
	}

	var clientJson json.RawMessage
	if client != nil {
		if clientJson, err = json.Marshal(client); err != nil {
			return "", err
		}
	}

	_, err = crud.CreateSession(core.DB, token, userId, clientJson, time.Now().Add(sessionLifetime))
	return token, err
}

// GetUserBySession returns the owner of an alive session.
func GetUserBySession(token string) (models.User, error) {
	return crud.GetUserBySession(core.DB, token, time.Now())
}

func Logout(token string) error {
	return crud.DeleteSessionByToken(core.DB, token)
}

func ClearExpiredSessions() error {
	return crud.ClearExpiredSessions(core.DB, time.Now())
}
