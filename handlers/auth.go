package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/christer/go-mongo-app/database"
	"github.com/christer/go-mongo-app/models"
	"github.com/christer/go-mongo-app/utils"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuthHandler struct {
	DB        *mongo.Database
	JWTSecret string
}

func NewAuthHandler(db *mongo.Database, jwtSecret string) *AuthHandler {
	return &AuthHandler{DB: db, JWTSecret: jwtSecret}
}

func (ah *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	existingUser, err := database.FindUserByEmail(ah.DB, req.Email)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	if existingUser != nil {
		http.Error(w, "user with this email already exists", http.StatusConflict)
		return
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		http.Error(w, "error hashing password", http.StatusInternalServerError)
		return
	}

	user := &models.User{
		Email:    req.Email,
		Username: req.Username,
		Password: hashedPassword,
	}

	createdUser, err := database.CreateUser(ah.DB, user)
	if err != nil {
		http.Error(w, "error creating user", http.StatusInternalServerError)
		return
	}

	token, err := utils.GenerateToken(createdUser.ID, createdUser.Email, createdUser.Username, ah.JWTSecret)
	if err != nil {
		http.Error(w, "error generating token", http.StatusInternalServerError)
		return
	}

	response := models.AuthResponse{
		Token: token,
	}
	response.User.ID = createdUser.ID.Hex()
	response.User.Email = createdUser.Email
	response.User.Username = createdUser.Username

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (ah *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := database.FindUserByEmail(ah.DB, req.Email)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	if user == nil || !utils.ComparePasswords(user.Password, req.Password) {
		http.Error(w, "invalid email or password", http.StatusUnauthorized)
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Email, user.Username, ah.JWTSecret)
	if err != nil {
		http.Error(w, "error generating token", http.StatusInternalServerError)
		return
	}

	response := models.AuthResponse{
		Token: token,
	}
	response.User.ID = user.ID.Hex()
	response.User.Email = user.Email
	response.User.Username = user.Username

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
