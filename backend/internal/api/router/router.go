package router

import (
	"net/http"

	"cloudflare-caching-purge/backend/internal/api/handler"
	"cloudflare-caching-purge/backend/internal/api/middleware"
	"cloudflare-caching-purge/backend/internal/service"
)

type Handlers struct {
	Auth   *handler.AuthHandler
	Domain *handler.DomainHandler
	Purge  *handler.PurgeHandler
	Log    *handler.LogHandler
	Config *handler.ConfigHandler
	User   *handler.UserHandler
}

func New(authService *service.AuthService, handlers Handlers, middlewares ...func(http.Handler) http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handler.Health)
	mux.HandleFunc("/api/v1/auth/login", handlers.Auth.Login)
	mux.Handle("/api/v1/auth/me", middleware.Auth(authService)(http.HandlerFunc(handlers.Auth.Me)))
	mux.Handle("/api/v1/domains", middleware.Auth(authService)(http.HandlerFunc(handlers.Domain.List)))
	mux.Handle("/api/v1/purge", middleware.Auth(authService)(http.HandlerFunc(handlers.Purge.Execute)))
	mux.Handle("/api/v1/logs", middleware.Auth(authService)(http.HandlerFunc(handlers.Log.List)))
	mux.Handle("/api/v1/configs", middleware.Auth(authService)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.Config.List(w, r)
		case http.MethodPost:
			handlers.Config.Save(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))
	mux.Handle("/api/v1/configs/", middleware.Auth(authService)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPut:
			handlers.Config.Save(w, r)
		case http.MethodDelete:
			handlers.Config.Delete(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))
	mux.Handle("/api/v1/users", middleware.Auth(authService)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handlers.User.Save(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))
	mux.Handle("/api/v1/users/", middleware.Auth(authService)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPut:
			handlers.User.Save(w, r)
		case http.MethodDelete:
			handlers.User.Delete(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	var final http.Handler = mux
	for i := len(middlewares) - 1; i >= 0; i-- {
		final = middlewares[i](final)
	}
	return final
}
