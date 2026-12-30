package auth_service

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"math/big"
	"strconv"
	"strings"
	"time"

	"openfm/src/core"
	"openfm/src/repo/crud"
	"openfm/src/repo/models"
	"openfm/src/services/apperr"
	"openfm/src/services/email_service"
	"openfm/src/templates"
)

const (
	codeLifetime    = 3 * time.Minute
	restoreLifetime = 30 * time.Minute
)

func ensureNoActualCode(email string) error {
	_, err := crud.GetActualRegCodeByEmail(core.DB, email, time.Now())
	if err == nil {
		return apperr.Invalid("Code already sent")
	}
	if !apperr.IsNoRows(err) {
		return err
	}

	return nil
}

// sendCode stores the code first, so a code from a delivered letter is always
// valid. If the letter is not sent the code is removed to let the user retry.
func sendCode(email string, code string, lifetime time.Duration, subject string, html string) error {
	err := crud.CreateRegCode(core.DB, code, email, time.Now().Add(lifetime))
	if err != nil {
		return err
	}

	if err = email_service.Send(email, subject, "", html); err != nil {
		log.Printf("SMTP error: %v", err)
		crud.RemoveRegCode(core.DB, code, email)
		return apperr.Invalid("Error while sending code")
	}

	return nil
}

func ensureSignUpAllowed() error {
	if !core.Cfg.DisableSignUp {
		return nil
	}

	// the very first user (the owner) can always sign up
	count, err := crud.CountUsers(core.DB)
	if err != nil {
		return err
	}
	if count > 0 {
		return apperr.Invalid("Registration is closed")
	}

	return nil
}

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(email, "@") || len(email) < 3 {
		return "", apperr.Invalid("Wrong email")
	}

	return email, nil
}

func SendVerifyCode(email string) error {
	if err := ensureSignUpAllowed(); err != nil {
		return err
	}

	email, err := normalizeEmail(email)
	if err != nil {
		return err
	}

	_, err = crud.GetUserByEmail(core.DB, email)
	if err == nil {
		return apperr.Invalid("Email is busy")
	}
	if !apperr.IsNoRows(err) {
		return err
	}

	if err = ensureNoActualCode(email); err != nil {
		return err
	}

	number, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		return err
	}
	code := strconv.Itoa(1000 + int(number.Int64()))

	// the code in the subject: it is seen in the notification and the letters are not merged into one thread
	return sendCode(email, code, codeLifetime, "Open FM: код "+code, templates.RegCodeEmail(code))
}

func VerifyCodeAndEmail(code string, email string) error {
	if err := ensureSignUpAllowed(); err != nil {
		return err
	}

	email, err := normalizeEmail(email)
	if err != nil {
		return err
	}

	_, err = crud.GetUserByEmail(core.DB, email)
	if err == nil {
		return apperr.Invalid("Email is busy")
	}
	if !apperr.IsNoRows(err) {
		return err
	}

	_, err = crud.GetActualRegCodeByCodeAndEmail(core.DB, strings.TrimSpace(code), email, time.Now())
	return apperr.InvalidIfNoRows(err, "Code wrong or expired")
}

func VerifyRestoreCode(code string) (models.RegCode, error) {
	// the numeric registration codes are short, only the long tokens restore
	if len(code) < 32 {
		return models.RegCode{}, apperr.Invalid("Restore code is wrong")
	}

	regCode, err := crud.GetActualRegCodeByCode(core.DB, code, time.Now())
	return regCode, apperr.InvalidIfNoRows(err, "Restore code is wrong")
}

func ClearRegCode(code string, email string) error {
	return crud.RemoveRegCode(core.DB, strings.TrimSpace(code), strings.ToLower(strings.TrimSpace(email)))
}

// SendRestoreCode mails a link for the password restoring.
func SendRestoreCode(protocol string, domain string, email string) error {
	email, err := normalizeEmail(email)
	if err != nil {
		return err
	}

	_, err = crud.GetUserByEmail(core.DB, email)
	if err != nil {
		return apperr.InvalidIfNoRows(err, "User with this email not found")
	}

	if err = ensureNoActualCode(email); err != nil {
		return err
	}

	raw := make([]byte, 20)
	if _, err = rand.Read(raw); err != nil {
		return err
	}
	token := hex.EncodeToString(raw)

	return sendCode(email, token, restoreLifetime, "Password restore", templates.RestoreLinkEmail(protocol, domain, token))
}

func ClearExpiredCodes() error {
	return crud.ClearExpiredRegCodes(core.DB, time.Now())
}
