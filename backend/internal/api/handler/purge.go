package handler

import (
	"encoding/json"
	"net/http"

	"cloudflare-caching-purge/backend/internal/auth"
	"cloudflare-caching-purge/backend/internal/service"
)

type PurgeHandler struct {
	purgeService *service.PurgeService
}

func NewPurgeHandler(purgeService *service.PurgeService) *PurgeHandler {
	return &PurgeHandler{purgeService: purgeService}
}

func (h *PurgeHandler) Execute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		Domain   string `json:"domain"`
		RuleName string `json:"ruleName"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求体格式非法")
		return
	}
	user, ok := auth.SessionUserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "未获取到登录信息")
		return
	}

	result, err := h.purgeService.Execute(r.Context(), user, req.Domain, req.RuleName)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "purge success",
		Data:    result,
	})
}
