package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"buildgram/db"
	"buildgram/middleware"
	"buildgram/models"
	"buildgram/utils"
)

func CreatePost(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		utils.ErrorJSON(w, http.StatusBadRequest, "invalid form data", "VALIDATION_ERROR")
		return
	}

	content := r.FormValue("content")
	if content == "" {
		utils.ErrorJSON(w, http.StatusBadRequest, "content is required", "VALIDATION_ERROR")
		return
	}
	if len([]rune(content)) > 500 {
		utils.ErrorJSON(w, http.StatusBadRequest, "content must be 500 characters or less", "VALIDATION_ERROR")
		return
	}

	imageURL := ""
	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		url, err := utils.SaveUpload(file, header)
		if err != nil {
			utils.ErrorJSON(w, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
			return
		}
		imageURL = url
	}

	var post models.Post
	err = db.Pool.QueryRow(context.Background(),
		`INSERT INTO posts (user_id, content, image_url)
		 VALUES ($1, $2, $3)
		 RETURNING id, user_id, content, image_url, created_at`,
		userID, content, imageURL,
	).Scan(&post.ID, &post.UserID, &post.Content, &post.ImageURL, &post.CreatedAt)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}

	// Initialize post_stats row
	db.Pool.Exec(context.Background(),
		`INSERT INTO post_stats (post_id) VALUES ($1) ON CONFLICT DO NOTHING`, post.ID)

	// Fan-out to followers' feeds in background
	go fanOutPost(post.ID, userID)

	utils.JSON(w, http.StatusCreated, post)
}

func fanOutPost(postID, authorID string) {
	rows, err := db.Pool.Query(context.Background(),
		`SELECT follower_id FROM follows WHERE following_id=$1`, authorID)
	if err != nil {
		return
	}
	defer rows.Close()

	var followerIDs []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			followerIDs = append(followerIDs, id)
		}
	}
	// Include author's own feed
	followerIDs = append(followerIDs, authorID)

	for _, fid := range followerIDs {
		db.Pool.Exec(context.Background(),
			`INSERT INTO feed (user_id, post_id) VALUES ($1, $2)
			 ON CONFLICT DO NOTHING`, fid, postID)
	}
}

func GetPost(w http.ResponseWriter, r *http.Request) {
	postID := chi.URLParam(r, "id")
	userID := middleware.GetUserID(r)

	var p models.PostWithDetails
	err := db.Pool.QueryRow(context.Background(),
		`SELECT p.id, p.user_id, p.content, p.image_url, p.created_at,
		        u.id, u.username, u.avatar_url,
		        COALESCE(ps.like_count,0), COALESCE(ps.comment_count,0),
		        EXISTS(SELECT 1 FROM likes WHERE user_id=$2 AND post_id=p.id)
		 FROM posts p
		 JOIN users u ON u.id = p.user_id
		 LEFT JOIN post_stats ps ON ps.post_id = p.id
		 WHERE p.id=$1 AND p.deleted_at IS NULL`,
		postID, userID,
	).Scan(
		&p.ID, &p.UserID, &p.Content, &p.ImageURL, &p.CreatedAt,
		&p.Author.ID, &p.Author.Username, &p.Author.AvatarURL,
		&p.LikeCount, &p.CommentCount, &p.LikedByMe,
	)
	if err != nil {
		utils.ErrorJSON(w, http.StatusNotFound, "post not found", "NOT_FOUND")
		return
	}

	// Fetch comments
	rows, err := db.Pool.Query(context.Background(),
		`SELECT c.id, c.user_id, c.post_id, c.content, c.created_at,
		        u.id, u.username, u.avatar_url
		 FROM comments c
		 JOIN users u ON u.id = c.user_id
		 WHERE c.post_id=$1
		 ORDER BY c.created_at ASC`,
		postID,
	)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var c models.Comment
		rows.Scan(&c.ID, &c.UserID, &c.PostID, &c.Content, &c.CreatedAt,
			&c.Author.ID, &c.Author.Username, &c.Author.AvatarURL)
		comments = append(comments, c)
	}

	utils.JSON(w, http.StatusOK, map[string]any{
		"post":     p,
		"comments": comments,
	})
}

