package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/christer/go-mongo-app/database"
	"github.com/christer/go-mongo-app/middleware"
	"github.com/christer/go-mongo-app/models"
	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type PostHandler struct {
	DB *mongo.Database
}

func NewPostHandler(db *mongo.Database) *PostHandler {
	return &PostHandler{DB: db}
}

func (ph *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req models.CreatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	authorID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}

	post := &models.Post{
		Title:    req.Title,
		Content:  req.Content,
		AuthorID: authorID,
	}

	createdPost, err := database.CreatePost(ph.DB, post)
	if err != nil {
		http.Error(w, "error creating post", http.StatusInternalServerError)
		return
	}

	response := models.PostResponse{
		ID:        createdPost.ID.Hex(),
		Title:     createdPost.Title,
		Content:   createdPost.Content,
		AuthorID:  createdPost.AuthorID.Hex(),
		CreatedAt: createdPost.CreatedAt,
		UpdatedAt: createdPost.UpdatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (ph *PostHandler) GetAllPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := database.GetAllPosts(ph.DB, 100, 0)
	if err != nil {
		http.Error(w, "error fetching posts", http.StatusInternalServerError)
		return
	}

	if posts == nil {
		posts = []models.Post{}
	}

	var responses []models.PostResponse
	for _, post := range posts {
		responses = append(responses, models.PostResponse{
			ID:        post.ID.Hex(),
			Title:     post.Title,
			Content:   post.Content,
			AuthorID:  post.AuthorID.Hex(),
			CreatedAt: post.CreatedAt,
			UpdatedAt: post.UpdatedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responses)
}

func (ph *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	postID := chi.URLParam(r, "id")
	postObjectID, err := primitive.ObjectIDFromHex(postID)
	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}

	post, err := database.GetPostByID(ph.DB, postObjectID)
	if err != nil {
		http.Error(w, "error fetching post", http.StatusInternalServerError)
		return
	}

	if post == nil {
		http.Error(w, "post not found", http.StatusNotFound)
		return
	}

	response := models.PostResponse{
		ID:        post.ID.Hex(),
		Title:     post.Title,
		Content:   post.Content,
		AuthorID:  post.AuthorID.Hex(),
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (ph *PostHandler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	postID := chi.URLParam(r, "id")
	postObjectID, err := primitive.ObjectIDFromHex(postID)
	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}

	post, err := database.GetPostByID(ph.DB, postObjectID)
	if err != nil {
		http.Error(w, "error fetching post", http.StatusInternalServerError)
		return
	}

	if post == nil {
		http.Error(w, "post not found", http.StatusNotFound)
		return
	}

	if post.AuthorID.Hex() != userID {
		http.Error(w, "you can only edit your own posts", http.StatusForbidden)
		return
	}

	var req models.UpdatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	updatedPost, err := database.UpdatePost(ph.DB, postObjectID, &req)
	if err != nil {
		http.Error(w, "error updating post", http.StatusInternalServerError)
		return
	}

	response := models.PostResponse{
		ID:        updatedPost.ID.Hex(),
		Title:     updatedPost.Title,
		Content:   updatedPost.Content,
		AuthorID:  updatedPost.AuthorID.Hex(),
		CreatedAt: updatedPost.CreatedAt,
		UpdatedAt: updatedPost.UpdatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (ph *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	postID := chi.URLParam(r, "id")
	postObjectID, err := primitive.ObjectIDFromHex(postID)
	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}

	post, err := database.GetPostByID(ph.DB, postObjectID)
	if err != nil {
		http.Error(w, "error fetching post", http.StatusInternalServerError)
		return
	}

	if post == nil {
		http.Error(w, "post not found", http.StatusNotFound)
		return
	}

	if post.AuthorID.Hex() != userID {
		http.Error(w, "you can only delete your own posts", http.StatusForbidden)
		return
	}

	err = database.DeletePost(ph.DB, postObjectID)
	if err != nil {
		http.Error(w, "error deleting post", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
