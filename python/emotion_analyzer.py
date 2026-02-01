#!/usr/bin/env python3
"""
感情分析API
日記の内容から感情レベル（1～5）を算出する
"""

import sys
import json
import re
import io
from typing import Dict

# Windows環境でのエンコーディング設定（main関数内で設定）

def analyze_emotion(text: str) -> int:
    """
    テキストから感情レベルを算出
    戻り値: 1～5の整数
    - 1: 非常にネガティブ
    - 2: ネガティブ
    - 3: ニュートラル
    - 4: ポジティブ
    - 5: 非常にポジティブ
    """
    if not text or len(text.strip()) == 0:
        return 3  # デフォルトはニュートラル
    
    text_lower = text.lower()
    
    # 非常にポジティブな単語・表現（重み: 2.0）
    very_positive_words = [
        '最高', '最強', '完璧', '絶好調', '大成功', '大勝利', '大満足', '大感激',
        '最高潮', '極上', '素晴らしい', '感動的', '感激', '興奮', 'ワクワク',
        'ドキドキ', '心躍る', '胸が熱くなる', '涙が出る', '感謝', 'ありがとう',
        '愛してる', '大好き', '最高の', '素敵な', '美しい', 'きれい', '輝いている',
        'perfect', 'excellent', 'amazing', 'wonderful', 'fantastic', 'brilliant',
        'outstanding', 'marvelous', 'incredible', 'awesome', 'superb', 'greatest'
    ]
    
    # ポジティブな単語・表現（重み: 1.0）
    positive_words = [
        '嬉しい', '楽しい', '幸せ', '良い', 'いい', '良かった', '満足', '充実',
        '達成', '成功', '勝利', '成長', '向上', '改善', '進歩', '前進',
        '希望', '期待', '夢', '目標', '挑戦', '頑張る', '努力', '成果',
        '笑顔', '笑う', '喜ぶ', '楽しむ', '楽しめる', '面白い', '興味深い',
        '好き', '愛', '優しい', '温かい', '心地よい', '快適', 'リラックス',
        'happy', 'joy', 'love', 'good', 'nice', 'great', 'fun', 'enjoy',
        'success', 'achieve', 'improve', 'progress', 'hope', 'smile', 'laugh'
    ]
    
    # ネガティブな単語・表現（重み: -1.0）
    negative_words = [
        '悲しい', 'つらい', '苦しい', '辛い', '嫌', '嫌い', '悪い', 'ダメ',
        '失敗', '落ち込む', '不安', '心配', '怖い', '恐ろしい', '怒り', 'イライラ',
        '疲れた', '疲労', 'ストレス', '憂鬱', '失望', '後悔', '後ろめたさ',
        '苦痛', '痛い', '苦しみ', '悩み', '困る', '迷う', '混乱', 'パニック',
        'sad', 'bad', 'hate', 'angry', 'fear', 'worried', 'tired', 'stress',
        'depressed', 'disappointed', 'regret', 'failure', 'terrible', 'awful',
        'pain', 'suffer', 'struggle', 'difficult', 'hard', 'trouble', 'problem'
    ]
    
    # 非常にネガティブな単語・表現（重み: -2.0）
    very_negative_words = [
        '最悪', '絶望', '破滅', '崩壊', '失意', '絶望的', '絶望感', '自暴自棄',
        '死にたい', '消えたい', '終わり', '終了', '破綻', '崩壊', '壊れる',
        '絶望的', '無力感', '虚無感', '空虚', '虚しさ', '孤独', '孤立',
        'terrible', 'awful', 'horrible', 'disaster', 'catastrophe', 'devastating',
        'hopeless', 'despair', 'desperate', 'miserable', 'wretched', 'tragic'
    ]
    
    # 否定語
    negation_words = ['ない', '無い', 'ないです', 'ありません', 'not', 'no', 'never', "n't"]
    
    # 強調語
    intensifiers = ['とても', '非常に', 'すごく', 'めちゃくちゃ', '超', 'really', 'very', 'extremely', 'so']
    
    # スコア計算
    score = 0.0
    positive_count = 0
    negative_count = 0
    
    # 非常にポジティブな単語の検出
    for word in very_positive_words:
        count = text_lower.count(word)
        positive_count += count
        score += count * 2.0
    
    # ポジティブな単語の検出
    for word in positive_words:
        count = text_lower.count(word)
        positive_count += count
        score += count * 1.0
    
    # ネガティブな単語の検出
    for word in negative_words:
        count = text_lower.count(word)
        negative_count += count
        score -= count * 1.0
    
    # 非常にネガティブな単語の検出
    for word in very_negative_words:
        count = text_lower.count(word)
        negative_count += count
        score -= count * 2.0
    
    # 否定語の検出（前後の文脈を考慮）
    for neg_word in negation_words:
        if neg_word in text_lower:
            # 否定語の前後にある感情語を反転
            pattern = rf'.{{0,20}}{neg_word}.{{0,20}}'
            matches = re.findall(pattern, text_lower)
            for match in matches:
                # ポジティブな単語が否定語の近くにある場合、スコアを下げる
                for pos_word in very_positive_words + positive_words:
                    if pos_word in match:
                        score -= 1.5
                        break
                # ネガティブな単語が否定語の近くにある場合、スコアを上げる
                for neg_word2 in very_negative_words + negative_words:
                    if neg_word2 in match and neg_word2 != neg_word:
                        score += 1.0
                        break
    
    # 強調語の検出（感情語の近くにある場合、重みを増やす）
    for intensifier in intensifiers:
        if intensifier in text_lower:
            pattern = rf'{intensifier}.{{0,10}}'
            matches = re.findall(pattern, text_lower)
            for match in matches:
                for pos_word in very_positive_words + positive_words:
                    if pos_word in match:
                        score += 0.5
                        break
                for neg_word in very_negative_words + negative_words:
                    if neg_word in match:
                        score -= 0.5
                        break
    
    # 感嘆符の影響
    exclamation_count = text.count('!') + text.count('！')
    if exclamation_count > 0:
        if positive_count > negative_count:
            score += min(exclamation_count * 0.5, 1.5)
        elif negative_count > positive_count:
            score -= min(exclamation_count * 0.5, 1.5)
    
    # 疑問符の影響（ネガティブな文脈で使われることが多い）
    question_count = text.count('?') + text.count('？')
    if question_count > 0 and negative_count > positive_count:
        score -= min(question_count * 0.3, 1.0)
    
    # 絵文字の影響
    positive_emojis = ['😊', '😄', '😃', '😁', '😆', '😍', '🥰', '😘', '🤗', '😎', '🤩', '😇', '🙂', '😉', '😋', '😌', '💕', '💖', '💗', '💓', '💞', '❤️', '🧡', '💛', '💚', '💙', '💜', '🤍', '💯', '✨', '🌟', '⭐', '🎉', '🎊', '🎈', '🎁', '🏆', '🥇', '🥈', '🥉']
    negative_emojis = ['😢', '😭', '😰', '😨', '😱', '😞', '😟', '😠', '😡', '🤬', '😤', '😪', '😴', '😵', '🤢', '🤮', '😷', '🤒', '🤕', '💔', '💀', '☠️', '💢', '💥', '💣', '💤']
    
    positive_emoji_count = sum(1 for emoji in positive_emojis if emoji in text)
    negative_emoji_count = sum(1 for emoji in negative_emojis if emoji in text)
    
    if positive_emoji_count > 0:
        score += min(positive_emoji_count * 0.8, 2.0)
    if negative_emoji_count > 0:
        score -= min(negative_emoji_count * 0.8, 2.0)
    
    # テキストの長さによる正規化（緩和）
    text_length = len(text)
    if text_length > 0:
        # 長いテキストでも感情が薄れないように調整
        normalization_factor = 1 + (text_length / 3000)  # 3000文字で2倍に
        score = score / normalization_factor
    
    # スコアから感情レベル（1～5）に変換
    # スコア範囲を5段階に分割
    if score >= 3.0:
        return 5  # 非常にポジティブ
    elif score >= 1.0:
        return 4  # ポジティブ
    elif score >= -1.0:
        return 3  # ニュートラル
    elif score >= -3.0:
        return 2  # ネガティブ
    else:
        return 1  # 非常にネガティブ