func DeletePost(w http.ResponseWriter, r *http.Request) {
	postID := chi.URLParam(r, "id")
	userID := middleware.GetUserID(r)

	result, err := db.Pool.Exec(context.Background(),
		`UPDATE posts SET deleted_at=NOW() WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL`,
		postID, userID,
	)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}
	if result.RowsAffected() == 0 {
		utils.ErrorJSON(w, http.StatusNotFound, "post not found or not yours", "NOT_FOUND")
		return
	}

	utils.JSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func LikePost(w http.ResponseWriter, r *http.Request) {
	postID := chi.URLParam(r, "id")
	userID := middleware.GetUserID(r)

	_, err := db.Pool.Exec(context.Background(),
		`INSERT INTO likes (user_id, post_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		userID, postID,
	)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}

	db.Pool.Exec(context.Background(),
		`UPDATE post_stats SET like_count=like_count+1 WHERE post_id=$1`, postID)

	// Notify post author
	go func() {
		var authorID string
		err := db.Pool.QueryRow(context.Background(),
			`SELECT user_id FROM posts WHERE id=$1`, postID).Scan(&authorID)
		if err != nil || authorID == userID {
			return
		}
		db.Pool.Exec(context.Background(),
			`INSERT INTO notifications (recipient_id, actor_id, type, post_id)
			 VALUES ($1, $2, 'like', $3)`,
			authorID, userID, postID)
	}()

	utils.JSON(w, http.StatusOK, map[string]string{"status": "liked"})
}

func UnlikePost(w http.ResponseWriter, r *http.Request) {
	postID := chi.URLParam(r, "id")
	userID := middleware.GetUserID(r)

	result, err := db.Pool.Exec(context.Background(),
		`DELETE FROM likes WHERE user_id=$1 AND post_id=$2`, userID, postID)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}
	if result.RowsAffected() > 0 {
		db.Pool.Exec(context.Background(),
			`UPDATE post_stats SET like_count=GREATEST(like_count-1,0) WHERE post_id=$1`, postID)
	}

	utils.JSON(w, http.StatusOK, map[string]string{"status": "unliked"})
}

type commentRequest struct {
	Content string `json:"content"`
}

func CreateComment(w http.ResponseWriter, r *http.Request) {
	postID := chi.URLParam(r, "id")
	userID := middleware.GetUserID(r)

	var req commentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Content == "" {
		utils.ErrorJSON(w, http.StatusBadRequest, "content is required", "VALIDATION_ERROR")
		return
	}
	if len([]rune(req.Content)) > 300 {
		utils.ErrorJSON(w, http.StatusBadRequest, "comment must be 300 characters or less", "VALIDATION_ERROR")
		return
	}

	var c models.Comment
	err := db.Pool.QueryRow(context.Background(),
		`INSERT INTO comments (user_id, post_id, content)
		 VALUES ($1, $2, $3)
		 RETURNING id, user_id, post_id, content, created_at`,
		userID, postID, req.Content,
	).Scan(&c.ID, &c.UserID, &c.PostID, &c.Content, &c.CreatedAt)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}

	db.Pool.Exec(context.Background(),
		`UPDATE post_stats SET comment_count=comment_count+1 WHERE post_id=$1`, postID)

	// Notify post author
	go func() {
		var authorID string
		err := db.Pool.QueryRow(context.Background(),
			`SELECT user_id FROM posts WHERE id=$1`, postID).Scan(&authorID)
		if err != nil || authorID == userID {
			return
		}
		db.Pool.Exec(context.Background(),
			`INSERT INTO notifications (recipient_id, actor_id, type, post_id)
			 VALUES ($1, $2, 'comment', $3)`,
			authorID, userID, postID)
	}()

	// Populate author for response
	db.Pool.QueryRow(context.Background(),
		`SELECT id, username, avatar_url FROM users WHERE id=$1`, userID,
	).Scan(&c.Author.ID, &c.Author.Username, &c.Author.AvatarURL)

	utils.JSON(w, http.StatusCreated, c)
}
