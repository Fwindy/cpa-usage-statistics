package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"strings"
)

type privacyFilter struct {
	salt []byte
}

func (s *SQLiteStore) setPrivacyMode(enabled bool) error {
	if !enabled {
		s.privacy.Store(nil)
		return nil
	}
	if s.privacy.Load() != nil {
		return nil
	}
	// Keep labels stable across restarts, but distinct across databases.
	var filter privacyFilter
	err := s.db.QueryRow(`
CREATE TABLE IF NOT EXISTS usage_privacy (id INTEGER PRIMARY KEY, salt BLOB NOT NULL);
INSERT OR IGNORE INTO usage_privacy (id, salt) VALUES (1, randomblob(32));
SELECT salt FROM usage_privacy WHERE id = 1`).Scan(&filter.salt)
	if err != nil {
		return fmt.Errorf("usage sqlite load privacy salt: %w", err)
	}
	s.privacy.Store(&filter)
	return nil
}

func (p *privacyFilter) keyLabel(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return "" // Preserve provider fallback.
	}
	mac := hmac.New(sha256.New, p.salt)
	mac.Write([]byte(key))
	return fmt.Sprintf("Key-%x", mac.Sum(nil)[:16])
}
