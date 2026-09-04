package auth

import "testing"

func TestIssueAndParse(t *testing.T) {
	iss := NewIssuer("test-secret")

	tok, err := iss.Issue(42)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	id, err := iss.Parse(tok)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if id != 42 {
		t.Fatalf("got client id %d, want 42", id)
	}

	if _, err := iss.Parse("not-a-token"); err == nil {
		t.Fatal("Parse accepted a malformed token")
	}

	other := NewIssuer("different-secret")
	if _, err := other.Parse(tok); err == nil {
		t.Fatal("Parse accepted a token signed with a different secret")
	}
}
