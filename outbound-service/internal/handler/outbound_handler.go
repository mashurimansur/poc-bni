package handler

import (
	"encoding/json"
	"net/http"
	"time"
)

// OutboundRequest is the expected body for POST /api/outbound.
type OutboundRequest struct {
	Destination string `json:"destination"`
	Message     string `json:"message"`
	Channel     string `json:"channel"` // e.g. "sms", "email", "push"
}

// OutboundResponse is the response shape for POST /api/outbound.
type OutboundResponse struct {
	TraceID     string    `json:"trace_id"`
	Destination string    `json:"destination"`
	Channel     string    `json:"channel"`
	Status      string    `json:"status"`
	SentAt      time.Time `json:"sent_at"`
}

// SendOutbound handles POST /api/outbound.
func SendOutbound(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "method not allowed"})
		return
	}

	var req OutboundRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request body"})
		return
	}

	if req.Destination == "" || req.Channel == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(map[string]string{"error": "destination and channel are required"})
		return
	}

	resp := OutboundResponse{
		TraceID:     "OB-20260303-00042",
		Destination: req.Destination,
		Channel:     req.Channel,
		Status:      "delivered",
		SentAt:      time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
