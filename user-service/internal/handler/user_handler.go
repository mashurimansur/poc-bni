package handler

import (
	"encoding/json"
	"net/http"
	"time"
)

// UserResponse is the response shape for GET /api/user.
type UserResponse struct {
	UserID    int       `json:"user_id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	FullName  string    `json:"full_name"`
	IsTier    int       `json:"is_tier"`
	CreatedAt time.Time `json:"created_at"`
}

// GetUser handles GET /api/user.
func GetUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	// Parse query parameter is_tier
	tier := r.URL.Query().Get("is_tier")

	var resp UserResponse

	// Determine response based on is_tier parameter
	if tier == "2" {
		resp = UserResponse{
			UserID:    102,
			Username:  "deudiramadhan",
			Email:     "deudi@mail.com",
			FullName:  "Deudi Ramadhan",
			IsTier:    2,
			CreatedAt: time.Now().Add(-15 * 24 * time.Hour),
		}
	} else {
		// Default response for tier 1 or no tier specified
		resp = UserResponse{
			UserID:    101,
			Username:  "arifsetiawan",
			Email:     "arif@mail.com",
			FullName:  "Arif Setiawan",
			IsTier:    1,
			CreatedAt: time.Now().Add(-30 * 24 * time.Hour),
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

func RegisterUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	response := map[string]interface{}{
		"message": "succesfully register new user",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
