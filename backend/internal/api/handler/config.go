package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"cloudflare-caching-purge/backend/internal/auth"
	"cloudflare-caching-purge/backend/internal/model"
	"cloudflare-caching-purge/backend/internal/repository"
	"cloudflare-caching-purge/backend/internal/service"
)

type ConfigHandler struct {
	configService *service.ConfigService
}

func NewConfigHandler(configService *service.ConfigService) *ConfigHandler {
	return &ConfigHandler{configService: configService}
}

func (h *ConfigHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	user, ok := auth.SessionUserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "未获取到登录信息")
		return
	}
	payload, err := h.configService.List(r.Context(), user)
	if err != nil {
		writeError(w, http.StatusForbidden, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "ok",
		Data:    payload,
	})
}

func (h *ConfigHandler) Save(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	user, ok := auth.SessionUserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "未获取到登录信息")
		return
	}
	var req model.PurgeConfig
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求体格式非法")
		return
	}
	if r.Method == http.MethodPut {
		id, err := parseIDFromPath(r.URL.Path, "/api/v1/configs/")
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		req.ID = id
	}
	saved, err := h.configService.Save(r.Context(), user, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "仅管理员") {
			status = http.StatusForbidden
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "ok",
		Data:    saved,
	})
}

func (h *ConfigHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	user, ok := auth.SessionUserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "未获取到登录信息")
		return
	}
	id, err := parseIDFromPath(r.URL.Path, "/api/v1/configs/")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.configService.Delete(r.Context(), user, id); err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "仅管理员") {
			status = http.StatusForbidden
		} else if err == repository.ErrPurgeConfigNotFound {
			status = http.StatusNotFound
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "deleted",
	})
}

type UserHandler struct {
	configService *service.ConfigService
}

func NewUserHandler(configService *service.ConfigService) *UserHandler {
	return &UserHandler{configService: configService}
}

func (h *UserHandler) Save(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	operator, ok := auth.SessionUserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "未获取到登录信息")
		return
	}
	var req model.User
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求体格式非法")
		return
	}
	if r.Method == http.MethodPut {
		id, err := parseIDFromPath(r.URL.Path, "/api/v1/users/")
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		req.ID = id
	}
	saved, err := h.configService.SaveUser(r.Context(), operator, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "仅管理员") {
			status = http.StatusForbidden
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "ok",
		Data:    saved,
	})
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	operator, ok := auth.SessionUserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "未获取到登录信息")
		return
	}
	id, err := parseIDFromPath(r.URL.Path, "/api/v1/users/")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.configService.DeleteUser(r.Context(), operator, id); err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "仅管理员") {
			status = http.StatusForbidden
		} else if err == repository.ErrUserNotFound {
			status = http.StatusNotFound
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "deleted",
	})
}

func parseIDFromPath(path, prefix string) (int64, error) {
	idValue := strings.TrimPrefix(path, prefix)
	idValue = strings.Trim(idValue, "/")
	if idValue == "" {
		return 0, errors.New("缺少资源 ID")
	}
	id, err := strconv.ParseInt(idValue, 10, 64)
	if err != nil {
		return 0, errors.New("资源 ID 非法")
	}
	return id, nil
}
