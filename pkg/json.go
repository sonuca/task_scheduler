package pkg

import (
	"encoding/json"
	"log"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		// После WriteHeader мы уже не сможем изменить статус; просто логируем.
		log.Printf("json encode error: %v", err)
	}
}
