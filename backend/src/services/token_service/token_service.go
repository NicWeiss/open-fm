// Package token_service manages the API tokens of the scrobblers.
//
// A token is what last.fm calls a "session key" (sk): a 32 characters hex
// string. It is shown to the user once, only its hashes are stored.
package token_service

import (
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
	"time"

	"openfm/src/core"
	"openfm/src/repo/crud"
	"openfm/src/repo/models"
	"openfm/src/services/apperr"
	"openfm/src/services/user_service"
)

const (
	authRequestLifetime = time.Hour
	maxNameLength       = 64
)

func randomHex(size int) (string, error) {
	raw := make([]byte, size)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}

	return hex.EncodeToString(raw), nil
}

func Hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func Md5(value string) string {
	sum := md5.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}

// Create issues a new token and returns it with its record.
func Create(user models.User, name string, client string) (string, models.ApiToken, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "API token"
	}
	if len([]rune(name)) > maxNameLength {
		name = string([]rune(name)[:maxNameLength])
	}

	token, err := randomHex(16)
	if err != nil {
		return "", models.ApiToken{}, err
	}

	hint := token[:4] + "…" + token[len(token)-4:]
	record, err := crud.CreateToken(core.DB, user.Id, name, Hash(token), Md5(token), hint, client)
	return token, record, err
}

func List(user models.User) ([]models.ApiToken, error) {
	return crud.GetTokensByUserId(core.DB, user.Id)
}

func Revoke(user models.User, id int) error {
	found, err := crud.RevokeToken(core.DB, id, user.Id, time.Now())
	if err != nil {
		return err
	}
	if !found {
		return apperr.NotFound("Token not found")
	}

	return nil
}

// Delete removes a revoked token from the list.
func Delete(user models.User, id int) error {
	found, err := crud.DeleteToken(core.DB, id, user.Id)
	if err != nil {
		return err
	}
	if !found {
		return apperr.NotFound("Revoked token not found")
	}

	return nil
}

// Authenticate returns the owner of an active token.
func Authenticate(token string) (models.User, models.ApiToken, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return models.User{}, models.ApiToken{}, crud.ErrNotFound
	}

	record, user, err := crud.GetActiveTokenByHash(core.DB, Hash(token))
	if err != nil {
		return models.User{}, models.ApiToken{}, err
	}

	crud.TouchToken(core.DB, record.Id, time.Now())
	return user, record, nil
}

// MobileSession is the last.fm auth.getMobileSession: the password is either
// an API token of the user (it is returned back) or the account password
// (a new token is issued for the client).
func MobileSession(login string, password string, apiKey string) (models.User, string, error) {
	user, err := crud.GetUserByLogin(core.DB, strings.TrimSpace(login))
	if err != nil {
		return models.User{}, "", apperr.InvalidIfNoRows(err, "Invalid username or password")
	}

	if tokenUser, _, err := Authenticate(password); err == nil && tokenUser.Id == user.Id {
		return user, strings.TrimSpace(password), nil
	}

	if !user_service.CheckPassword(user, password) {
		return models.User{}, "", apperr.Invalid("Invalid username or password")
	}

	token, _, err := Create(user, "Mobile session", apiKey)
	return user, token, err
}

// LegacyAuthenticate checks the Audioscrobbler 1.2 handshake:
// auth = md5(md5(token) + timestamp). It returns the token used.
func LegacyAuthenticate(login string, timestamp string, auth string) (models.User, models.ApiToken, error) {
	user, err := crud.GetUserByLogin(core.DB, strings.TrimSpace(login))
	if err != nil {
		return models.User{}, models.ApiToken{}, err
	}

	tokens, err := crud.GetActiveTokensByUserId(core.DB, user.Id)
	if err != nil {
		return models.User{}, models.ApiToken{}, err
	}

	auth = strings.ToLower(strings.TrimSpace(auth))
	for _, token := range tokens {
		expected := Md5(token.TokenMd5 + timestamp)
		if subtle.ConstantTimeCompare([]byte(expected), []byte(auth)) == 1 {
			crud.TouchToken(core.DB, token.Id, time.Now())
			return user, token, nil
		}
	}

	return models.User{}, models.ApiToken{}, crud.ErrNotFound
}

func CreateLegacySession(user models.User, token models.ApiToken) (string, error) {
	session, err := randomHex(16)
	if err != nil {
		return "", err
	}

	err = crud.CreateLegacySession(core.DB, session, user.Id, token.Id, time.Now().Add(30*24*time.Hour))
	return session, err
}

func GetUserByLegacySession(session string) (models.User, error) {
	return crud.GetUserByLegacySession(core.DB, strings.TrimSpace(session), time.Now())
}

// --- the last.fm desktop/web authorization: auth.getToken -> approve -> auth.getSession ---

func CreateAuthRequest(apiKey string) (string, error) {
	token, err := randomHex(16)
	if err != nil {
		return "", err
	}

	return token, crud.CreateAuthRequest(core.DB, token, apiKey, time.Now().Add(authRequestLifetime))
}

func GetAuthRequest(token string) (models.AuthRequest, error) {
	request, err := crud.GetAuthRequest(core.DB, token, time.Now())
	return request, apperr.NotFoundIfNoRows(err, "Authorization request is not found or expired")
}

func ApproveAuthRequest(user models.User, token string) error {
	approved, err := crud.ApproveAuthRequest(core.DB, token, user.Id, time.Now())
	if err != nil {
		return err
	}
	if !approved {
		return apperr.NotFound("Authorization request is not found, expired or already approved")
	}

	return nil
}

// ErrNotApproved: the user has not approved the authorization request yet.
var ErrNotApproved = apperr.Invalid("This token has not been authorized")

// ExchangeAuthRequest is the auth.getSession: an approved request turns into a token.
func ExchangeAuthRequest(token string) (models.User, string, error) {
	request, err := crud.GetAuthRequest(core.DB, token, time.Now())
	if err != nil {
		return models.User{}, "", err
	}
	if request.UserId == nil || request.ApprovedAt == nil {
		return models.User{}, "", ErrNotApproved
	}

	user, err := crud.GetUserById(core.DB, *request.UserId)
	if err != nil {
		return models.User{}, "", err
	}

	name := "Application"
	if request.ApiKey != "" {
		name = "Application " + request.ApiKey
		if len(request.ApiKey) > 12 {
			name = "Application " + request.ApiKey[:12] + "…"
		}
	}

	sessionKey, _, err := Create(user, name, request.ApiKey)
	if err != nil {
		return models.User{}, "", err
	}

	return user, sessionKey, crud.DeleteAuthRequest(core.DB, token)
}
