package handlers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

type URLRequest struct {
	URL       string `json:"url"`
	Operation string `json:"operation"`
}

type URLResponse struct {
	ProcessedURL string `json:"processed_url"`
}

// ProcessURL godoc
// @Summary      Process a URL for canonicalization or redirection
// @Description  Accepts a URL and operation type, then returns the processed result
// @Tags         url
// @Accept       json
// @Produce      json
// @Param        request  body      URLRequest  true  "URL processing input"
// @Success      200      {object}  URLResponse
// @Failure      400      {string}  string  "Invalid input"
// @Router       /process-url [post]
func ProcessURL(w http.ResponseWriter, r *http.Request) {
	var req URLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.URL) == "" || strings.TrimSpace(req.Operation) == "" {
		http.Error(w, "Missing url or operation", http.StatusBadRequest)
		return
	}	
	parsedURL, err := url.Parse(req.URL)
	if err != nil {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	switch strings.ToLower(req.Operation) {
	case "canonical":
		parsedURL.RawQuery = ""
		parsedURL.Path = strings.TrimSuffix(parsedURL.Path, "/")

	case "redirection":
		parsedURL.Scheme = "https"
		parsedURL.Host = "www.myfood.com"
		parsedURL.Path = strings.ToLower(strings.TrimSuffix(parsedURL.Path, "/"))

	case "all":
		parsedURL.Scheme = "https"
		parsedURL.Host = "www.myfood.com"
		parsedURL.RawQuery = ""
		parsedURL.Path = strings.ToLower(strings.TrimSuffix(parsedURL.Path, "/"))

	default:
		http.Error(w, "Invalid operation", http.StatusBadRequest)
		return
	}

	res := URLResponse{ProcessedURL: parsedURL.String()}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}
