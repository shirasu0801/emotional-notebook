package database

import (
	"database/sql"
	"emotional-notebook/internal/models"
	"fmt"
	"time"
)

// CreateDiary 日記を作成
func CreateDiary(diary *models.Diary) error {
	if DB == nil {
		return fmt.Errorf("データベース接続が初期化されていません")
	}
	
	query := `
		INSERT INTO diaries (user_id, title, content, emotion_level, date, image_path, is_draft, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	
	now := time.Now()
	result, err := DB.Exec(query, diary.UserID, diary.Title, diary.Content, diary.EmotionLevel, diary.Date, diary.ImagePath, diary.IsDraft, now, now)
	if err != nil {
		return fmt.Errorf("日記作成エラー: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	diary.ID = id
	diary.CreatedAt = now
	diary.UpdatedAt = now
	return nil
}

// UpdateDiary 日記を更新
func UpdateDiary(diary *models.Diary) error {
	if DB == nil {
		return fmt.Errorf("データベース接続が初期化されていません")
	}
	
	query := `
		UPDATE diaries 
		SET title = ?, content = ?, emotion_level = ?, date = ?, image_path = ?, is_draft = ?, updated_at = ?
		WHERE id = ? AND user_id = ?`
	
	_, err := DB.Exec(query, diary.Title, diary.Content, diary.EmotionLevel, diary.Date, diary.ImagePath, diary.IsDraft, time.Now(), diary.ID, diary.UserID)
	if err != nil {
		return fmt.Errorf("日記更新エラー: %v", err)
	}
	return nil
}

// GetDiaryByID 日記をIDで取得
func GetDiaryByID(id, userID int64) (*models.Diary, error) {
	if DB == nil {
		return nil, fmt.Errorf("データベース接続が初期化されていません")
	}
	
	query := `
		SELECT id, user_id, title, content, emotion_level, date, image_path, is_draft, created_at, updated_at
		FROM diaries
		WHERE id = ? AND user_id = ?`
	
	diary := &models.Diary{}
	var dateStr, createdAtStr, updatedAtStr string
	
	err := DB.QueryRow(query, id, userID).Scan(
		&diary.ID, &diary.UserID, &diary.Title, &diary.Content, &diary.EmotionLevel,
		&dateStr, &diary.ImagePath, &diary.IsDraft, &createdAtStr, &updatedAtStr,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("日記取得エラー: %v", err)
	}

	// SQLiteの日付フォーマットを柔軟にパース
	dateFormats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02",
	}
	
	// 日付のパース
	var parsed bool
	for _, format := range dateFormats {
		if diary.Date, err = time.Parse(format, dateStr); err == nil {
			parsed = true
			break
		}
	}
	if !parsed {
		return nil, fmt.Errorf("日付パースエラー (date): %s", dateStr)
	}
	
	// 作成日のパース
	parsed = false
	for _, format := range dateFormats {
		if diary.CreatedAt, err = time.Parse(format, createdAtStr); err == nil {
			parsed = true
			break
		}
	}
	if !parsed {
		return nil, fmt.Errorf("日付パースエラー (created_at): %s", createdAtStr)
	}
	
	// 更新日のパース
	parsed = false
	for _, format := range dateFormats {
		if diary.UpdatedAt, err = time.Parse(format, updatedAtStr); err == nil {
			parsed = true
			break
		}
	}
	if !parsed {
		return nil, fmt.Errorf("日付パースエラー (updated_at): %s", updatedAtStr)
	}

	return diary, nil
}

// GetDiariesByUserID ユーザーの日記一覧を取得
func GetDiariesByUserID(userID int64, includeDrafts bool) ([]*models.Diary, error) {
	if DB == nil {
		return nil, fmt.Errorf("データベース接続が初期化されていません")
	}
	
	var query string
	if includeDrafts {
		query = `
			SELECT id, user_id, title, content, emotion_level, date, image_path, is_draft, created_at, updated_at
			FROM diaries
			WHERE user_id = ?
			ORDER BY date DESC, created_at DESC`
	} else {
		query = `
			SELECT id, user_id, title, content, emotion_level, date, image_path, is_draft, created_at, updated_at
			FROM diaries
			WHERE user_id = ? AND is_draft = 0
			ORDER BY date DESC, created_at DESC`
	}

	rows, err := DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("日記一覧取得エラー: %v", err)
	}
	defer rows.Close()

	var diaries []*models.Diary
	for rows.Next() {
		diary := &models.Diary{}
		var dateStr, createdAtStr, updatedAtStr string

		err := rows.Scan(
			&diary.ID, &diary.UserID, &diary.Title, &diary.Content, &diary.EmotionLevel,
			&dateStr, &diary.ImagePath, &diary.IsDraft, &createdAtStr, &updatedAtStr,
		)
		if err != nil {
			return nil, err
		}

		// SQLiteの日付フォーマットを柔軟にパース
		dateFormats := []string{
			"2006-01-02 15:04:05",
			"2006-01-02T15:04:05Z07:00",
			"2006-01-02T15:04:05",
			"2006-01-02 15:04:05.999999999-07:00",
			"2006-01-02",
		}
		
		// 日付のパース
		var parsed bool
		for _, format := range dateFormats {
			if diary.Date, err = time.Parse(format, dateStr); err == nil {
				parsed = true
				break
			}
		}
		if !parsed {
			return nil, fmt.Errorf("日付パースエラー (date): %s", dateStr)
		}
		
		// 作成日のパース
		parsed = false
		for _, format := range dateFormats {
			if diary.CreatedAt, err = time.Parse(format, createdAtStr); err == nil {
				parsed = true
				break
			}
		}
		if !parsed {
			return nil, fmt.Errorf("日付パースエラー (created_at): %s", createdAtStr)
		}
		
		// 更新日のパース
		parsed = false
		for _, format := range dateFormats {
			if diary.UpdatedAt, err = time.Parse(format, updatedAtStr); err == nil {
				parsed = true
				break
			}
		}
		if !parsed {
			return nil, fmt.Errorf("日付パースエラー (updated_at): %s", updatedAtStr)
		}

		diaries = append(diaries, diary)
	}

	return diaries, rows.Err()
}

// DeleteDiary 日記を削除
func DeleteDiary(id, userID int64) error {
	if DB == nil {
		return fmt.Errorf("データベース接続が初期化されていません")
	}
	
	query := `DELETE FROM diaries WHERE id = ? AND user_id = ?`
	_, err := DB.Exec(query, id, userID)
	if err != nil {
		return fmt.Errorf("日記削除エラー: %v", err)
	}
	return nil
}
