package auth

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Session セッション情報
type Session struct {
	UserID    int64
	Username  string
	ExpiresAt time.Time
}

var (
	sessions = make(map[string]*Session)
	sessionMutex sync.RWMutex
	sessionDuration = 24 * time.Hour
)

// HashPassword パスワードをハッシュ化
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword パスワードを検証
func CheckPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

// GenerateSessionID セッションIDを生成
func GenerateSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// CreateSession セッションを作成
func CreateSession(userID int64, username string) (string, error) {
	sessionID, err := GenerateSessionID()
	if err != nil {
		return "", err
	}

	sessionMutex.Lock()
	defer sessionMutex.Unlock()

	sessions[sessionID] = &Session{
		UserID:    userID,
		Username:  username,
		ExpiresAt: time.Now().Add(sessionDuration),
	}

	return sessionID, nil
}

// GetSession セッションを取得
func GetSession(sessionID string) (*Session, error) {
	sessionMutex.RLock()
	defer sessionMutex.RUnlock()

	session, exists := sessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("セッションが見つかりません")
	}

	if time.Now().After(session.ExpiresAt) {
		delete(sessions, sessionID)
		return nil, fmt.Errorf("セッションが期限切れです")
	}

	return session, nil
}

// DeleteSession セッションを削除
func DeleteSession(sessionID string) {
	sessionMutex.Lock()
	defer sessionMutex.Unlock()
	delete(sessions, sessionID)
}

// SetSessionCookie セッションクッキーを設定
func SetSessionCookie(w http.ResponseWriter, sessionID string) {
	cookie := &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // 本番環境ではtrueに設定
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionDuration.Seconds()),
	}
	http.SetCookie(w, cookie)
}

// GetSessionFromRequest リクエストからセッションを取得
func GetSessionFromRequest(r *http.Request) (*Session, error) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return nil, err
	}

	return GetSession(cookie.Value)
}

// ClearSessionCookie セッションクッキーをクリア
func ClearSessionCookie(w http.ResponseWriter) {
	cookie := &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	}
	http.SetCookie(w, cookie)
}

// RequireAuth 認証が必要なハンドラー用のミドルウェア
func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, err := GetSessionFromRequest(r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// セッション情報をコンテキストに追加（必要に応じて）
		r.Header.Set("X-User-ID", fmt.Sprintf("%d", session.UserID))
		r.Header.Set("X-Username", session.Username)

		next(w, r)
	}
}

// CleanupExpiredSessions 期限切れセッションをクリーンアップ
func CleanupExpiredSessions() {
	ticker := time.NewTicker(1 * time.Hour)
	go func() {
		for range ticker.C {
			sessionMutex.Lock()
			now := time.Now()
			for id, session := range sessions {
				if now.After(session.ExpiresAt) {
					delete(sessions, id)
				}
			}
			sessionMutex.Unlock()
		}
	}()
}

// GetUserIDFromRequest リクエストからユーザーIDを取得
func GetUserIDFromRequest(r *http.Request) (int64, error) {
	session, err := GetSessionFromRequest(r)
	if err != nil {
		return 0, err
	}
	return session.UserID, nil
}
