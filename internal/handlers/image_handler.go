package handlers

import (
	"emotional-notebook/internal/auth"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// saveImage 画像を保存
func saveImage(file io.Reader, filename string, userID int64) (string, error) {
	// ユーザーごとのディレクトリを作成
	uploadDir := filepath.Join("static", "uploads", fmt.Sprintf("user_%d", userID))
	
	// ディレクトリが存在しない場合は作成
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", fmt.Errorf("ディレクトリ作成エラー: %v", err)
	}

	// ファイル名を生成（タイムスタンプ付き）
	timestamp := time.Now().Unix()
	ext := filepath.Ext(filename)
	name := fmt.Sprintf("%d%s", timestamp, ext)
	filePath := filepath.Join(uploadDir, name)

	// ファイルを作成
	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("ファイル作成エラー: %v", err)
	}
	defer dst.Close()

	// ファイルをコピー
	if _, err := io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("ファイル保存エラー: %v", err)
	}

	// 相対パスを返す（URL用）
	relativePath := filepath.Join("uploads", fmt.Sprintf("user_%d", userID), name)
	return relativePath, nil
}

// HandleImageUpload 画像アップロードAPI
func HandleImageUpload(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromRequest(r)
	if err != nil {
		http.Error(w, "認証エラー", http.StatusUnauthorized)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "画像ファイルが指定されていません", http.StatusBadRequest)
		return
	}
	defer file.Close()

	imagePath, err := saveImage(file, header.Filename, userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("画像保存エラー: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"image_path": "%s"}`, imagePath)
}