def get_emotion_info(level: int) -> Dict[str, any]:
    """
    感情レベルから情報を取得
    """
    emotion_map = {
        1: {
            'label': '非常にネガティブ',
            'emoji': '😭',
            'description': 'とても落ち込んでいます'
        },
        2: {
            'label': 'ネガティブ',
            'emoji': '😢',
            'description': '少し落ち込んでいます'
        },
        3: {
            'label': 'ニュートラル',
            'emoji': '😐',
            'description': '普通の気分です'
        },
        4: {
            'label': 'ポジティブ',
            'emoji': '🙂',
            'description': '良い気分です'
        },
        5: {
            'label': '非常にポジティブ',
            'emoji': '😊',
            'description': 'とても良い気分です'
        }
    }
    
    return emotion_map.get(level, emotion_map[3])

def main():
    """メイン処理"""
    try:
        # Windows環境でのエンコーディング設定
        if sys.platform == 'win32':
            # stdin/stdoutをUTF-8で再設定
            if hasattr(sys.stdin, 'buffer'):
                sys.stdin = io.TextIOWrapper(sys.stdin.buffer, encoding='utf-8')
            if hasattr(sys.stdout, 'buffer'):
                sys.stdout = io.TextIOWrapper(sys.stdout.buffer, encoding='utf-8', errors='replace')
        
        # 標準入力からJSONを読み込む
        input_text = sys.stdin.read()
        input_data = json.loads(input_text)
        text = input_data.get('text', '')
        
        # 感情分析を実行
        emotion_level = analyze_emotion(text)
        
        # 感情情報を取得
        emotion_info = get_emotion_info(emotion_level)
        
        # 結果をJSONで出力
        result = {
            'emotion_level': emotion_level,
            'emotion_label': emotion_info['label'],
            'emotion_emoji': emotion_info['emoji'],
            'emotion_description': emotion_info['description'],
            'status': 'success'
        }
        
        output_json = json.dumps(result, ensure_ascii=False)
        # Windows環境での出力
        if sys.platform == 'win32':
            sys.stdout.buffer.write(output_json.encode('utf-8'))
            sys.stdout.buffer.flush()
        else:
            print(output_json)
        
    except Exception as e:
        error_result = {
            'emotion_level': 3,
            'emotion_label': 'ニュートラル',
            'emotion_emoji': '😐',
            'emotion_description': 'エラーが発生しました',
            'status': 'error',
            'error': str(e)
        }
        output_json = json.dumps(error_result, ensure_ascii=False)
        if sys.platform == 'win32':
            sys.stdout.buffer.write(output_json.encode('utf-8'))
            sys.stdout.buffer.flush()
        else:
            print(output_json)
        sys.exit(1)

if __name__ == '__main__':
    main()
