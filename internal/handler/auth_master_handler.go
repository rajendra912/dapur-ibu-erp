package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rajendra912/dapur-ibu-erp/internal/models"
	"github.com/rajendra912/dapur-ibu-erp/internal/repository"
	"github.com/rajendra912/dapur-ibu-erp/internal/service"
)

// AuthHandler menangani endpoint autentikasi dan manajemen pengguna.
type AuthHandler struct {
	svc *service.AuthService
}

// NewAuthHandler membuat instance AuthHandler baru.
func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// RegisterRoutes mendaftarkan endpoint auth & users ke router gorilla/mux.
func (h *AuthHandler) RegisterRoutes(r *mux.Router, guard Guard) {
	r.HandleFunc("/api/auth/register", h.Register).Methods("POST")
	r.HandleFunc("/api/register", h.Register).Methods("POST")
	r.HandleFunc("/api/auth/login", h.Login).Methods("POST")

	if guard == nil {
		r.HandleFunc("/api/users", h.GetUsers).Methods("GET")
		return
	}
	r.Handle("/api/users", guard("OWNER", "ADMIN")(http.HandlerFunc(h.GetUsers))).Methods("GET")
}

func authJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func authErr(w http.ResponseWriter, status int, msg string) {
	authJSON(w, status, map[string]string{"error": msg})
}

func authServiceErr(w http.ResponseWriter, err error) {
	var ve service.ValidationError
	switch {
	case errors.As(err, &ve):
		authErr(w, http.StatusBadRequest, ve.Message)
	case errors.Is(err, repository.ErrUsernameTaken):
		authErr(w, http.StatusConflict, err.Error())
	case errors.Is(err, service.ErrInvalidCredentials):
		authErr(w, http.StatusUnauthorized, err.Error())
	default:
		log.Printf("[auth] error internal: %v", err)
		authErr(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
	}
}

// Register menangani POST /api/auth/register dan alias POST /api/register.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var creds models.UserCredentials
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		authErr(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	user, err := h.svc.Register(creds)
	if err != nil {
		authServiceErr(w, err)
		return
	}

	authJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "User " + user.Username + " berhasil didaftarkan!",
		"user":    user,
	})
}

// Login menangani POST /api/auth/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		authErr(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	resp, err := h.svc.Login(req)
	if err != nil {
		authServiceErr(w, err)
		return
	}

	authJSON(w, http.StatusOK, resp)
}

// GetUsers menangani GET /api/users.
func (h *AuthHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.GetAllUsers()
	if err != nil {
		authServiceErr(w, err)
		return
	}

	authJSON(w, http.StatusOK, users)
}
