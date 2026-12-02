package iamstore

import (
	"context"
	"database/sql"
	"errors"
)

// UserPreferencesRow holds a user's self-service preferences. The zero value is
// the defaults returned when the user has never saved any.
type UserPreferencesRow struct {
	DisplayName string
}

// userPreferencesSchema mirrors database/sqlite/migrations/2.user_preferences.sql
// for OpenMemory, which applies the armature-iam schema rather than running migrations.
const userPreferencesSchema = `
CREATE TABLE IF NOT EXISTS user_preferences (
  id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
  created_at TEXT NOT NULL DEFAULT (datetime('now')),
  updated_at TEXT NOT NULL DEFAULT (datetime('now')),
  user_account_id INTEGER NOT NULL REFERENCES user_accounts(id) ON DELETE CASCADE,
  display_name TEXT NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_preferences_user_account_id ON user_preferences(user_account_id);
`

// GetUserPreferences returns the user's preferences, or the defaults when none are saved.
func (s *SQLite) GetUserPreferences(ctx context.Context, userID int) (UserPreferencesRow, error) {
	var row UserPreferencesRow
	err := s.db.QueryRowContext(ctx,
		`SELECT display_name FROM user_preferences WHERE user_account_id = ?`, userID,
	).Scan(&row.DisplayName)
	if errors.Is(err, sql.ErrNoRows) {
		return UserPreferencesRow{}, nil
	}
	return row, err
}

// SaveUserPreferences creates or replaces the user's preferences.
func (s *SQLite) SaveUserPreferences(ctx context.Context, userID int, prefs UserPreferencesRow) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO user_preferences (user_account_id, display_name, created_at, updated_at)
VALUES (?, ?, datetime('now'), datetime('now'))
ON CONFLICT(user_account_id) DO UPDATE SET
  display_name = excluded.display_name,
  updated_at = datetime('now')`,
		userID, prefs.DisplayName)
	return err
}
