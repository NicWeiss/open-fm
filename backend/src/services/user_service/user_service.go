package user_service

import (
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"openfm/src/core"
	"openfm/src/repo/crud"
	"openfm/src/repo/models"
	"openfm/src/services/apperr"
)

// the name is used by the scrobblers (last.fm "username"), so it is simple
var namePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{1,29}$`)

const minPasswordLength = 6

func CryptPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func CheckPassword(user models.User, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) == nil
}

func ValidateName(name string) error {
	if !namePattern.MatchString(name) {
		return apperr.Invalid("Name must be 2-30 latin letters, digits, '_', '.' or '-'")
	}

	return nil
}

func validatePassword(password string) error {
	if len(password) < minPasswordLength {
		return apperr.Invalid("Password is too short")
	}

	return nil
}

func ValidateTimezone(timezone string) error {
	if timezone == "" {
		return apperr.Invalid("Timezone is required")
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return apperr.Invalid("Unknown timezone")
	}

	return nil
}

func GetByPasswordAndEmail(password string, email string) (models.User, error) {
	user, err := crud.GetUserByLogin(core.DB, strings.TrimSpace(email))
	if err != nil {
		return models.User{}, apperr.InvalidIfNoRows(err, "Wrong email or password")
	}
	if !CheckPassword(user, password) {
		return models.User{}, apperr.Invalid("Wrong email or password")
	}

	return user, nil
}

func ensureNameIsFree(name string, exceptId int) error {
	user, err := crud.GetUserByName(core.DB, name)
	if err == nil && user.Id != exceptId {
		return apperr.Invalid("Name is busy")
	}
	if err != nil && !apperr.IsNoRows(err) {
		return err
	}

	return nil
}

func Register(name string, email string, password string, timezone string) (models.User, error) {
	name = strings.TrimSpace(name)
	if err := ValidateName(name); err != nil {
		return models.User{}, err
	}
	if err := validatePassword(password); err != nil {
		return models.User{}, err
	}
	if ValidateTimezone(timezone) != nil {
		timezone = "UTC"
	}

	_, err := crud.GetUserByEmail(core.DB, email)
	if err == nil {
		return models.User{}, apperr.Invalid("Email is busy")
	}
	if !apperr.IsNoRows(err) {
		return models.User{}, err
	}
	if err = ensureNameIsFree(name, 0); err != nil {
		return models.User{}, err
	}

	hash, err := CryptPassword(password)
	if err != nil {
		return models.User{}, err
	}

	return crud.CreateUser(core.DB, name, strings.ToLower(strings.TrimSpace(email)), hash, timezone, time.Now())
}

func ChangePassword(user models.User, currentPassword string, newPassword string) error {
	if !CheckPassword(user, currentPassword) {
		return apperr.Invalid("Current password is wrong")
	}

	return setPassword(user.Id, newPassword)
}

func setPassword(userId int, password string) error {
	if err := validatePassword(password); err != nil {
		return err
	}

	hash, err := CryptPassword(password)
	if err != nil {
		return err
	}

	return crud.UpdateUserPassword(core.DB, userId, hash)
}

func ChangePasswordByEmail(email string, password string) error {
	user, err := crud.GetUserByEmail(core.DB, email)
	if err != nil {
		return apperr.InvalidIfNoRows(err, "User not found")
	}

	if err = setPassword(user.Id, password); err != nil {
		return err
	}

	// somebody could know the old password: close all the sessions
	return crud.DeleteSessionsByUserId(core.DB, user.Id)
}

// UpdateProfile changes the name and the timezone, empty values stay as they are.
func UpdateProfile(user models.User, name string, timezone string) (models.User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = user.Name
	}
	if timezone == "" {
		timezone = user.Timezone
	}

	if err := ValidateName(name); err != nil {
		return models.User{}, err
	}
	if err := ValidateTimezone(timezone); err != nil {
		return models.User{}, err
	}
	if err := ensureNameIsFree(name, user.Id); err != nil {
		return models.User{}, err
	}

	return crud.UpdateUserProfile(core.DB, user.Id, name, timezone)
}
