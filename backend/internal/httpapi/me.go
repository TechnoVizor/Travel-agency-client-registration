package httpapi

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/technovizor/travel-agency/internal/auth"
	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
)

const avatarDir = "./uploads/avatars"

// #21 audit additions: neither of these had any throttling before.
//
// avatarUploadCooldown caps how often one account can push a new avatar -
// each upload writes up to 5MB to disk and deletes the previous file, so an
// unthrottled loop is a cheap disk-fill / IO-noise vector.
//
// passwordAttemptCooldown gates only a *wrong* current-password guess. A
// stolen-but-valid token (XSS, a logged Authorization header, ...) doesn't
// hand over the account password too, and unlimited free guesses here let
// it be brute-forced from that token alone. Gating only the failure path
// (not every call) means a legitimate change - wrong password once, then
// right - is never blocked by it.
const (
	avatarUploadCooldown    = 3 * time.Second
	passwordAttemptCooldown = 3 * time.Second
)

var (
	avatarUploadLimiter    = &perIPLimiter{last: make(map[string]time.Time)}
	passwordAttemptLimiter = &perIPLimiter{last: make(map[string]time.Time)}
)

// avatarExtByType is keyed by the value http.DetectContentType returns, so the
// accepted set and the on-disk extension are defined in one place.
var avatarExtByType = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

func publicAPIURL() string {
	if v := os.Getenv("PUBLIC_API_URL"); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "http://localhost:8080"
}

// avatarFilename extracts the on-disk filename from a stored avatar URL, or
// "" if url is empty or isn't one of our own uploads (nothing to clean up).
func avatarFilename(url string) string {
	prefix := publicAPIURL() + "/uploads/avatars/"
	if url == "" || !strings.HasPrefix(url, prefix) {
		return ""
	}
	return strings.TrimPrefix(url, prefix)
}

// deleteAvatarFile removes the on-disk file behind a stored avatar URL, if
// any. Called after a client's avatar_url has moved on to something else
// (new upload or reset), so the old file doesn't linger in avatarDir forever.
func deleteAvatarFile(url string) {
	name := avatarFilename(url)
	if name == "" {
		return
	}
	if err := os.Remove(filepath.Join(avatarDir, name)); err != nil && !os.IsNotExist(err) {
		log.Printf("orphan avatar %s: %v", name, err)
	}
}

// handleUploadAvatar accepts a multipart "avatar" file, saves it, and points
// the client's AvatarURL at it.
func (s *Server) handleUploadAvatar(w http.ResponseWriter, r *http.Request) {
	id, ok := clientIDFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !avatarUploadLimiter.allow(clientRateLimitKey(id), avatarUploadCooldown) {
		writeError(w, http.StatusTooManyRequests, "please wait a moment before uploading another photo")
		return
	}

	if err := r.ParseMultipartForm(5 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "file too large (max 5MB)")
		return
	}
	file, _, err := r.FormFile("avatar")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing \"avatar\" file")
		return
	}
	defer file.Close()

	// Sniff the type from the file bytes. The multipart Content-Type header and
	// the client filename are both attacker-controlled; a mislabelled .svg/.html
	// served back from /uploads/ would be a stored-XSS vector.
	head := make([]byte, 512)
	n, _ := io.ReadFull(file, head)
	ext, ok := avatarExtByType[http.DetectContentType(head[:n])]
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "unsupported image type")
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		writeError(w, http.StatusInternalServerError, "could not store avatar")
		return
	}

	if err := os.MkdirAll(avatarDir, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, "could not store avatar")
		return
	}
	filename := fmt.Sprintf("%d-%s%s", id, randomToken(), ext)
	dst, err := os.Create(filepath.Join(avatarDir, filename))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not store avatar")
		return
	}
	defer dst.Close()
	if _, err := io.Copy(dst, file); err != nil {
		writeError(w, http.StatusInternalServerError, "could not store avatar")
		return
	}

	var client models.Client
	if err := s.db.Select("avatar_url").First(&client, id).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not update profile")
		return
	}

	url := publicAPIURL() + "/uploads/avatars/" + filename
	if err := s.db.Model(&models.Client{}).Where("id = ?", id).Update("avatar_url", url).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not update profile")
		return
	}
	deleteAvatarFile(client.AvatarURL)
	writeJSON(w, http.StatusOK, map[string]string{"avatarUrl": url})
}

