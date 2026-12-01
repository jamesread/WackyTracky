-- +migrate Up

-- Per-user, self-service preferences (not admin cvars). A missing row means defaults.
CREATE TABLE user_preferences (
  id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
  created_at TEXT NOT NULL DEFAULT (datetime('now')),
  updated_at TEXT NOT NULL DEFAULT (datetime('now')),
  user_account_id INTEGER NOT NULL REFERENCES user_accounts(id) ON DELETE CASCADE,
  -- Shown in the header instead of the username; empty = use the username.
  display_name TEXT NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX idx_user_preferences_user_account_id ON user_preferences(user_account_id);

-- +migrate Down

DROP TABLE IF EXISTS user_preferences;
