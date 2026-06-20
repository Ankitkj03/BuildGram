package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"buildgram/db"
	"buildgram/middleware"
	"buildgram/models"
	"buildgram/utils"
)

func GetUser(w http.ResponseWriter, r *http.Request) {
	targetID := chi.URLParam(r, "id")
	currentUserID := middleware.GetUserID(r)

	var user models.User
	err := db.Pool.QueryRow(context.Background(),
		`SELECT id, username, bio, avatar_url, created_at FROM users WHERE id=$1 AND deleted_at IS NULL`,
		targetID,
	).Scan(&user.ID, &user.Username, &user.Bio, &user.AvatarURL, &user.CreatedAt)
	if err != nil {
		utils.ErrorJSON(w, http.StatusNotFound, "user not found", "NOT_FOUND")
		return
	}

	var followerCount, followingCount int
	db.Pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM follows WHERE following_id=$1`, targetID).Scan(&followerCount)
	db.Pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM follows WHERE follower_id=$1`, targetID).Scan(&followingCount)

	var isFollowing bool
	db.Pool.QueryRow(context.Background(),
		`SELECT EXISTS(SELECT 1 FROM follows WHERE follower_id=$1 AND following_id=$2)`,
		currentUserID, targetID).Scan(&isFollowing)

	rows, err := db.Pool.Query(context.Background(),
		`SELECT p.id, p.user_id, p.content, p.image_url, p.created_at,
		        u.id, u.username, u.avatar_url,
		        COALESCE(ps.like_count,0), COALESCE(ps.comment_count,0),
		        EXISTS(SELECT 1 FROM likes WHERE user_id=$2 AND post_id=p.id)
		 FROM posts p
		 JOIN users u ON u.id = p.user_id
		 LEFT JOIN post_stats ps ON ps.post_id = p.id
		 WHERE p.user_id=$1 AND p.deleted_at IS NULL
		 ORDER BY p.created_at DESC
		 LIMIT 20`,
		targetID, currentUserID,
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

	utils.JSON(w, http.StatusOK, models.ProfileResponse{
		User:           user,
		FollowerCount:  followerCount,
		FollowingCount: followingCount,
		Posts:          posts,
		IsFollowing:    isFollowing,
	})
}

func UpdateMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	var req struct {
		Bio       *string `json:"bio"`
		AvatarURL *string `json:"avatar_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorJSON(w, http.StatusBadRequest, "invalid request body", "VALIDATION_ERROR")
		return
	}

	var user models.User
	err := db.Pool.QueryRow(context.Background(),
		`UPDATE users
		 SET bio = COALESCE($2, bio),
		     avatar_url = COALESCE($3, avatar_url)
		 WHERE id=$1
		 RETURNING id, username, email, bio, avatar_url, created_at`,
		userID, req.Bio, req.AvatarURL,
	).Scan(&user.ID, &user.Username, &user.Email, &user.Bio, &user.AvatarURL, &user.CreatedAt)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}

	utils.JSON(w, http.StatusOK, user)
}

func FollowUser(w http.ResponseWriter, r *http.Request) {
	targetID := chi.URLParam(r, "id")
	currentUserID := middleware.GetUserID(r)

	if targetID == currentUserID {
		utils.ErrorJSON(w, http.StatusBadRequest, "cannot follow yourself", "VALIDATION_ERROR")
		return
	}

	_, err := db.Pool.Exec(context.Background(),
		`INSERT INTO follows (follower_id, following_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		currentUserID, targetID,
	)
	if err != nil {
		if strings.Contains(err.Error(), "foreign key") {
			utils.ErrorJSON(w, http.StatusNotFound, "user not found", "NOT_FOUND")
			return
		}
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}

	// Fan-out: add followed user's last 10 posts to follower's feed
	go func() {
		rows, err := db.Pool.Query(context.Background(),
			`SELECT id FROM posts WHERE user_id=$1 AND deleted_at IS NULL
			 ORDER BY created_at DESC LIMIT 10`, targetID)
		if err != nil {
			return
		}
		defer rows.Close()
		for rows.Next() {
			var postID string
			if rows.Scan(&postID) == nil {
				db.Pool.Exec(context.Background(),
					`INSERT INTO feed (user_id, post_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
					currentUserID, postID)
			}
		}
	}()

	// Notify followed user
	go func() {
		db.Pool.Exec(context.Background(),
			`INSERT INTO notifications (recipient_id, actor_id, type) VALUES ($1, $2, 'follow')`,
			targetID, currentUserID)
	}()

	utils.JSON(w, http.StatusOK, map[string]string{"status": "following"})
}

func UnfollowUser(w http.ResponseWriter, r *http.Request) {
	targetID := chi.URLParam(r, "id")
	currentUserID := middleware.GetUserID(r)

	db.Pool.Exec(context.Background(),
		`DELETE FROM follows WHERE follower_id=$1 AND following_id=$2`,
		currentUserID, targetID)

	utils.JSON(w, http.StatusOK, map[string]string{"status": "unfollowed"})
}
