package auth

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/muhinfa/link-shortener/configs"
	"github.com/muhinfa/link-shortener/pkg/req"
	"github.com/muhinfa/link-shortener/pkg/res"
)

type authHandlerDeps struct {
	*configs.AuthConfig
	AuthService
}

func NewAuthHandlerDeps(conf *configs.Config, authService AuthService) authHandlerDeps {
	return authHandlerDeps{
		AuthConfig:  &conf.Auth,
		AuthService: authService,
	}
}

type authHandler struct {
	*configs.AuthConfig
	*AuthService
}

func NewAuthHandler(r *http.ServeMux, deps authHandlerDeps) {
	handler := &authHandler{
		AuthConfig:  deps.AuthConfig,
		AuthService: &deps.AuthService,
	}
	r.HandleFunc("POST /auth/login", handler.login())
	r.HandleFunc("POST /auth/register", handler.register())
}

func (h *authHandler) login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := req.HandleBody[LoginRequest](&w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		token, err := h.Login(body.Email, body.Password)
		if err != nil {
			switch {
			case errors.Is(err, errors.New(ErrGenerateToken)):
				http.Error(w, "internal server error", http.StatusInternalServerError)
			default:
				http.Error(w, err.Error(), http.StatusUnauthorized)
			}
			return
		}
		resp := LoginResponse{
			Token: token,
		}
		res.JSON(w, http.StatusAccepted, resp)
	}
}

func (h *authHandler) register() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("register")
		body, err := req.HandleBody[RegisterRequest](&w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		token, err := h.AuthService.Register(body.Email, body.Password, body.Name)
		if err != nil {
			switch {
			case errors.Is(err, errors.New(ErrGenerateToken)):
				http.Error(w, "internal server error", http.StatusInternalServerError)
			default:
				http.Error(w, err.Error(), http.StatusUnauthorized)
			}
			return
		}

		resp := RegisterResponse{
			Token: token,
		}
		res.JSON(w, http.StatusAccepted, resp)
	}
}
