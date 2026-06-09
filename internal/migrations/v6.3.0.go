package migrations

import (
	"log"

	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V6_3_0 adds the optin_unsubscribe_header column to the lists table.
// Existing lists default to TRUE, preserving the current behaviour.
func V6_3_0(db *sqlx.DB, fs stuffbin.FileSystem, ko *koanf.Koanf, lo *log.Logger) error {
	if _, err := db.Exec(`
		ALTER TABLE lists
		ADD COLUMN IF NOT EXISTS optin_unsubscribe_header BOOLEAN NOT NULL DEFAULT TRUE;
	`); err != nil {
		return err
	}

	return nil
}
