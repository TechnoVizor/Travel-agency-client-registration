package pdf

import (
	"bytes"
	"context"
	"testing"
)

func TestRender(t *testing.T) {
	b, err := Render(context.Background(), Postcard{
		Title:     "Agafay Desert Sunset Tour",
		Country:   "Morocco",
		Days:      1,
		PhotoURLs: nil, // no network in unit tests -> photo band skipped
		TourURL:   "https://farhaven.example/tours/agafay-desert-sunset-tour-182237p1",
	})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !bytes.HasPrefix(b, []byte("%PDF-")) {
		t.Fatalf("not a PDF: %q", b[:min(8, len(b))])
	}
	if len(b) < 2000 {
		t.Fatalf("PDF suspiciously small: %d bytes", len(b))
	}
}

func TestRenderSkipsUnreachablePhoto(t *testing.T) {
	// A photo URL that can't be fetched must be dropped, not fail the render.
	_, err := Render(context.Background(), Postcard{
		Title:     "x",
		Country:   "y",
		Days:      2,
		PhotoURLs: []string{"http://127.0.0.1:1/nope.jpg"},
		TourURL:   "https://farhaven.example/tours/x",
	})
	if err != nil {
		t.Fatalf("unreachable photo should be skipped: %v", err)
	}
}
