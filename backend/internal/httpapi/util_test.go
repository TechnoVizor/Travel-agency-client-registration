package httpapi

import (
	"errors"
	"os"
	"testing"
)

// TestAvatarFilename covers bug 9 from the Sep 2026 audit: orphaned avatar
// files never got cleaned up because there was no way to recover the old
// on-disk filename from a stored avatar URL.
func TestAvatarFilename(t *testing.T) {
	os.Unsetenv("PUBLIC_API_URL")

	if got := avatarFilename(""); got != "" {
		t.Fatalf("empty avatarUrl: got %q, want \"\"", got)
	}
	if got := avatarFilename("https://example.com/not-ours.jpg"); got != "" {
		t.Fatalf("foreign URL: got %q, want \"\"", got)
	}
	want := "5-abc123.jpg"
	if got := avatarFilename("http://localhost:8080/uploads/avatars/" + want); got != want {
		t.Fatalf("own upload URL: got %q, want %q", got, want)
	}
}

func TestIsUniqueViolation(t *testing.T) {
	if isUniqueViolation(nil) {
		t.Fatal("nil error reported as a unique violation")
	}
	if isUniqueViolation(errors.New("connection refused")) {
		t.Fatal("unrelated error reported as a unique violation")
	}
	if !isUniqueViolation(errors.New(`ERROR: duplicate key value violates unique constraint "ux_bookings_client_tour_date" (SQLSTATE 23505)`)) {
		t.Fatal("real Postgres unique-violation error not detected")
	}
}
