package crud

import (
	"database/sql"
	"encoding/json"
)

// ErrNotFound is returned by all single row getters when there is no record.
var ErrNotFound = sql.ErrNoRows

// scanner is implemented by *sql.Row and *sql.Rows.
type scanner interface {
	Scan(dest ...any) error
}

func nullableJson(raw json.RawMessage) any {
	if len(raw) == 0 {
		return nil
	}

	// json is passed as string: lib/pq would send []byte as bytea
	return string(raw)
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}

	return value
}

func nullableInt(value int) any {
	if value <= 0 {
		return nil
	}

	return value
}
