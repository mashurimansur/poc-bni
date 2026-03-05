package handler

import (
	"encoding/json"
	"net/http"
	"time"
)

// BannerResponse is the response shape for GET /api/banner.
type BannerResponse struct {
	BannerID    int       `json:"banner_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	ImageURL    string    `json:"image_url"`
	ActiveUntil time.Time `json:"active_until"`
}

// GetBanner handles GET /api/banner.
func GetBanner(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	resp := BannerResponse{
		BannerID:    1,
		Title:       "Welcome to BNI POC",
		Description: "Special promo for new customers — open an account today!",
		ImageURL:    "https://assets.poc-bni.io/banners/welcome.png",
		ActiveUntil: time.Now().Add(72 * time.Hour),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
