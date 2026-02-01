package python

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// EmotionResult 感情分析結果
type EmotionResult struct {
	EmotionLevel      int    `json:"emotion_level"`
	EmotionLabel      string `json:"emotion_label"`
	EmotionEmoji      string `json:"emotion_emoji"`
	EmotionDescription string `json:"emotion_description"`
	Status            string `json:"status"`
	Error             string `json:"error,omitempty"`
}

// AnalyzeEmotion テキストから感情レベル（1～5）を算出
func AnalyzeEmotion(text string) (int, error) {
	result, err := AnalyzeEmotionDetailed(text)
	if err != nil {
		return 3, err // エラー時はニュートラル（3）を返す
	}
	return result.EmotionLevel, nil
}

// AnalyzeEmotionDetailed テキストから感情分析の詳細情報を取得
func AnalyzeEmotionDetailed(text string) (*EmotionResult, error) {
	// Pythonスクリプトのパスを取得
	scriptPath := filepath.Join("python", "emotion_analyzer.py")
	
	// Pythonコマンドを実行（UTF-8環境変数を設定）
	cmd := exec.Command("python", scriptPath)
	cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8")
	
	// 入力データをJSON形式で準備
	inputData := map[string]string{
		"text": text,
	}
	
	inputJSON, err := json.Marshal(inputData)
	if err != nil {
		return nil, fmt.Errorf("JSONマーシャルエラー: %v", err)
	}
	
	cmd.Stdin = bytes.NewReader(inputJSON)
	
	// 実行結果を取得（エラー出力も含める）
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	
	err = cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("Python実行エラー: %v, 標準エラー出力: %s", err, stderr.String())
	}
	
	output := stdout.Bytes()
	
	// 結果をパース
	var result EmotionResult
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, fmt.Errorf("JSONパースエラー: %v", err)
	}
	
	if result.Status == "error" {
		return nil, fmt.Errorf("感情分析エラー: %s", result.Error)
	}
	
	return &result, nil
}

// GetEmotionLabel レベルから感情ラベルを取得
func GetEmotionLabel(level int) string {
	labels := map[int]string{
		1: "非常にネガティブ",
		2: "ネガティブ",
		3: "ニュートラル",
		4: "ポジティブ",
		5: "非常にポジティブ",
	}
	if label, ok := labels[level]; ok {
		return label
	}
	return "ニュートラル"
}

// GetEmotionEmoji レベルから感情絵文字を取得
func GetEmotionEmoji(level int) string {
	emojis := map[int]string{
		1: "😭",
		2: "😢",
		3: "😐",
		4: "🙂",
		5: "😊",
	}
	if emoji, ok := emojis[level]; ok {
		return emoji
	}
	return "😐"
}
