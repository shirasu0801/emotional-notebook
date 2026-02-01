package database

import (
	"database/sql"
	"emotional-notebook/internal/models"
	"fmt"
	"time"
)

// CreateUser ユーザーを作成
func CreateUser(username, password string) (*models.User, error) {
	if DB == nil {
		return nil, fmt.Errorf("データベース接続が初期化されていません")
	}
	
	query := `INSERT INTO users (username, password, created_at) VALUES (?, ?, ?)`
	
	now := time.Now()
	result, err := DB.Exec(query, username, password, now)
	if err != nil {
		return nil, fmt.Errorf("ユーザー作成エラー: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:        id,
		Username:  username,
		Password:  password,
		CreatedAt: now,
	}, nil
}

// GetUserByUsername ユーザー名でユーザーを取得
func GetUserByUsername(username string) (*models.User, error) {
	if DB == nil {
		return nil, fmt.Errorf("データベース接続が初期化されていません")
	}
	
	query := `SELECT id, username, password, created_at FROM users WHERE username = ?`
	
	user := &models.User{}
	var createdAtStr string
	
	err := DB.QueryRow(query, username).Scan(&user.ID, &user.Username, &user.Password, &createdAtStr)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("ユーザー取得エラー: %v", err)
	}

	// SQLiteの日付フォーマットを柔軟にパース
	dateFormats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02",
	}
	var parsed bool
	for _, format := range dateFormats {
		if user.CreatedAt, err = time.Parse(format, createdAtStr); err == nil {
			parsed = true
			break
		}
	}
	if !parsed {
		return nil, fmt.Errorf("日付パースエラー: %s, エラー: %v", createdAtStr, err)
	}

	return user, nil
}

// GetUserByID IDでユーザーを取得
func GetUserByID(id int64) (*models.User, error) {
	if DB == nil {
		return nil, fmt.Errorf("データベース接続が初期化されていません")
	}
	
	query := `SELECT id, username, password, created_at FROM users WHERE id = ?`
	
	user := &models.User{}
	var createdAtStr string
	
	err := DB.QueryRow(query, id).Scan(&user.ID, &user.Username, &user.Password, &createdAtStr)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("ユーザー取得エラー: %v", err)
	}

	// SQLiteの日付フォーマットを柔軟にパース
	dateFormats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02",
	}
	var parsed bool
	for _, format := range dateFormats {
		if user.CreatedAt, err = time.Parse(format, createdAtStr); err == nil {
			parsed = true
			break
		}
	}
	if !parsed {
		return nil, fmt.Errorf("日付パースエラー: %s, エラー: %v", createdAtStr, err)
	}

	return user, nil
}
