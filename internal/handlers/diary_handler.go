package handlers

import (
	"emotional-notebook/internal/auth"
	"emotional-notebook/internal/database"
	"emotional-notebook/internal/models"
	"emotional-notebook/internal/python"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// HandleIndex トップページ（カレンダーUI）
func HandleIndex(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromRequest(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// 日記一覧を取得
	diaries, err := database.GetDiariesByUserID(userID, false)
	if err != nil {
		log.Printf("日記取得エラー (HandleIndex): userID=%d, error=%v", userID, err)
		http.Error(w, fmt.Sprintf("日記取得エラー: %v", err), http.StatusInternalServerError)
		return
	}

	// 日記を日付ごとにマップ化（カレンダー表示用）
	diariesByDate := make(map[string]*models.Diary)
	for _, diary := range diaries {
		dateKey := diary.Date.Format("2006-01-02")
		diariesByDate[dateKey] = diary
	}

	data := map[string]interface{}{
		"Diaries":      diaries,
		"DiariesByDate": diariesByDate,
	}

	tmplPath := filepath.Join("templates", "index.html")
	tmpl, err := template.ParseFiles(tmplPath)
	if err != nil {
		http.Error(w, "テンプレート読み込みエラー", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

// HandleDiaryForm 日記入力フォーム表示
func HandleDiaryForm(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromRequest(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	dateStr := r.URL.Query().Get("date")
	var date time.Time
	if dateStr != "" {
		date, err = time.Parse("2006-01-02", dateStr)
		if err != nil {
			date = time.Now()
		}
	} else {
		date = time.Now()
	}

	// 既存の日記があるかチェック
	diaries, err := database.GetDiariesByUserID(userID, true)
	if err != nil {
		log.Printf("日記取得エラー (HandleDiaryForm): userID=%d, error=%v", userID, err)
		// エラーが発生してもフォーム表示は続行
	} else {
		for _, diary := range diaries {
			if diary.Date.Format("2006-01-02") == date.Format("2006-01-02") && !diary.IsDraft {
				// 既存の日記がある場合は編集ページへリダイレクト
				http.Redirect(w, r, fmt.Sprintf("/diary/edit/%d", diary.ID), http.StatusSeeOther)
				return
			}
		}
	}

	data := map[string]interface{}{
		"Date": date.Format("2006-01-02"),
	}

	tmplPath := filepath.Join("templates", "diary_form.html")
	tmpl, err := template.ParseFiles(tmplPath)
	if err != nil {
		http.Error(w, "テンプレート読み込みエラー", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

// HandleDiarySave 日記保存処理
func HandleDiarySave(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromRequest(r)
	if err != nil {
		http.Error(w, "認証エラー", http.StatusUnauthorized)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	dateStr := r.FormValue("date")
	isDraft := r.FormValue("is_draft") == "true"

	// 日付のパース
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		http.Error(w, "日付形式が正しくありません", http.StatusBadRequest)
		return
	}

	// 画像アップロード処理
	imagePath := ""
	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		// 画像を保存（image_handler.goのsaveImage関数を使用）
		// 一時的に直接実装
		uploadDir := filepath.Join("static", "uploads", fmt.Sprintf("user_%d", userID))
		os.MkdirAll(uploadDir, 0755)
		timestamp := time.Now().Unix()
		ext := filepath.Ext(header.Filename)
		name := fmt.Sprintf("%d%s", timestamp, ext)
		filePath := filepath.Join(uploadDir, name)
		dst, err := os.Create(filePath)
		if err == nil {
			io.Copy(dst, file)
			dst.Close()
			imagePath = filepath.Join("uploads", fmt.Sprintf("user_%d", userID), name)
		}
		if err != nil {
			http.Error(w, fmt.Sprintf("画像保存エラー: %v", err), http.StatusInternalServerError)
			return
		}
	}

	// 感情レベルの計算（下書きでない場合のみ）
	emotionLevel := 3 // デフォルトはニュートラル
	if !isDraft {
		emotionLevel, err = python.AnalyzeEmotion(content)
		if err != nil {
			// エラーが発生しても処理は続行（レベルは3のまま）
			log.Printf("感情分析エラー: %v\n", err)
		}
	}

	diary := &models.Diary{
		UserID:       userID,
		Title:        title,
		Content:      content,
		EmotionLevel: emotionLevel,
		Date:         date,
		ImagePath:    imagePath,
		IsDraft:      isDraft,
	}

	// IDが指定されている場合は更新
	diaryIDStr := r.FormValue("id")
	if diaryIDStr != "" {
		diaryID, err := strconv.ParseInt(diaryIDStr, 10, 64)
		if err == nil {
			// 既存の日記を取得して更新
			existingDiary, err := database.GetDiaryByID(diaryID, userID)
			if err == nil && existingDiary != nil {
				diary.ID = diaryID
				diary.CreatedAt = existingDiary.CreatedAt
				if imagePath == "" {
					diary.ImagePath = existingDiary.ImagePath
				}
				err = database.UpdateDiary(diary)
				if err != nil {
					http.Error(w, "日記更新エラー", http.StatusInternalServerError)
					return
				}
			}
		}
	} else {
		// 新規作成
		err = database.CreateDiary(diary)
		if err != nil {
			http.Error(w, "日記作成エラー", http.StatusInternalServerError)
			return
		}
	}

	if isDraft {
		http.Redirect(w, r, "/diary/drafts", http.StatusSeeOther)
	} else {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// HandleDiaryEdit 日記編集ページ表示
func HandleDiaryEdit(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromRequest(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// URLからIDを取得
	path := r.URL.Path
	var diaryID int64
	fmt.Sscanf(path, "/diary/edit/%d", &diaryID)

	if diaryID == 0 {
		http.Error(w, "日記IDが指定されていません", http.StatusBadRequest)
		return
	}

	// 日記を取得
	diary, err := database.GetDiaryByID(diaryID, userID)
	if err != nil || diary == nil {
		http.Error(w, "日記が見つかりません", http.StatusNotFound)
		return
	}

	data := map[string]interface{}{
		"Diary": diary,
	}

	tmplPath := filepath.Join("templates", "diary_form.html")
	tmpl, err := template.ParseFiles(tmplPath)
	if err != nil {
		http.Error(w, "テンプレート読み込みエラー", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

// HandleDiaryList 日記一覧表示
func HandleDiaryList(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromRequest(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	includeDrafts := r.URL.Query().Get("drafts") == "true"
	diaries, err := database.GetDiariesByUserID(userID, includeDrafts)
	if err != nil {
		http.Error(w, "日記取得エラー", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Diaries": diaries,
	}

	tmplPath := filepath.Join("templates", "diary_list.html")
	tmpl, err := template.ParseFiles(tmplPath)
	if err != nil {
		http.Error(w, "テンプレート読み込みエラー", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

// HandleDiaryDelete 日記削除処理
func HandleDiaryDelete(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromRequest(r)
	if err != nil {
		http.Error(w, "認証エラー", http.StatusUnauthorized)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	diaryIDStr := r.FormValue("id")
	diaryID, err := strconv.ParseInt(diaryIDStr, 10, 64)
	if err != nil {
		http.Error(w, "日記IDが正しくありません", http.StatusBadRequest)
		return
	}

	err = database.DeleteDiary(diaryID, userID)
	if err != nil {
		http.Error(w, "日記削除エラー", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// HandleDiaryDrafts 下書き一覧
func HandleDiaryDrafts(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromRequest(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	diaries, err := database.GetDiariesByUserID(userID, true)
	if err != nil {
		http.Error(w, "日記取得エラー", http.StatusInternalServerError)
		return
	}

	// 下書きのみフィルタ
	var drafts []*models.Diary
	for _, diary := range diaries {
		if diary.IsDraft {
			drafts = append(drafts, diary)
		}
	}

	data := map[string]interface{}{
		"Diaries": drafts,
	}

	tmplPath := filepath.Join("templates", "drafts.html")
	tmpl, err := template.ParseFiles(tmplPath)
	if err != nil {
		http.Error(w, "テンプレート読み込みエラー", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

// HandleDiaryAPI 日記API（JSON形式）
func HandleDiaryAPI(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromRequest(r)
	if err != nil {
		http.Error(w, "認証エラー", http.StatusUnauthorized)
		return
	}

	switch r.Method {
	case http.MethodGet:
		// 日記一覧を取得
		includeDrafts := r.URL.Query().Get("drafts") == "true"
		diaries, err := database.GetDiariesByUserID(userID, includeDrafts)
		if err != nil {
			http.Error(w, "日記取得エラー", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(diaries)

	case http.MethodPost:
		// 日記作成
		var diary models.Diary
		if err := json.NewDecoder(r.Body).Decode(&diary); err != nil {
			http.Error(w, "リクエストボディのパースエラー", http.StatusBadRequest)
			return
		}

		diary.UserID = userID
		if diary.Date.IsZero() {
			diary.Date = time.Now()
		}

		// 感情レベル計算
		if !diary.IsDraft {
			diary.EmotionLevel, err = python.AnalyzeEmotion(diary.Content)
			if err != nil {
				log.Printf("感情分析エラー: %v\n", err)
				diary.EmotionLevel = 3 // エラー時はニュートラル
			}
		} else {
			diary.EmotionLevel = 3 // 下書きの場合はニュートラル
		}

		err = database.CreateDiary(&diary)
		if err != nil {
			http.Error(w, "日記作成エラー", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(diary)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

