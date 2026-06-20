package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"buildgram/db"
	"buildgram/models"
	"buildgram/utils"
)

type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

func Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorJSON(w, http.StatusBadRequest, "invalid request body", "VALIDATION_ERROR")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	if req.Username == "" || req.Email == "" || req.Password == "" {
		utils.ErrorJSON(w, http.StatusBadRequest, "username, email and password are required", "VALIDATION_ERROR")
		return
	}
	if len(req.Username) > 30 {
		utils.ErrorJSON(w, http.StatusBadRequest, "username must be 30 characters or less", "VALIDATION_ERROR")
		return
	}
	if len(req.Password) < 6 {
		utils.ErrorJSON(w, http.StatusBadRequest, "password must be at least 6 characters", "VALIDATION_ERROR")
		return
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}

	var user models.User
	err = db.Pool.QueryRow(context.Background(),
		`INSERT INTO users (username, email, password_hash)
		 VALUES ($1, $2, $3)
		 RETURNING id, username, email, bio, avatar_url, created_at`,
		req.Username, req.Email, hash,
	).Scan(&user.ID, &user.Username, &user.Email, &user.Bio, &user.AvatarURL, &user.CreatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "unique") {
			utils.ErrorJSON(w, http.StatusConflict, "username or email already taken", "VALIDATION_ERROR")
			return
		}
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}

	token, err := utils.GenerateToken(user.ID)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}

	utils.JSON(w, http.StatusCreated, authResponse{Token: token, User: user})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorJSON(w, http.StatusBadRequest, "invalid request body", "VALIDATION_ERROR")
		return
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	var user models.User
	var hash string
	err := db.Pool.QueryRow(context.Background(),
		`SELECT id, username, email, password_hash, bio, avatar_url, created_at
		 FROM users WHERE email=$1 AND deleted_at IS NULL`,
		req.Email,
	).Scan(&user.ID, &user.Username, &user.Email, &hash, &user.Bio, &user.AvatarURL, &user.CreatedAt)
	if err != nil {
		utils.ErrorJSON(w, http.StatusUnauthorized, "invalid email or password", "UNAUTHORIZED")
		return
	}

	if !utils.CheckPassword(hash, req.Password) {
		utils.ErrorJSON(w, http.StatusUnauthorized, "invalid email or password", "UNAUTHORIZED")
		return
	}

	token, err := utils.GenerateToken(user.ID)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}

	utils.JSON(w, http.StatusOK, authResponse{Token: token, User: user})
}
