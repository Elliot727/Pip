package game

import "github.com/Elliot727/pip-backend/internal/db"

// Database is the persistence handle. Nil when the store has no database.
func (s *Store) Database() *db.DB {
	if s == nil {
		return nil
	}
	return s.db
}
