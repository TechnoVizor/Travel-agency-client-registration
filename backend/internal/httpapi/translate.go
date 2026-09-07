package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Translation is done through MyMemory's free, key-less endpoint. It's a
// read aid for public review text, so the route needs no auth. Swap the
// endpoint (or the whole translateFn) if a paid provider is wired in later.
const (
	translateMaxLen  = 2000
	translateTimeout = 8 * time.Second
	myMemoryEndpoint = "https://api.mymemory.translated.net/get"
)

var langCodeRe = regexp.MustCompile(`^[a-z]{2,3}(-[a-z]{2,4})?$`)

type translateRequest struct {
	Text   string `json:"text"`
	Source string `json:"source"`
	Target string `json:"target"`
}

type translateResponse struct {
	Text     string `json:"text"`
	Source   string `json:"source"`
	Target   string `json:"target"`
	Provider string `json:"provider"`
}

func (s *Server) handleTranslate(w http.ResponseWriter, r *http.Request) {
	var req translateRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	req.Text = strings.TrimSpace(req.Text)
	req.Source = strings.ToLower(strings.TrimSpace(req.Source))
	req.Target = strings.ToLower(strings.TrimSpace(req.Target))

	if req.Text == "" || len(req.Text) > translateMaxLen {
		writeError(w, http.StatusUnprocessableEntity, "text must be between 1 and 2000 characters")
		return
	}
	if !langCodeRe.MatchString(req.Source) || !langCodeRe.MatchString(req.Target) {
		writeError(w, http.StatusUnprocessableEntity, "source and target must be language codes")
		return
	}
	if req.Source == req.Target {
		writeJSON(w, http.StatusOK, translateResponse{
			Text: req.Text, Source: req.Source, Target: req.Target, Provider: "none",
		})
		return
	}

	out, err := translateViaMyMemory(r.Context(), req.Text, req.Source, req.Target)
	if err != nil {
		writeError(w, http.StatusBadGateway, "translation service unavailable")
		return
	}
	writeJSON(w, http.StatusOK, translateResponse{
		Text: out, Source: req.Source, Target: req.Target, Provider: "MyMemory",
	})
}

func translateViaMyMemory(ctx context.Context, text, source, target string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, translateTimeout)
	defer cancel()

	q := url.Values{}
	q.Set("q", text)
	q.Set("langpair", source+"|"+target)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, myMemoryEndpoint+"?"+q.Encode(), nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("mymemory http %d", resp.StatusCode)
	}

	var body struct {
		ResponseData struct {
			TranslatedText string `json:"translatedText"`
		} `json:"responseData"`
		ResponseStatus json.Number `json:"responseStatus"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", err
	}
	if s := body.ResponseStatus.String(); s != "" && s != "200" {
		return "", fmt.Errorf("mymemory status %s", s)
	}
	out := strings.TrimSpace(body.ResponseData.TranslatedText)
	if out == "" {
		return "", fmt.Errorf("empty translation")
	}
	return out, nil
}
