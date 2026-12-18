package db_test

import (
	"testing"

	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/rating"
)

func TestQuizMigrationRoundTrip(t *testing.T) {
	database := db.OpenTest(t)
	if err := database.SetRating(rating.HumanID, 1620.5, 210.25, 0.06, false); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL().Exec(`UPDATE rating SET games=7, wins=4, losses=3, updated_at=1700000100 WHERE id='human'`); err != nil {
		t.Fatal(err)
	}

	human := quizHuman(t, database)
	if human.Rating != 1620.5 || human.Games != 7 {
		t.Fatalf("glicko row: %+v", human)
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
	url := database.URL()
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	database, err = db.Open(url)
	if err != nil {
		t.Fatal(err)
	}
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

func quizHuman(t *testing.T, database *db.DB) *db.PlayerRating {
	t.Helper()
	human, err := database.GetRating(rating.HumanID)
	if err != nil {
		t.Fatal(err)
	}
	return human
}
