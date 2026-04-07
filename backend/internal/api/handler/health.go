package handler

import "net/http"

func Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "ok",
		Data: map[string]string{
			"status": "healthy",
		},
	})
}
