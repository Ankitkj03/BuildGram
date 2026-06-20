package models

import "time"

type User struct {
	ID           string     `json:"id"`
	Username     string     `json:"username"`
	Email        string     `json:"email,omitempty"`
	PasswordHash string     `json:"-"`
	Bio          string     `json:"bio"`
	AvatarURL    string     `json:"avatar_url"`
	CreatedAt    time.Time  `json:"created_at"`
	DeletedAt    *time.Time `json:"-"`
}

type Post struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	Content   string     `json:"content"`
	ImageURL  string     `json:"image_url"`
	CreatedAt time.Time  `json:"created_at"`
	DeletedAt *time.Time `json:"-"`
}

type PostWithDetails struct {
	Post
	Author       UserPublic `json:"author"`
	LikeCount    int        `json:"like_count"`
	CommentCount int        `json:"comment_count"`
	LikedByMe    bool       `json:"liked_by_me"`
}

type UserPublic struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	AvatarURL string `json:"avatar_url"`
}

type Comment struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	PostID    string     `json:"post_id"`
	Content   string     `json:"content"`
	CreatedAt time.Time  `json:"created_at"`
	Author    UserPublic `json:"author"`
}

type Notification struct {
	ID          string     `json:"id"`
	RecipientID string     `json:"recipient_id"`
	ActorID     string     `json:"actor_id"`
	Type        string     `json:"type"`
	PostID      *string    `json:"post_id,omitempty"`
	Read        bool       `json:"read"`
	CreatedAt   time.Time  `json:"created_at"`
	Actor       UserPublic `json:"actor"`
}

type ProfileResponse struct {
	User
	FollowerCount  int            `json:"follower_count"`
	FollowingCount int            `json:"following_count"`
	Posts          []PostWithDetails `json:"posts"`
	IsFollowing    bool           `json:"is_following"`
}
