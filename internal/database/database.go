package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// InitDB データベースを初期化
func InitDB(dbPath string) error {
	var err error
	DB, err = sql.Open("sqlite3", dbPath+"?_foreign_keys=1&_journal_mode=WAL")
	if err != nil {
		return fmt.Errorf("データベース接続エラー: %v", err)
	}

	// 接続プールの設定
	DB.SetMaxOpenConns(1) // SQLiteは同時接続が1つのみ
	DB.SetMaxIdleConns(1)

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("データベース接続確認エラー: %v", err)
	}

	// テーブル作成
	if err = createTables(); err != nil {
		return fmt.Errorf("テーブル作成エラー: %v", err)
	}

	log.Println("データベース初期化完了")
	return nil
}

// createTables テーブルを作成
func createTables() error {
	// ユーザーテーブル
	userTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	// 日記テーブル
	diaryTable := `
	CREATE TABLE IF NOT EXISTS diaries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		emotion_level INTEGER DEFAULT 3,
		date DATETIME NOT NULL,
		image_path TEXT,
		is_draft INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);`
	
	// 既存のテーブルにemotion_levelカラムを追加（マイグレーション）
	// emotion_levelカラムが存在しない場合に追加
	if _, err := DB.Exec("ALTER TABLE diaries ADD COLUMN emotion_level INTEGER DEFAULT 3"); err != nil {
		// カラムが既に存在する場合はエラーを無視
	}

	// インデックス作成
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_diaries_user_id ON diaries(user_id);",
		"CREATE INDEX IF NOT EXISTS idx_diaries_date ON diaries(date);",
		"CREATE INDEX IF NOT EXISTS idx_diaries_is_draft ON diaries(is_draft);",
	}

	if _, err := DB.Exec(userTable); err != nil {
		return err
	}

	if _, err := DB.Exec(diaryTable); err != nil {
		return err
	}

	for _, index := range indexes {
		if _, err := DB.Exec(index); err != nil {
			return err
		}
	}

	return nil
}

// CloseDB データベース接続を閉じる
func CloseDB() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
