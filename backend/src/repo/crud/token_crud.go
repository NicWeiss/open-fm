package crud

import (
	"time"

	"openfm/src/core"
	"openfm/src/repo/models"
)

const tokenColumns = `id, user_id, name, token_hash, token_md5, token_hint, coalesce(client, ''), created_at, last_used_at, revoked_at`

func scanToken(row scanner) (models.ApiToken, error) {
	var t models.ApiToken
	err := row.Scan(&t.Id, &t.UserId, &t.Name, &t.TokenHash, &t.TokenMd5, &t.TokenHint, &t.Client, &t.CreatedAt, &t.LastUsedAt, &t.RevokedAt)
	return t, err
}

func CreateToken(q core.Querier, userId int, name string, hash string, md5 string, hint string, client string) (models.ApiToken, error) {
	return scanToken(q.QueryRow(
		`insert into api_token (user_id, name, token_hash, token_md5, token_hint, client)
		 values ($1, $2, $3, $4, $5, $6) returning `+tokenColumns,
		userId, name, hash, md5, hint, nullableString(client),
	))
}

func GetTokensByUserId(q core.Querier, userId int) ([]models.ApiToken, error) {
	rows, err := q.Query(`select `+tokenColumns+` from api_token where user_id=$1 order by revoked_at is not null, id desc`, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tokens := make([]models.ApiToken, 0)
	for rows.Next() {
		token, err := scanToken(rows)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
	}

	return tokens, rows.Err()
}

// GetActiveTokenByHash returns a not revoked token and its owner.
func GetActiveTokenByHash(q core.Querier, hash string) (models.ApiToken, models.User, error) {
	var t models.ApiToken
	var u models.User

	err := q.QueryRow(
		`select t.id, t.user_id, t.name, t.token_hash, t.token_md5, t.token_hint, coalesce(t.client, ''), t.created_at, t.last_used_at, t.revoked_at,
		        u.id, u.name, u.email, u.password, u.timezone, u.created_at
		 from api_token t join users u on u.id = t.user_id
		 where t.token_hash=$1 and t.revoked_at is null`,
		hash,
	).Scan(
		&t.Id, &t.UserId, &t.Name, &t.TokenHash, &t.TokenMd5, &t.TokenHint, &t.Client, &t.CreatedAt, &t.LastUsedAt, &t.RevokedAt,
		&u.Id, &u.Name, &u.Email, &u.Password, &u.Timezone, &u.CreatedAt,
	)

	return t, u, err
}

func GetActiveTokensByUserId(q core.Querier, userId int) ([]models.ApiToken, error) {
	rows, err := q.Query(`select `+tokenColumns+` from api_token where user_id=$1 and revoked_at is null order by id`, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tokens := make([]models.ApiToken, 0)
	for rows.Next() {
		token, err := scanToken(rows)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
	}

	return tokens, rows.Err()
}

func TouchToken(q core.Querier, id int, now time.Time) error {
	// once a minute is enough, it saves the writes of every scrobble
	_, err := q.Exec(
		`update api_token set last_used_at=$2 where id=$1 and (last_used_at is null or last_used_at < $2::timestamp - interval '1 minute')`,
		id, now.UTC(),
	)
	return err
}

func RevokeToken(q core.Querier, id int, userId int, now time.Time) (bool, error) {
	result, err := q.Exec(`update api_token set revoked_at=$3 where id=$1 and user_id=$2 and revoked_at is null`, id, userId, now.UTC())
	if err != nil {
		return false, err
	}

	affected, err := result.RowsAffected()
	return affected > 0, err
}

func DeleteToken(q core.Querier, id int, userId int) (bool, error) {
	result, err := q.Exec(`delete from api_token where id=$1 and user_id=$2 and revoked_at is not null`, id, userId)
	if err != nil {
		return false, err
	}

	affected, err := result.RowsAffected()
	return affected > 0, err
}

// --- the last.fm authorization flow ---

const authRequestColumns = `id, token, api_key, user_id, approved_at, expire_at`

func scanAuthRequest(row scanner) (models.AuthRequest, error) {
	var r models.AuthRequest
	err := row.Scan(&r.Id, &r.Token, &r.ApiKey, &r.UserId, &r.ApprovedAt, &r.ExpireAt)
	return r, err
}

func CreateAuthRequest(q core.Querier, token string, apiKey string, expireAt time.Time) error {
	_, err := q.Exec(`insert into auth_request (token, api_key, expire_at) values ($1, $2, $3)`, token, apiKey, expireAt.UTC())
	return err
}

func GetAuthRequest(q core.Querier, token string, now time.Time) (models.AuthRequest, error) {
	return scanAuthRequest(q.QueryRow(
		`select `+authRequestColumns+` from auth_request where token=$1 and expire_at > $2`,
		token, now.UTC(),
	))
}

func ApproveAuthRequest(q core.Querier, token string, userId int, now time.Time) (bool, error) {
	result, err := q.Exec(
		`update auth_request set user_id=$2, approved_at=$3 where token=$1 and expire_at > $3 and approved_at is null`,
		token, userId, now.UTC(),
	)
	if err != nil {
		return false, err
	}

	affected, err := result.RowsAffected()
	return affected > 0, err
}

func DeleteAuthRequest(q core.Querier, token string) error {
	_, err := q.Exec(`delete from auth_request where token=$1`, token)
	return err
}

// --- Audioscrobbler 1.2 sessions ---

func CreateLegacySession(q core.Querier, session string, userId int, tokenId int, expireAt time.Time) error {
	_, err := q.Exec(
		`insert into legacy_session (session, user_id, api_token_id, expire_at) values ($1, $2, $3, $4)`,
		session, userId, tokenId, expireAt.UTC(),
	)
	return err
}

// GetUserByLegacySession returns the owner of a living 1.2 session whose
// token is not revoked.
func GetUserByLegacySession(q core.Querier, session string, now time.Time) (models.User, error) {
	return scanUser(q.QueryRow(
		`select u.id, u.name, u.email, u.password, u.timezone, u.created_at
		 from legacy_session s
		 join api_token t on t.id = s.api_token_id and t.revoked_at is null
		 join users u on u.id = s.user_id
		 where s.session=$1 and s.expire_at > $2`,
		session, now.UTC(),
	))
}
