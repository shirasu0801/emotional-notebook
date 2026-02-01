package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"emotional-notebook/internal/auth"
	"emotional-notebook/internal/database"
	"emotional-notebook/internal/handlers"
)

func main() {
	var port string
	var dbPath string
	flag.StringVar(&port, "port", "8080", "サーバーのポート番号")
	flag.StringVar(&port, "p", "8080", "サーバーのポート番号（短縮形）")
	flag.StringVar(&dbPath, "db", "emotional_notebook.db", "データベースファイルのパス")
	flag.Parse()

	// データベース初期化
	if err := database.InitDB(dbPath); err != nil {
		log.Fatalf("データベース初期化エラー: %v", err)
	}
	defer database.CloseDB()

	// 期限切れセッションのクリーンアップを開始
	auth.CleanupExpiredSessions()

	// ルーティング設定
	http.HandleFunc("/", auth.RequireAuth(handlers.HandleIndex))
	http.HandleFunc("/login", handlers.HandleLogin)
	http.HandleFunc("/register", handlers.HandleRegister)
	http.HandleFunc("/logout", handlers.HandleLogout)
	http.HandleFunc("/diary/form", auth.RequireAuth(handlers.HandleDiaryForm))
	http.HandleFunc("/diary/save", auth.RequireAuth(handlers.HandleDiarySave))
	http.HandleFunc("/diary/edit/", auth.RequireAuth(handlers.HandleDiaryEdit))
	http.HandleFunc("/diary/list", auth.RequireAuth(handlers.HandleDiaryList))
	http.HandleFunc("/diary/delete", auth.RequireAuth(handlers.HandleDiaryDelete))
	http.HandleFunc("/diary/drafts", auth.RequireAuth(handlers.HandleDiaryDrafts))
	http.HandleFunc("/api/diary", auth.RequireAuth(handlers.HandleDiaryAPI))
	http.HandleFunc("/api/image/upload", auth.RequireAuth(handlers.HandleImageUpload))
	
	// SEO対策
	http.HandleFunc("/sitemap.xml", handlers.HandleSitemap)
	http.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "static/robots.txt")
	})

	// 静的ファイルの配信
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	addr := ":" + port
	fmt.Println("=== Emotional Notebook ===")
	fmt.Printf("サーバーを起動しました: http://localhost%s\n", addr)
	fmt.Println("ブラウザで http://localhost" + addr + " を開いてください")
	fmt.Println()

	if err := http.ListenAndServe(addr, nil); err != nil {
		fmt.Fprintf(os.Stderr, "サーバー起動エラー: %v\n", err)
		os.Exit(1)
	}
}
