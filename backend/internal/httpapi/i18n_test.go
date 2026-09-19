package httpapi

import "testing"

func TestStripEmDash(t *testing.T) {
	got := stripEmDash(map[string]any{
		"title": "Reykjavik — Northern Lights",
		"itinerary": []any{
			map[string]any{"note": "2020—2021 season — best viewed at night"},
		},
		"rating": 4.5,
	})

	m := got.(map[string]any)
	if m["title"] != "Reykjavik, Northern Lights" {
		t.Fatalf("title = %q", m["title"])
	}
	note := m["itinerary"].([]any)[0].(map[string]any)["note"]
	if note != "2020-2021 season, best viewed at night" {
		t.Fatalf("note = %q", note)
	}
	if m["rating"] != 4.5 {
		t.Fatalf("rating changed: %v", m["rating"])
	}
}
