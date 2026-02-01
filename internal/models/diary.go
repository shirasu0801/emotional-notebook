package models

import "time"

// Diary 日記モデル
type Diary struct {
	ID            int64     `json:"id" db:"id"`
	UserID        int64     `json:"user_id" db:"user_id"`
	Title         string    `json:"title" db:"title"`
	Content       string    `json:"content" db:"content"`
	EmotionLevel  int       `json:"emotion_level" db:"emotion_level"` // 1～5の感情レベル
	Date          time.Time `json:"date" db:"date"`
	ImagePath     string    `json:"image_path" db:"image_path"`
	IsDraft       bool      `json:"is_draft" db:"is_draft"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// User ユーザーモデル
type User struct {
	ID        int64     `json:"id" db:"id"`
	Username  string    `json:"username" db:"username"`
	Password  string    `json:"-" db:"password"` // JSONには含めない
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
