package handlers

import (
	"context"
	"net/http"

	"buildgram/db"
	"buildgram/middleware"
	"buildgram/models"
	"buildgram/utils"
)

func Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	searchType := r.URL.Query().Get("type")
	userID := middleware.GetUserID(r)

	if q == "" {
		utils.ErrorJSON(w, http.StatusBadRequest, "q is required", "VALIDATION_ERROR")
		return
	}

	switch searchType {
	case "users":
		searchUsers(w, q)
	case "posts":
		searchPosts(w, q, userID)
	default:
		utils.ErrorJSON(w, http.StatusBadRequest, "type must be 'users' or 'posts'", "VALIDATION_ERROR")
	}
}

func searchUsers(w http.ResponseWriter, q string) {
	rows, err := db.Pool.Query(context.Background(),
		`SELECT id, username, bio, avatar_url FROM users
		 WHERE username ILIKE '%' || $1 || '%' AND deleted_at IS NULL
		 LIMIT 20`,
		q,
	)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		rows.Scan(&u.ID, &u.Username, &u.Bio, &u.AvatarURL)
		users = append(users, u)
	}
	utils.JSON(w, http.StatusOK, users)
}

func searchPosts(w http.ResponseWriter, q, userID string) {
	rows, err := db.Pool.Query(context.Background(),
		`SELECT p.id, p.user_id, p.content, p.image_url, p.created_at,
		        u.id, u.username, u.avatar_url,
		        COALESCE(ps.like_count,0), COALESCE(ps.comment_count,0),
		        EXISTS(SELECT 1 FROM likes WHERE user_id=$2 AND post_id=p.id)
		 FROM posts p
		 JOIN users u ON u.id = p.user_id
		 LEFT JOIN post_stats ps ON ps.post_id = p.id
		 WHERE to_tsvector('english', p.content) @@ plainto_tsquery($1)
		   AND p.deleted_at IS NULL
		 ORDER BY p.created_at DESC
		 LIMIT 20`,
		q, userID,
	)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}
	defer rows.Close()

	var posts []models.PostWithDetails
	for rows.Next() {
		var p models.PostWithDetails
		rows.Scan(
			&p.ID, &p.UserID, &p.Content, &p.ImageURL, &p.CreatedAt,
			&p.Author.ID, &p.Author.Username, &p.Author.AvatarURL,
			&p.LikeCount, &p.CommentCount, &p.LikedByMe,
		)
		posts = append(posts, p)
	}
	utils.JSON(w, http.StatusOK, posts)
}