// handleResetAvatar clears the client's avatar back to the default.
func (s *Server) handleResetAvatar(w http.ResponseWriter, r *http.Request) {
	id, ok := clientIDFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	var client models.Client
	if err := s.db.Select("avatar_url").First(&client, id).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not update profile")
		return
	}
	if err := s.db.Model(&models.Client{}).Where("id = ?", id).Update("avatar_url", "").Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not update profile")
		return
	}
	deleteAvatarFile(client.AvatarURL)
	writeJSON(w, http.StatusOK, map[string]string{"avatarUrl": ""})
}

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	id, ok := clientIDFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	var req changePasswordRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if len(req.NewPassword) < 8 || len(req.NewPassword) > 72 {
		writeError(w, http.StatusUnprocessableEntity, "new password must be between 8 and 72 characters")
		return
	}

	var client models.Client
	if err := s.db.First(&client, id).Error; err != nil {
		writeError(w, http.StatusNotFound, "client not found")
		return
	}
	if !auth.CheckPassword(client.PasswordHash, req.CurrentPassword) {
		if !passwordAttemptLimiter.allow(clientRateLimitKey(id), passwordAttemptCooldown) {
			writeError(w, http.StatusTooManyRequests, "too many attempts - please wait a moment and try again")
			return
		}
		writeError(w, http.StatusUnauthorized, "current password is incorrect")
		return
	}

	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not hash password")
		return
	}
	// Bumping token_version invalidates every token issued before this
	// change, including the one this very request came in on - a leaked
	// old password no longer implies a leaked, still-valid session. Re-issue
	// a fresh token in the response so the caller isn't logged out by the
	// password change it just asked for.
	if err := s.db.Model(&client).Updates(map[string]any{
		"password_hash": hash,
		"token_version": gorm.Expr("token_version + 1"),
	}).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not update password")
		return
	}
	client.TokenVersion++
	token, err := s.tokens.Issue(client.ID, client.TokenVersion)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "token": token})
}

// handleLogoutAll invalidates every token issued for this client, including
// the one used to call this endpoint, by bumping token_version. There's no
// per-device session list - this is the blunt "sign out everywhere" a client
// reaches for if they suspect a token leaked (shared device, stolen phone).
func (s *Server) handleLogoutAll(w http.ResponseWriter, r *http.Request) {
	id, ok := clientIDFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if err := s.db.Model(&models.Client{}).Where("id = ?", id).
		UpdateColumn("token_version", gorm.Expr("token_version + 1")).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not sign out")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleListWishlist(w http.ResponseWriter, r *http.Request) {
	id, ok := clientIDFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	var items []models.WishlistItem
	if err := s.db.Preload("Tour").Where("client_id = ?", id).Order("created_at DESC").Find(&items).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load wishlist")
		return
	}
	locale := resolveLocale(r)
	code, rate := s.currencyOf(r)
	out := make([]map[string]any, len(items))
	for i, it := range items {
		out[i] = withLocalizedTour(it, it.Tour, locale)
		nestedTourPriceInto(out[i], code, rate)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleAddWishlistItem(w http.ResponseWriter, r *http.Request) {
	id, ok := clientIDFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	tourID, err := strconv.ParseUint(chi.URLParam(r, "tourID"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tour id")
		return
	}
	item := models.WishlistItem{ClientID: id, TourID: uint(tourID)}
	if err := s.db.Create(&item).Error; err != nil && !isUniqueViolation(err) {
		writeError(w, http.StatusInternalServerError, "could not save to wishlist")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}

func (s *Server) handleRemoveWishlistItem(w http.ResponseWriter, r *http.Request) {
	id, ok := clientIDFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	tourID, err := strconv.ParseUint(chi.URLParam(r, "tourID"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tour id")
		return
	}
	if err := s.db.Where("client_id = ? AND tour_id = ?", id, tourID).Delete(&models.WishlistItem{}).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not remove from wishlist")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleListTrips(w http.ResponseWriter, r *http.Request) {
	id, ok := clientIDFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	var trips []models.TripHistoryEntry
	if err := s.db.Preload("Tour").Where("client_id = ?", id).Order("visited_on DESC").Find(&trips).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load trip history")
		return
	}
	locale := resolveLocale(r)
	code, rate := s.currencyOf(r)
	out := make([]map[string]any, len(trips))
	for i, t := range trips {
		out[i] = withLocalizedTour(t, t.Tour, locale)
		nestedTourPriceInto(out[i], code, rate)
	}
	writeJSON(w, http.StatusOK, out)
}
