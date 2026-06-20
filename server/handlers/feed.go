package handlers

import (
	"context"
	"net/http"
	"time"

	"buildgram/db"
	"buildgram/middleware"
	"buildgram/models"
	"buildgram/utils"
)

func GetFeed(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	cursorStr := r.URL.Query().Get("cursor")

	var cursor time.Time
	if cursorStr == "" {
		cursor = time.Now()
	} else {
		var err error
		cursor, err = time.Parse(time.RFC3339Nano, cursorStr)
		if err != nil {
			utils.ErrorJSON(w, http.StatusBadRequest, "invalid cursor", "VALIDATION_ERROR")
			return
		}
	}

	rows, err := db.Pool.Query(context.Background(),
		`SELECT p.id, p.user_id, p.content, p.image_url, p.created_at,
		        u.id, u.username, u.avatar_url,
		        COALESCE(ps.like_count,0), COALESCE(ps.comment_count,0),
		        EXISTS(SELECT 1 FROM likes WHERE user_id=$1 AND post_id=p.id),
		        f.created_at
		 FROM feed f
		 JOIN posts p ON p.id = f.post_id
		 JOIN users u ON u.id = p.user_id
		 LEFT JOIN post_stats ps ON ps.post_id = p.id
		 WHERE f.user_id=$1
		   AND f.created_at < $2
		   AND p.deleted_at IS NULL
		 ORDER BY f.created_at DESC
		 LIMIT 20`,
		userID, cursor,
	)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}
	defer rows.Close()

	var posts []models.PostWithDetails
	var lastCreatedAt time.Time
	for rows.Next() {
		var p models.PostWithDetails
		rows.Scan(
			&p.ID, &p.UserID, &p.Content, &p.ImageURL, &p.CreatedAt,
			&p.Author.ID, &p.Author.Username, &p.Author.AvatarURL,
			&p.LikeCount, &p.CommentCount, &p.LikedByMe,
			&lastCreatedAt,
		)
		posts = append(posts, p)
	}

	var nextCursor *string
	if len(posts) == 20 {
		s := lastCreatedAt.Format(time.RFC3339Nano)
		nextCursor = &s
	}

	utils.JSON(w, http.StatusOK, map[string]any{
		"posts":       posts,
		"next_cursor": nextCursor,
	})
}
