package httpapi

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// avatarUploadBody builds a minimal valid multipart request carrying a
// one-pixel PNG under the "avatar" field name, matching what
// handleUploadAvatar expects from a real browser upload.
func avatarUploadBody(t *testing.T) (body *bytes.Buffer, contentType string) {
	t.Helper()
	// Smallest possible valid PNG (a transparent 1x1) - just needs to pass
	// http.DetectContentType as "image/png", the actual pixels don't matter.
	onePixelPNG := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00,
		0x0a, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49,
		0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
	}

	buf := &bytes.Buffer{}
	mw := multipart.NewWriter(buf)
	part, err := mw.CreateFormFile("avatar", "avatar.png")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(onePixelPNG); err != nil {
		t.Fatalf("write avatar bytes: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	return buf, mw.FormDataContentType()
}

// TestHandleUploadAvatar_RateLimit covers #21: this endpoint had no
// throttling at all before - an unlimited loop of 5MB uploads is a cheap
// disk-fill vector against one account.
func TestHandleUploadAvatar_RateLimit(t *testing.T) {
	s, tx := newTestServer(t)
	client := createTestClient(t, tx, "avatarlimit@example.com", testPassword)
	token := tokenFor(t, s, client)
	t.Cleanup(func() { os.RemoveAll(avatarDir) })

	upload := func() *httptest.ResponseRecorder {
		body, contentType := avatarUploadBody(t)
		req := httptest.NewRequest(http.MethodPost, "/me/avatar", body)
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		s.requireAuth(http.HandlerFunc(s.handleUploadAvatar)).ServeHTTP(rec, req)
		return rec
	}

	first := upload()
	if first.Code != http.StatusOK {
		t.Fatalf("first upload: got %d, want %d (body: %s)", first.Code, http.StatusOK, first.Body.String())
	}

	second := upload()
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second upload within cooldown: got %d, want %d (body: %s)", second.Code, http.StatusTooManyRequests, second.Body.String())
	}
}
