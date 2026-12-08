package tov3

import (
	"context"
	"database/sql"
	"fmt"
)

// hashOAuth2SessionKeys stores every OAuth2 session under the SHA-256 hash of its key, which v3 looks it up by, so apps stay signed in across the upgrade
// A key that already is a hash comes from an earlier run that was interrupted, so it is left alone
func hashOAuth2SessionKeys(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin hashing the OAuth2 session keys: %w", err)
	}
	defer tx.Rollback()

	// Read all sessions first, since SQLite allows no updates while a query is still open on the same connection
	type session struct{ id, key, accessTokenKey string }
	rows, err := tx.QueryContext(ctx, `SELECT id, key, access_token_key FROM oauth2_sessions`)
	if err != nil {
		return fmt.Errorf("failed to read the OAuth2 sessions: %w", err)
	}
	var sessions []session
	for rows.Next() {
		var s session
		err = rows.Scan(&s.id, &s.key, &s.accessTokenKey)
		if err != nil {
			rows.Close()
			return fmt.Errorf("failed to read an OAuth2 session: %w", err)
		}
		sessions = append(sessions, s)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return fmt.Errorf("failed to read the OAuth2 sessions: %w", err)
	}

	// A refresh token session also names the access token issued with it, which is empty for every other kind
	for _, s := range sessions {
		key, accessTokenKey := s.key, s.accessTokenKey
		if !isTokenHash(key) {
			key = hashToken(key)
		}
		if accessTokenKey != "" && !isTokenHash(accessTokenKey) {
			accessTokenKey = hashToken(accessTokenKey)
		}
		if key == s.key && accessTokenKey == s.accessTokenKey {
			continue
		}
		_, err = tx.ExecContext(ctx, `UPDATE oauth2_sessions SET key = $1, access_token_key = $2 WHERE id = $3`, key, accessTokenKey, s.id)
		if err != nil {
			return fmt.Errorf("failed to hash the keys of an OAuth2 session: %w", err)
		}
	}

	return tx.Commit()
}
