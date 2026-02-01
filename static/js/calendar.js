// カレンダー機能

document.addEventListener('DOMContentLoaded', function() {
    const today = new Date();
    const currentMonth = today.getMonth();
    const currentYear = today.getFullYear();
    
    renderCalendar(currentYear, currentMonth);
});

function renderCalendar(year, month) {
    const firstDay = new Date(year, month, 1);
    const lastDay = new Date(year, month + 1, 0);
    const daysInMonth = lastDay.getDate();
    const startingDayOfWeek = firstDay.getDay();
    
    const calendar = document.getElementById('calendar');
    if (!calendar) return;
    
    calendar.innerHTML = '';
    
    // 曜日ヘッダー
    const weekdays = ['日', '月', '火', '水', '木', '金', '土'];
    weekdays.forEach(day => {
        const header = document.createElement('div');
        header.className = 'calendar-header';
        header.textContent = day;
        calendar.appendChild(header);
    });
    
    // 空のセル（月初めの空白）
    for (let i = 0; i < startingDayOfWeek; i++) {
        const emptyDay = document.createElement('div');
        emptyDay.className = 'calendar-day empty';
        calendar.appendChild(emptyDay);
    }
    
    // 日付セル
    const today = new Date();
    for (let day = 1; day <= daysInMonth; day++) {
        const dayElement = document.createElement('div');
        dayElement.className = 'calendar-day';
        dayElement.textContent = day;
        
        const dateStr = `${year}-${String(month + 1).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
        
        // 今日かどうか
        if (year === today.getFullYear() && month === today.getMonth() && day === today.getDate()) {
            dayElement.classList.add('today');
        }
        
        // 日記があるかどうか（サーバー側からデータを取得）
        if (window.diariesByDate && window.diariesByDate[dateStr]) {
            dayElement.classList.add('has-diary');
        }
        
        // クリックイベント
        dayElement.addEventListener('click', function() {
            window.location.href = `/diary/form?date=${dateStr}`;
        });
        
        calendar.appendChild(dayElement);
    }
}

function getEmotionClass(score) {
    if (score > 0.3) return 'emotion-positive';
    if (score < -0.3) return 'emotion-negative';
    return 'emotion-neutral';
}

function formatEmotionScore(score) {
    if (score > 0.3) return `😊 ポジティブ (${score.toFixed(2)})`;
    if (score < -0.3) return `😢 ネガティブ (${score.toFixed(2)})`;
    return `😐 ニュートラル (${score.toFixed(2)})`;
}
