package httpx

import (
	"encoding/json"
	"net/http"
)

func WriteJSON[R any](w http.ResponseWriter, status int, r R) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(r)
}

func WriteStatus(w http.ResponseWriter, status int) {
	w.WriteHeader(status)
}
