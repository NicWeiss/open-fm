package crud

import (
	"time"

	"openfm/src/core"
	"openfm/src/repo/models"
)

const userColumns = `id, name, email, password, timezone, created_at`

func scanUser(row scanner) (models.User, error) {
	var u models.User
	err := row.Scan(&u.Id, &u.Name, &u.Email, &u.Password, &u.Timezone, &u.CreatedAt)
	return u, err
}

func CreateUser(q core.Querier, name string, email string, passwordHash string, timezone string, now time.Time) (models.User, error) {
	return scanUser(q.QueryRow(
		`insert into users (name, email, password, timezone, created_at) values ($1, $2, $3, $4, $5) returning `+userColumns,
		name, email, passwordHash, timezone, now.UTC(),
	))
}

func GetUserById(q core.Querier, id int) (models.User, error) {
	return scanUser(q.QueryRow(`select `+userColumns+` from users where id=$1`, id))
}

func GetUserByEmail(q core.Querier, email string) (models.User, error) {
	return scanUser(q.QueryRow(`select `+userColumns+` from users where lower(email)=lower($1)`, email))
}

func GetUserByName(q core.Querier, name string) (models.User, error) {
	return scanUser(q.QueryRow(`select `+userColumns+` from users where lower(name)=lower($1)`, name))
}

// GetUserByLogin finds the user by the name or by the email.
func GetUserByLogin(q core.Querier, login string) (models.User, error) {
	return scanUser(q.QueryRow(
		`select `+userColumns+` from users where lower(name)=lower($1) or lower(email)=lower($1) order by id limit 1`,
		login,
	))
}

func UpdateUserPassword(q core.Querier, id int, passwordHash string) error {
	_, err := q.Exec(`update users set password=$2 where id=$1`, id, passwordHash)
	return err
}

func UpdateUserProfile(q core.Querier, id int, name string, timezone string) (models.User, error) {
	return scanUser(q.QueryRow(
		`update users set name=$2, timezone=$3 where id=$1 returning `+userColumns,
		id, name, timezone,
	))
}

func CountUsers(q core.Querier) (int, error) {
	var count int
	err := q.QueryRow(`select count(*) from users`).Scan(&count)
	return count, err
}
