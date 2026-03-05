package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type PersonalizeAgeResponse struct {
	ID              int    `json:"id"`
	Title           string `json:"title"`
	Description     string `json:"description"`
	BackgroundColor string `json:"background_color"`
}

type PersonalizeLocationResponse struct {
	ID              int    `json:"id"`
	Title           string `json:"title"`
	Description     string `json:"description"`
	BackgroundColor string `json:"background_color"`
	Longitude       string `json:"longitude"`
	Latitude        string `json:"latitude"`
	City            string `json:"city"`
}

// GetPersonalizeByAge handles GET /api/personalize/age with age query param
func GetPersonalizeByAge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	ageStr := r.URL.Query().Get("age")
	if ageStr == "" {
		http.Error(w, `{"error":"age parameter is required"}`, http.StatusBadRequest)
		return
	}

	age, err := strconv.Atoi(ageStr)
	if err != nil {
		http.Error(w, `{"error":"invalid age parameter"}`, http.StatusBadRequest)
		return
	}

	var resp PersonalizeAgeResponse

	if age < 30 {
		resp = PersonalizeAgeResponse{
			ID:              1,
			Title:           "Polis under 30",
			Description:     "product polis untuk 30 tahun keabawah",
			BackgroundColor: "#00AA00",
		}
	} else {
		resp = PersonalizeAgeResponse{
			ID:              2,
			Title:           "Polis upper 30",
			Description:     "product polis untuk 30 tahun keatas",
			BackgroundColor: "#0066CC",
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// GetPersonalizeByLocation handles GET /api/personalize/location with long, lat, city query params
func GetPersonalizeByLocation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	long := r.URL.Query().Get("long")
	lat := r.URL.Query().Get("lat")
	city := r.URL.Query().Get("city")

	if long == "" || lat == "" || city == "" {
		http.Error(w, `{"error":"long, lat, and city parameters are required"}`, http.StatusBadRequest)
		return
	}

	// Determine background color based on city
	backgroundColor := "#FF9900" // default orange
	if strings.ToLower(city) == "bandung" {
		backgroundColor = "#0066CC" // blue
	}

	resp := PersonalizeLocationResponse{
		ID:              1,
		Title:           "Promo " + city,
		Description:     "ini sample promo untuk personalize berdasarkan lokasi " + city,
		BackgroundColor: backgroundColor,
		Longitude:       long,
		Latitude:        lat,
		City:            city,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
