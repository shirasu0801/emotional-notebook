package handlers

import (
	"emotional-notebook/internal/auth"
	"emotional-notebook/internal/database"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

// HandleLogin ログインページ表示・ログイン処理
func HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		// ログインページを表示
		tmplPath := filepath.Join("templates", "login.html")
		tmpl, err := template.ParseFiles(tmplPath)
		if err != nil {
			http.Error(w, "テンプレート読み込みエラー", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
		return
	}

	if r.Method == http.MethodPost {
		// ログイン処理
		username := r.FormValue("username")
		password := r.FormValue("password")

		if username == "" || password == "" {
			http.Error(w, "ユーザー名とパスワードを入力してください", http.StatusBadRequest)
			return
		}

		user, err := database.GetUserByUsername(username)
		if err != nil {
			log.Printf("ログインエラー (GetUserByUsername): %v", err)
			http.Error(w, fmt.Sprintf("ログインエラー: %v", err), http.StatusInternalServerError)
			return
		}

		if user == nil || !auth.CheckPassword(user.Password, password) {
			http.Error(w, "ユーザー名またはパスワードが正しくありません", http.StatusUnauthorized)
			return
		}

		// セッション作成
		sessionID, err := auth.CreateSession(user.ID, user.Username)
		if err != nil {
			http.Error(w, "セッション作成エラー", http.StatusInternalServerError)
			return
		}

		auth.SetSessionCookie(w, sessionID)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// HandleRegister ユーザー登録ページ表示・登録処理
func HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		// 登録ページを表示
		tmplPath := filepath.Join("templates", "register.html")
		tmpl, err := template.ParseFiles(tmplPath)
		if err != nil {
			http.Error(w, "テンプレート読み込みエラー", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
		return
	}

	if r.Method == http.MethodPost {
		// 登録処理
		username := r.FormValue("username")
		password := r.FormValue("password")

		if username == "" || password == "" {
			http.Error(w, "ユーザー名とパスワードを入力してください", http.StatusBadRequest)
			return
		}

		// 既存ユーザーチェック
		existingUser, err := database.GetUserByUsername(username)
		if err != nil {
			http.Error(w, "登録エラー", http.StatusInternalServerError)
			return
		}
		if existingUser != nil {
			http.Error(w, "このユーザー名は既に使用されています", http.StatusConflict)
			return
		}

		// パスワードをハッシュ化
		hashedPassword, err := auth.HashPassword(password)
		if err != nil {
			http.Error(w, "パスワードハッシュ化エラー", http.StatusInternalServerError)
			return
		}

		// ユーザー作成
		user, err := database.CreateUser(username, hashedPassword)
		if err != nil {
			http.Error(w, "ユーザー作成エラー", http.StatusInternalServerError)
			return
		}

		// セッション作成
		sessionID, err := auth.CreateSession(user.ID, user.Username)
		if err != nil {
			http.Error(w, "セッション作成エラー", http.StatusInternalServerError)
			return
		}

		auth.SetSessionCookie(w, sessionID)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// HandleLogout ログアウト処理
func HandleLogout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		auth.DeleteSession(cookie.Value)
	}
	auth.ClearSessionCookie(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
