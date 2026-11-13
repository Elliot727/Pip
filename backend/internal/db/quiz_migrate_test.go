package db_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/rating"
	_ "modernc.org/sqlite"
)

func TestQuizMigrationRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pip.db")
	seedRatingRow(t, path)

	database := openQuizDB(t, path)
	human := quizHuman(t, database)
	if human.Rating != 1620.5 || human.Games != 7 {
		t.Fatalf("migration changed the glicko row: %+v", human)
	}
	got, err := database.QuizRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if got != 1500 {
		t.Fatalf("quiz rating %v, want 1500", got)
	}
	if got != rating.DefaultQuizRating {
		t.Fatalf("quiz rating %v, want default %v", got, rating.DefaultQuizRating)
	}
	if _, err := database.ListQuizAttempts(rating.HumanID); err != nil {
		t.Fatal(err)
	}

	if err := database.RollbackQuiz(); err != nil {
		t.Fatal(err)
	}
	if _, err := database.QuizRating(rating.HumanID); err == nil {
		t.Fatal("quiz rating column survived rollback")
	}
	if _, err := database.ListQuizAttempts(rating.HumanID); err == nil {
		t.Fatal("quiz_attempt survived rollback")
	}
	human = quizHuman(t, database)
	if human.Rating != 1620.5 || human.Games != 7 {
		t.Fatalf("rollback changed the glicko row: %+v", human)
	}
	if err := database.RollbackQuiz(); err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	database = openQuizDB(t, path)
	defer database.Close()
	human = quizHuman(t, database)
	if human.Rating != 1620.5 || human.Games != 7 {
		t.Fatalf("second up changed the glicko row: %+v", human)
	}
	got, err = database.QuizRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	if got != rating.DefaultQuizRating {
		t.Fatalf("quiz rating %v after second up", got)
	}
}

func openQuizDB(t *testing.T, path string) *db.DB {
	t.Helper()
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return database
}

func quizHuman(t *testing.T, database *db.DB) *db.PlayerRating {
	t.Helper()
	human, err := database.GetRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	return human
}

func seedRatingRow(t *testing.T, path string) {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	_, err = sqlDB.Exec(`
CREATE TABLE rating (
  id TEXT PRIMARY KEY,
  kind TEXT NOT NULL,
  name TEXT NOT NULL,
  bot_level INTEGER NOT NULL DEFAULT 0,
  rating REAL NOT NULL,
  rd REAL NOT NULL,
  volatility REAL NOT NULL,
  games INTEGER NOT NULL DEFAULT 0,
  wins INTEGER NOT NULL DEFAULT 0,
  losses INTEGER NOT NULL DEFAULT 0,
  updated_at INTEGER NOT NULL
)`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sqlDB.Exec(`
INSERT INTO rating (id, kind, name, bot_level, rating, rd, volatility, games, wins, losses, updated_at)
VALUES ('human', 'human', 'You', 0, 1620.5, 210.25, 0.06, 7, 4, 3, 1700000100)`)
	if err != nil {
		t.Fatal(err)
	}
}
