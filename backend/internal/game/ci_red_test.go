package game

import "testing"

// Throwaway failure used to prove the backend CI job goes red. Reverted
// in the follow-up commit.
func TestDeliberateCIFailure(t *testing.T) {
	t.Fatal("deliberate failure to prove the backend CI job goes red")
}
