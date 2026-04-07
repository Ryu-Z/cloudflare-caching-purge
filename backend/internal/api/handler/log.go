package handler

import (
	"net/http"
	"strconv"

	"cloudflare-caching-purge/backend/internal/auth"
	"cloudflare-caching-purge/backend/internal/service"
)

type LogHandler struct {
	logService *service.LogService
}

func NewLogHandler(logService *service.LogService) *LogHandler {
	return &LogHandler{logService: logService}
}

func (h *LogHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	user, ok := auth.SessionUserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "未获取到登录信息")
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 10
	}

	result, err := h.logService.List(r.Context(), user, page, pageSize)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "ok",
		Data:    result,
	})
}
