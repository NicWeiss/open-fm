package crud

import (
	"encoding/json"
	"time"

	"openfm/src/core"
	"openfm/src/repo/models"
)

const sessionColumns = `id, session, user_id, client, expire_at, created_at`

func scanSession(row scanner) (models.Session, error) {
	var s models.Session
	var client []byte

	err := row.Scan(&s.Id, &s.Session, &s.UserId, &client, &s.ExpireAt, &s.CreatedAt)
	s.Client = client
	return s, err
}

func CreateSession(q core.Querier, token string, userId int, client json.RawMessage, expireAt time.Time) (models.Session, error) {
	return scanSession(q.QueryRow(
		`insert into session (session, user_id, client, expire_at) values ($1, $2, $3, $4) returning `+sessionColumns,
		token, userId, nullableJson(client), expireAt.UTC(),
	))
}

// GetUserBySession returns the owner of a living session.
func GetUserBySession(q core.Querier, token string, now time.Time) (models.User, error) {
	return scanUser(q.QueryRow(
		`select u.id, u.name, u.email, u.password, u.timezone, u.created_at
		 from session s join users u on u.id = s.user_id
		 where s.session=$1 and s.expire_at > $2`,
		token, now.UTC(),
	))
}

func DeleteSessionByToken(q core.Querier, token string) error {
	_, err := q.Exec(`delete from session where session=$1`, token)
	return err
}

func DeleteSessionsByUserId(q core.Querier, userId int) error {
	_, err := q.Exec(`delete from session where user_id=$1`, userId)
	return err
}

func ClearExpiredSessions(q core.Querier, now time.Time) error {
	if _, err := q.Exec(`delete from session where expire_at < $1`, now.UTC()); err != nil {
		return err
	}
	if _, err := q.Exec(`delete from legacy_session where expire_at < $1`, now.UTC()); err != nil {
		return err
	}
	_, err := q.Exec(`delete from auth_request where expire_at < $1`, now.UTC())
	return err
}
