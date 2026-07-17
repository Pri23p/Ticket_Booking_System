package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"ticket-system/middleware"
	"ticket-system/models"
	"ticket-system/repository"

	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	userRepo repository.UserRepository
	logger   *slog.Logger
}

func NewAuthHandler(userRepo repository.UserRepository, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{
		userRepo: userRepo,
		logger:   logger,
	}
}

// WriteJSONError helper to output JSON errors
func WriteJSONError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("Failed to decode registration request", slog.Any("error", err))
		WriteJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Password = strings.TrimSpace(req.Password)

	if req.Username == "" || req.Password == "" {
		h.logger.Warn("Registration request missing required fields")
		WriteJSONError(w, http.StatusBadRequest, "username and password are required")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		h.logger.Error("Failed to hash password during registration", slog.Any("error", err))
		WriteJSONError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}

	user := &models.User{
		Username:     req.Username,
		PasswordHash: string(hashedPassword),
	}

	if err := h.userRepo.Create(r.Context(), user); err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			h.logger.Warn("Registration attempt for already existing user", slog.String("username", req.Username))
			WriteJSONError(w, http.StatusConflict, "username already exists")
			return
		}
		h.logger.Error("Failed to persist new user", slog.Any("error", err))
		WriteJSONError(w, http.StatusInternalServerError, "failed to register user")
		return
	}

	h.logger.Info("User registered successfully", slog.String("username", user.Username), slog.Int64("user_id", user.ID))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "user registered successfully",
		"user":    user,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("Failed to decode login request", slog.Any("error", err))
		WriteJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Password = strings.TrimSpace(req.Password)

	if req.Username == "" || req.Password == "" {
		h.logger.Warn("Login request missing required fields")
		WriteJSONError(w, http.StatusBadRequest, "username and password are required")
		return
	}

	user, err := h.userRepo.GetByUsername(r.Context(), req.Username)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			h.logger.Warn("Failed login: user not found", slog.String("username", req.Username))
			WriteJSONError(w, http.StatusUnauthorized, "invalid username or password")
			return
		}
		h.logger.Error("Database error during login user fetch", slog.Any("error", err))
		WriteJSONError(w, http.StatusInternalServerError, "failed to retrieve user")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		h.logger.Warn("Failed login: incorrect password", slog.String("username", req.Username))
		WriteJSONError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	token, err := middleware.GenerateToken(user.ID, user.Username)
	if err != nil {
		h.logger.Error("Failed to generate login JWT", slog.Any("error", err))
		WriteJSONError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	h.logger.Info("User logged in successfully", slog.String("username", user.Username), slog.Int64("user_id", user.ID))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(models.LoginResponse{Token: token})
}
