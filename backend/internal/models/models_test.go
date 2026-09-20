package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestClientJSONGoogleLinked(t *testing.T) {
	sub := "google-sub-123"

	linked, err := json.Marshal(Client{ID: 1, Email: "a@example.com", GoogleSub: &sub})
	if err != nil {
		t.Fatalf("marshal linked client: %v", err)
	}
	if !strings.Contains(string(linked), `"googleLinked":true`) {
		t.Errorf("linked client JSON is missing googleLinked:true: %s", linked)
	}
	if strings.Contains(string(linked), sub) {
		t.Errorf("google sub leaked into the JSON: %s", linked)
	}

	unlinked, err := json.Marshal(Client{ID: 2, Email: "b@example.com"})
	if err != nil {
		t.Fatalf("marshal unlinked client: %v", err)
	}
	if !strings.Contains(string(unlinked), `"googleLinked":false`) {
		t.Errorf("unlinked client JSON is missing googleLinked:false: %s", unlinked)
	}
	// The embedded struct's own fields must still be serialized.
	if !strings.Contains(string(unlinked), `"email":"b@example.com"`) {
		t.Errorf("unlinked client JSON lost its regular fields: %s", unlinked)
	}
}
