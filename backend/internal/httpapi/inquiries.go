package httpapi

import (
	"net/http"
	"strings"

	"github.com/technovizor/travel-agency/internal/models"
)

type inquiryRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
	TourID  *uint  `json:"tourId"`
}

func (s *Server) handleCreateInquiry(w http.ResponseWriter, r *http.Request) {
	var req inquiryRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Message = strings.TrimSpace(req.Message)

	if req.Name == "" || !strings.Contains(req.Email, "@") || req.Message == "" {
		writeError(w, http.StatusUnprocessableEntity, "name, a valid email and a message are required")
		return
	}

	inquiry := models.Inquiry{
		Name:    req.Name,
		Email:   req.Email,
		Message: req.Message,
		TourID:  req.TourID,
	}
	if err := s.db.Create(&inquiry).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not save your message")
		return
	}
	writeJSON(w, http.StatusCreated, inquiry)
}
