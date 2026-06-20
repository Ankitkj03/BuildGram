package handlers

import (
	"context"
	"net/http"

	"buildgram/db"
	"buildgram/middleware"
	"buildgram/models"
	"buildgram/utils"
)

func GetNotifications(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	rows, err := db.Pool.Query(context.Background(),
		`SELECT n.id, n.recipient_id, n.actor_id, n.type, n.post_id, n.read, n.created_at,
		        u.id, u.username, u.avatar_url
		 FROM notifications n
		 JOIN users u ON u.id = n.actor_id
		 WHERE n.recipient_id=$1
		 ORDER BY n.created_at DESC
		 LIMIT 30`,
		userID,
	)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "internal error", "INTERNAL_ERROR")
		return
	}
	defer rows.Close()

	var notifications []models.Notification
	for rows.Next() {
		var n models.Notification
		rows.Scan(
			&n.ID, &n.RecipientID, &n.ActorID, &n.Type, &n.PostID, &n.Read, &n.CreatedAt,
			&n.Actor.ID, &n.Actor.Username, &n.Actor.AvatarURL,
		)
		notifications = append(notifications, n)
	}

	utils.JSON(w, http.StatusOK, notifications)
}

func MarkNotificationsRead(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	db.Pool.Exec(context.Background(),
		`UPDATE notifications SET read=TRUE WHERE recipient_id=$1 AND read=FALSE`,
		userID)

	utils.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
