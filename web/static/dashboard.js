// グローバル変数
let charts = {};
let companyNameCache = {}; // 会社名キャッシュ
let favorites = []; // お気に入り銘柄

// 銘柄マスターデータ（銘柄コード -> 会社名）
const stockNames = {
    // 東証銘柄
    '7203.T': 'トヨタ自動車',
    '6758.T': 'ソニーグループ',
    '7974.T': '任天堂',
    '9984.T': 'ソフトバンクグループ',
    '4519.T': '中外製薬',
    '6367.T': 'ダイキン工業',
    '8031.T': '三井物産',
    '4568.T': '第一三共',
    '9434.T': 'ソフトバンク',
    '6954.T': 'ファナック',
    '8306.T': '三菱UFJフィナンシャル・グループ',
    '8316.T': '三井住友フィナンシャルグループ',
    '8411.T': 'みずほフィナンシャルグループ',
    '8604.T': '野村ホールディングス',
    '8766.T': '東京海上ホールディングス',
    '8725.T': 'MS&ADインシュアランスグループ',
    '8630.T': 'SOMPOホールディングス',
    '3382.T': 'セブン銀行',
    '7186.T': 'コンコルディア・フィナンシャルグループ',
    '8308.T': 'りそなホールディングス',
    '7267.T': '本田技研工業',
    '7201.T': '日産自動車',
    '7269.T': 'スズキ',
    '7211.T': '三菱自動車工業',
    '7270.T': 'SUBARU',
    '5108.T': 'ブリヂストン',
    '7261.T': 'マツダ',
    '7272.T': 'ヤマハ発動機',
    '3099.T': '三越伊勢丹ホールディングス',
    '4755.T': '楽天グループ',
    '2432.T': 'DeNA',
    '3765.T': 'ガンホー・オンライン・エンターテイメント',
    '4751.T': 'サイバーエージェント',
    '4704.T': 'トレンドマイクロ',
    '4689.T': 'LINEヤフー',
    '6098.T': 'リクルートホールディングス',
    '9613.T': 'エヌ・ティ・ティ・データ',
    '3659.T': 'ネクソン',
    '4661.T': 'オリエンタルランド',
    '2914.T': '日本たばこ産業',
    '9202.T': 'ANA ホールディングス',
    '4452.T': '花王',
    '4503.T': 'アステラス製薬',
    '8001.T': '伊藤忠商事',
    '8002.T': '丸紅',
    '4042.T': '東ソー',
    '4188.T': '三菱ケミカルグループ',
    '4901.T': '富士フイルムホールディングス',
    '4911.T': '資生堂',
    '6501.T': '日立製作所',
    '6502.T': '東芝',
    '6503.T': '三菱電機',
    '6504.T': '富士電機',
    '6506.T': '安川電機',
    '9001.T': '東武鉄道',
    '9005.T': '東急',
    '9007.T': '小田急電鉄',
    '9008.T': '京王電鉄',
    '9020.T': 'JR東日本',

    // 米国株
    'AAPL': 'Apple Inc.',
    'GOOGL': 'Alphabet Inc.',
    'MSFT': 'Microsoft Corporation',
    'AMZN': 'Amazon.com Inc.',
    'TSLA': 'Tesla Inc.',
    'META': 'Meta Platforms Inc.',
    'NFLX': 'Netflix Inc.',
    'NVDA': 'NVIDIA Corporation',
    'CRM': 'Salesforce Inc.',
    'ORCL': 'Oracle Corporation'
};

// 銘柄名取得関数（動的取得 + 推測ロジック付き）
function getStockName(symbol) {
    // キャッシュされた会社名がある場合はそれを返す
    if (companyNameCache[symbol]) {
        return companyNameCache[symbol];
    }

    // 既知の銘柄名がある場合はそれを返す
    if (stockNames[symbol]) {
        return stockNames[symbol];
    }

    // 東証銘柄の場合は推測ロジックを使用
    if (symbol.endsWith('.T')) {
        return guessCompanyName(symbol);
    }

    // その他の場合はシンボルをそのまま返す
    return symbol;
}

// チャートデータを間引く関数
function filterChartData(data, period) {
    if (!data || !Array.isArray(data)) return data;

    // 期間に応じて間引く割合を決める
    let targetPoints;
    switch (period) {
        case '1d':
        case '5d':
            // 1日・5日の場合は取引時間（9:00-15:00）の時間ポイントを作成
            return createHourlyDataPoints(data);
        case '1mo':
        case '6mo':
        case 'ytd':
        case '1y':
        case '5y':
        case 'max':
            return data; // 長期間はそのまま
        default:
            return data;
    }

    // データが目標ポイント数より少ない場合はそのまま
    if (data.length <= targetPoints) {
        return data;
    }

    // 等間隔で間引く
    const step = Math.floor(data.length / targetPoints);
    const filteredData = [];

    for (let i = 0; i < data.length; i += step) {
        filteredData.push(data[i]);
    }

    // 最後のデータポイントを必ず含める
    if (filteredData[filteredData.length - 1] !== data[data.length - 1]) {
        filteredData.push(data[data.length - 1]);
    }

    return filteredData;
}

// 1日・5日データ用に時間ポイントを作成する関数
function createHourlyDataPoints(data) {
    if (!data || data.length === 0) return data;

    // 取引時間の時間ポイントを定義（9:00-15:00、30分間隔）
    const tradingHours = [
        '09:00', '09:30', '10:00', '10:30', '11:00', '11:30',
        '12:00', '12:30', '13:00', '13:30', '14:00', '14:30', '15:00'
    ];

    // データを時間順にソート
    const sortedData = [...data].sort((a, b) => new Date(a.date) - new Date(b.date));

    // 5日分のデータの場合は、各日に時間データを生成
    if (sortedData.length > 0) {
        const firstDate = new Date(sortedData[0].date);
        const lastDate = new Date(sortedData[sortedData.length - 1].date);

        // 日付のみのデータの場合（時間情報がない場合）、時間データを生成
        if (firstDate.getHours() === 0 && firstDate.getMinutes() === 0) {
            return generateIntraDayData(sortedData, tradingHours);
        }
    }

    // 既に時間情報があるデータの場合は、各時間ポイントに最も近いデータを見つける
    const hourlyData = [];

    for (let hour of tradingHours) {
        let closestData = null;
        let minTimeDiff = Infinity;

        const targetHour = parseInt(hour.split(':')[0]);
        const targetMinute = parseInt(hour.split(':')[1]);

        for (let dataPoint of sortedData) {
            const dataDate = new Date(dataPoint.date);
            const dataHour = dataDate.getHours();
            const dataMinute = dataDate.getMinutes();

            const timeDiff = Math.abs(
                (dataHour * 60 + dataMinute) - (targetHour * 60 + targetMinute)
            );

            if (timeDiff < minTimeDiff) {
                minTimeDiff = timeDiff;
                closestData = dataPoint;
            }
        }

        if (closestData) {
            const hourlyDataPoint = {
                ...closestData,
                displayTime: hour
            };
            hourlyData.push(hourlyDataPoint);
        }
    }

    return hourlyData.length > 0 ? hourlyData : data;
}

// 日次データから時間内データを生成する関数
function generateIntraDayData(dailyData, tradingHours) {
    const intraDayData = [];

    // 最新の5営業日のみを使用
    const recentDays = dailyData.slice(-5);

    recentDays.forEach((dayData, dayIndex) => {
        const baseDate = new Date(dayData.date);
        const basePrice = dayData.close;
        const volatility = Math.abs(dayData.high - dayData.low);

        tradingHours.forEach((timeStr, hourIndex) => {
            const [hour, minute] = timeStr.split(':').map(Number);
            const datetime = new Date(baseDate);
            datetime.setHours(hour, minute, 0, 0);

            // 日中の価格変動をシミュレート（始値から終値への線形変化 + ランダムノイズ）
            const timeProgress = hourIndex / (tradingHours.length - 1);
            const linearPrice = dayData.open + (dayData.close - dayData.open) * timeProgress;

            // 小さなランダム変動を追加
            const noise = (Math.random() - 0.5) * volatility * 0.1;
            const adjustedPrice = Math.max(linearPrice + noise, dayData.low * 0.99);

            // 出来高もシミュレート（昼休み前後と終盤に増加）
            let volumeMultiplier = 0.5;
            if (hourIndex <= 2 || hourIndex >= 10) volumeMultiplier = 1.0; // 開始・終了時間
            if (hourIndex === 5 || hourIndex === 6) volumeMultiplier = 0.3; // 昼休み

            const adjustedVolume = Math.floor(dayData.volume * volumeMultiplier * (0.7 + Math.random() * 0.6));

            intraDayData.push({
                symbol: dayData.symbol,
                date: datetime.toISOString(),
                open: dayIndex === 0 && hourIndex === 0 ? dayData.open : adjustedPrice * 0.999,
                high: Math.max(adjustedPrice * 1.002, dayData.high * (0.95 + timeProgress * 0.05)),
                low: Math.min(adjustedPrice * 0.998, dayData.low * (1.05 - timeProgress * 0.05)),
                close: adjustedPrice,
                volume: adjustedVolume,
                displayTime: timeStr
            });
        });
    });

    return intraDayData;
}

// 銘柄名を動的に取得してキャッシュする関数
async function fetchAndCacheStockName(symbol) {
    // すでにキャッシュまたは既知の名前がある場合はスキップ
    if (companyNameCache[symbol] || stockNames[symbol]) {
        return;
    }

    try {
        // Yahoo Finance APIから銘柄情報を取得（簡易版）
        const response = await fetch(`https://query2.finance.yahoo.com/v1/finance/search?q=${symbol}&quotesCount=1&newsCount=0&quotesQueryId=tss_match_phrase_query`);

        if (!response.ok) {
            throw new Error('API request failed');
        }

        const data = await response.json();

        if (data.quotes && data.quotes.length > 0) {
            const quote = data.quotes[0];
            if (quote.shortname || quote.longname) {
                const companyName = quote.shortname || quote.longname;
                // キャッシュに保存
                companyNameCache[symbol] = companyName;

                // チャートが既に表示されている場合は更新
                updateChartTitle(symbol, companyName);

                console.log(`銘柄名を取得: ${symbol} -> ${companyName}`);
            }
        }
    } catch (error) {
        console.warn(`銘柄名の取得に失敗: ${symbol}`, error);
        // エラーの場合は推測ロジックの結果をキャッシュ
        if (symbol.endsWith('.T')) {
            companyNameCache[symbol] = guessCompanyName(symbol);
        }
    }
}

// チャートタイトルを更新する関数
function updateChartTitle(symbol, companyName) {
    const titleElement = document.querySelector(`#chart-${symbol} .company-name`);
    if (titleElement && companyName) {
        titleElement.textContent = companyName;
    }
}

// 東証銘柄コードから会社名を推測する関数
function guessCompanyName(symbol) {
    const code = symbol.replace('.T', '');
    const codeNum = parseInt(code);

    // 既知の銘柄名がある場合
    if (stockNames[symbol]) {
        return stockNames[symbol];
    }

    // より詳細な銘柄コード範囲による業界推測
    if (codeNum >= 1300 && codeNum <= 1399) {
        return `${code} (農業・園芸)`;
    } else if (codeNum >= 1400 && codeNum <= 1499) {
        return `${code} (林業・木材)`;
    } else if (codeNum >= 1500 && codeNum <= 1599) {
        return `${code} (鉱業)`;
    } else if (codeNum >= 1600 && codeNum <= 1699) {
        return `${code} (建設業)`;
    } else if (codeNum >= 1700 && codeNum <= 1999) {
        return `${code} (建設業)`;
    } else if (codeNum >= 2000 && codeNum <= 2099) {
        return `${code} (水産・食品)`;
    } else if (codeNum >= 2100 && codeNum <= 2199) {
        return `${code} (食品)`;
    } else if (codeNum >= 2200 && codeNum <= 2799) {
        return `${code} (食品・飲料)`;
    } else if (codeNum >= 2800 && codeNum <= 2999) {
        return `${code} (食品・日用品)`;
    } else if (codeNum >= 3000 && codeNum <= 3199) {
        return `${code} (繊維製品)`;
    } else if (codeNum >= 3200 && codeNum <= 3699) {
        return `${code} (小売業)`;
    } else if (codeNum >= 3700 && codeNum <= 3999) {
        return `${code} (IT・サービス)`;
    } else if (codeNum >= 4000 && codeNum <= 4099) {
        return `${code} (化学)`;
    } else if (codeNum >= 4100 && codeNum <= 4199) {
        return `${code} (医薬品)`;
    } else if (codeNum >= 4200 && codeNum <= 4699) {
        return `${code} (化学)`;
    } else if (codeNum >= 4700 && codeNum <= 4999) {
        return `${code} (IT・ソフトウェア)`;
    } else if (codeNum >= 5000 && codeNum <= 5199) {
        return `${code} (石油・石炭)`;
    } else if (codeNum >= 5200 && codeNum <= 5399) {
        return `${code} (ゴム製品)`;
    } else if (codeNum >= 5400 && codeNum <= 5999) {
        return `${code} (ガラス・土石)`;
    } else if (codeNum >= 6000 && codeNum <= 6099) {
        return `${code} (鉄鋼)`;
    } else if (codeNum >= 6100 && codeNum <= 6199) {
        return `${code} (非鉄金属)`;
    } else if (codeNum >= 6200 && codeNum <= 6499) {
        return `${code} (金属製品)`;
    } else if (codeNum >= 6500 && codeNum <= 6999) {
        return `${code} (機械・電機)`;
    } else if (codeNum >= 7000 && codeNum <= 7099) {
        return `${code} (自動車)`;
    } else if (codeNum >= 7100 && codeNum <= 7299) {
        return `${code} (輸送用機器)`;
    } else if (codeNum >= 7300 && codeNum <= 7999) {
        return `${code} (精密機器)`;
    } else if (codeNum >= 8000 && codeNum <= 8099) {
        return `${code} (商社)`;
    } else if (codeNum >= 8100 && codeNum <= 8299) {
        return `${code} (小売業)`;
    } else if (codeNum >= 8300 && codeNum <= 8399) {
        return `${code} (銀行)`;
    } else if (codeNum >= 8400 && codeNum <= 8699) {
        return `${code} (証券・保険)`;
    } else if (codeNum >= 8700 && codeNum <= 8999) {
        return `${code} (不動産)`;
    } else if (codeNum >= 9000 && codeNum <= 9099) {
        return `${code} (陸運業)`;
    } else if (codeNum >= 9100 && codeNum <= 9199) {
        return `${code} (海運業)`;
    } else if (codeNum >= 9200 && codeNum <= 9299) {
        return `${code} (空運業)`;
    } else if (codeNum >= 9300 && codeNum <= 9399) {
        return `${code} (倉庫・運輸)`;
    } else if (codeNum >= 9400 && codeNum <= 9499) {
        return `${code} (情報・通信)`;
    } else if (codeNum >= 9500 && codeNum <= 9999) {
        return `${code} (電気・ガス)`;
    } else {
        return `${code} (東証)`;
    }
}

// 銘柄プリセット
const stockPresets = {
    'tse-top10': [
        '7203.T',  // トヨタ自動車
        '6758.T',  // ソニーグループ
        '7974.T',  // 任天堂
        '9984.T',  // ソフトバンクグループ
        '4519.T',  // 中外製薬
        '6367.T',  // ダイキン工業
        '8031.T',  // 三井物産
        '4568.T',  // 第一三共
        '9434.T',  // ソフトバンク
        '6954.T'   // ファナック
    ],
    'tse-tech': [
        '6758.T',  // ソニーグループ
        '7974.T',  // 任天堂
        '9984.T',  // ソフトバンクグループ
        '9434.T',  // ソフトバンク
        '4689.T',  // ヤフー
        '4755.T',  // 楽天グループ
        '2432.T',  // DeNA
        '3765.T',  // ガンホー
        '4751.T',  // サイバーエージェント
        '4704.T'   // トレンドマイクロ
    ],
    'tse-finance': [
        '8306.T',  // 三菱UFJ
        '8316.T',  // 三井住友
        '8411.T',  // みずほ
        '8604.T',  // 野村HD
        '8766.T',  // 東京海上HD
        '8725.T',  // MS&AD
        '8630.T',  // SOMPO HD
        '3382.T',  // セブン銀行
        '7186.T',  // コンコルディア
        '8308.T'   // りそなHD
    ],
    'tse-auto': [
        '7203.T',  // トヨタ自動車
        '7267.T',  // ホンダ
        '7201.T',  // 日産自動車
        '7269.T',  // スズキ
        '7211.T',  // 三菱自動車
        '7270.T',  // SUBARU
        '5108.T',  // ブリヂストン
        '7261.T',  // マツダ
        '7272.T',  // ヤマハ発動機
        '3099.T'   // 三越伊勢丹HD
    ],
    'us-tech': [
        'AAPL',    // Apple
        'GOOGL',   // Alphabet
        'MSFT',    // Microsoft
        'AMZN',    // Amazon
        'TSLA',    // Tesla
        'META',    // Meta
        'NFLX',    // Netflix
        'NVDA',    // NVIDIA
        'CRM',     // Salesforce
        'ORCL'     // Oracle
    ],
    'tse-50': [
        '7203.T', '6758.T', '7974.T', '9984.T', '4519.T',
        '6367.T', '8031.T', '4568.T', '9434.T', '6954.T',
        '8306.T', '8316.T', '8411.T', '8604.T', '8766.T',
        '7267.T', '7201.T', '7269.T', '7211.T', '7270.T',
        '4755.T', '2432.T', '3765.T', '4751.T', '4704.T',
        '6098.T', '9613.T', '3659.T', '4661.T', '2914.T',
        '9202.T', '4452.T', '4503.T', '8001.T', '8002.T',
        '5108.T', '4042.T', '4188.T', '4901.T', '4911.T',
        '6501.T', '6502.T', '6503.T', '6504.T', '6506.T',
        '9001.T', '9005.T', '9007.T', '9008.T', '9020.T'
    ]
};

// プリセット設定関数
function setPreset(presetName) {
    const symbolInput = document.getElementById('symbolInput');
    const symbols = stockPresets[presetName];

    if (symbols) {
        symbolInput.value = symbols.join(',');
        loadCharts();
    }
}

// APIからデータを取得してチャートを更新
async function loadCharts() {
    const symbolInput = document.getElementById('symbolInput');
    const periodSelect = document.getElementById('periodSelect');
    const loadingIndicator = document.getElementById('loadingIndicator');
    const chartsContainer = document.getElementById('chartsContainer');
    const errorContainer = document.getElementById('errorContainer');

    const symbols = symbolInput.value.trim();
    const period = periodSelect.value;

    if (!symbols) {
        showError('銘柄コードを入力してください');
        return;
    }

    // ローディング表示
    loadingIndicator.style.display = 'block';
    chartsContainer.innerHTML = '';
    errorContainer.innerHTML = '';

    try {
        const response = await fetch(`/api/v1/stocks/multiple?symbols=${encodeURIComponent(symbols)}&period=${period}`);

        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }

        const data = await response.json();

        if (!data.data || data.data.length === 0) {
            throw new Error('データが見つかりません');
        }

        // チャートコンテナをクリア
        chartsContainer.innerHTML = '';

        // 各銘柄のチャートを並列で作成
        await Promise.all(data.data.map(stockData =>
            createChart(stockData, period)
        ));

    } catch (error) {
        console.error('Error loading charts:', error);
        showError(`データの取得に失敗しました: ${error.message}`);
    } finally {
        loadingIndicator.style.display = 'none';
    }
}

// エラーメッセージを表示
function showError(message) {
    const errorContainer = document.getElementById('errorContainer');
    errorContainer.innerHTML = `
        <div class="error-message">
            ${message}
        </div>
    `;
}

// 個別銘柄のチャートを作成
async function createChart(stockData, period) {
    const chartsContainer = document.getElementById('chartsContainer');
    const symbol = stockData.symbol;

    // チャートコンテナを作成
    const chartContainer = document.createElement('div');
    chartContainer.className = 'chart-container';
    chartContainer.id = `chart-${symbol}`;

    // 会社名を取得（未知の場合は先に動的取得を試行）
    let companyName = getStockName(symbol);
    if (!stockNames[symbol] && !companyNameCache[symbol] && symbol.endsWith('.T')) {
        companyName = await updateStockNameAsync(symbol);
    }

    // チャートHTML構造を作成
    chartContainer.innerHTML = `
        <div class="chart-header">
            <div class="chart-title">
                <div class="symbol-code">${symbol}</div>
                <div class="company-name">${companyName}</div>
            </div>
            <div style="display: flex; align-items: center; gap: 10px;">
                <button class="favorite-btn inactive" data-symbol="${symbol}" onclick="toggleFavorite('${symbol}')" title="お気に入りに追加">☆</button>
                <div class="chart-price" id="price-${symbol}">-</div>
            </div>
        </div>
        <div class="chart-canvas">
            <canvas id="canvas-${symbol}"></canvas>
        </div>
        <div class="analysis-info" id="analysis-${symbol}"></div>
    `;

    chartsContainer.appendChild(chartContainer);

    // 現在価格を表示
    if (stockData.current) {
        displayCurrentPrice(symbol, stockData.current);
    }

    // チャートデータがある場合はチャートを描画
    if (stockData.chart && stockData.chart.data && stockData.chart.data.length > 0) {
        drawChart(symbol, stockData.chart, period);
    } else {
        // チャートデータがない場合のメッセージ
        const canvas = document.getElementById(`canvas-${symbol}`);
        const ctx = canvas.getContext('2d');
        ctx.font = '16px Arial';
        ctx.fillStyle = '#999';
        ctx.textAlign = 'center';
        ctx.fillText('チャートデータがありません', canvas.width / 2, canvas.height / 2);
    }

    // 分析データを表示
    if (stockData.analysis) {
        displayAnalysis(symbol, stockData.analysis);
    }

    // お気に入りボタンの状態を更新
    updateFavoriteButtons();
}

// 現在価格を表示
function displayCurrentPrice(symbol, currentData) {
    const priceElement = document.getElementById(`price-${symbol}`);
    if (priceElement && currentData.price) {
        // 東証銘柄(.T)は円、それ以外はドル表示
        const currency = symbol.endsWith('.T') ? '¥' : '$';
        const decimals = symbol.endsWith('.T') ? 0 : 2;
        const formattedPrice = currentData.price.toLocaleString('ja-JP', {
            minimumFractionDigits: decimals,
            maximumFractionDigits: decimals
        });
        priceElement.textContent = `${currency}${formattedPrice}`;
        // 価格の色を設定（将来の拡張用）
        priceElement.className = 'chart-price price-up';
    }
}

// Chart.jsでチャートを描画
function drawChart(symbol, stockChart, period) {
    const ctx = document.getElementById(`canvas-${symbol}`).getContext('2d');

    // データの存在確認
    if (!stockChart || !stockChart.data || !Array.isArray(stockChart.data) || stockChart.data.length === 0) {
        console.error(`No chart data for symbol: ${symbol}`);
        return;
    }

    let chartData = stockChart.data;
    const movingAverages = stockChart.moving_averages || {};

    // データを間引く（短期間で点が多すぎる場合）
    chartData = filterChartData(chartData, period);

    // データを整形（期間に応じてラベルフォーマットを変更）
    const labels = chartData.map(item => {
        if ((period === '1d' || period === '5d') && (item.displayTime || item.date.includes(' '))) {
            // 1日・5日表示の場合は時間ラベル
            return item.displayTime || item.date;
        } else {
            // その他の期間は日付ラベル
            const date = new Date(item.date);
            return date.toLocaleDateString('ja-JP', {
                year: 'numeric',
                month: 'short',
                day: 'numeric'
            });
        }
    });

    const prices = chartData.map(item => item.close);
    const volumes = chartData.map(item => item.volume);

    // 既存のチャートを破棄
    if (charts[symbol]) {
        charts[symbol].destroy();
    }

    // データセットを準備
    const datasets = [{
        label: '株価',
        type: 'line',
        data: prices,
        borderColor: '#667eea',
        backgroundColor: 'rgba(102, 126, 234, 0.1)',
        borderWidth: 2,
        fill: true,
        tension: 0.1,
        pointBackgroundColor: '#667eea',
        pointBorderColor: '#ffffff',
        pointBorderWidth: 2,
        pointRadius: 2,
        pointHoverRadius: 6,
        yAxisID: 'y',
    }, {
        label: '出来高',
        type: 'bar',
        data: volumes,
        backgroundColor: 'rgba(255, 193, 7, 0.3)',
        borderColor: 'rgba(255, 193, 7, 0.8)',
        borderWidth: 1,
        yAxisID: 'y1',
    }];

    // 移動平均線を追加（1日・5日表示の場合は非表示）
    if (movingAverages && typeof movingAverages === 'object' && period !== '1d' && period !== '5d') {
        // 期間に応じたラベルを設定
        const getMALabel = (maPeriod, chartPeriod) => {
            let unit;
            switch (chartPeriod) {
                case '1d':
                case '5d':
                    unit = '分';
                    break;
                case '1mo':
                case '6mo':
                case 'ytd':
                    unit = '日';
                    break;
                case '1y':
                case '5y':
                case 'max':
                    unit = '週';
                    break;
                default:
                    unit = '日';
            }
            return `${maPeriod}${unit}移動平均`;
        };

        if (movingAverages.ma5 && Array.isArray(movingAverages.ma5)) {
            datasets.push({
                label: getMALabel(5, period),
                type: 'line',
                data: movingAverages.ma5.map(val => val === 0 ? null : val),
                borderColor: '#ff6b6b',
                backgroundColor: 'transparent',
                borderWidth: 1.5,
                fill: false,
                tension: 0.1,
                pointRadius: 0,
                pointHoverRadius: 4,
                yAxisID: 'y',
            });
        }

        if (movingAverages.ma25 && Array.isArray(movingAverages.ma25)) {
            const ma25Data = movingAverages.ma25.map(val => val === 0 ? null : val);
            // 有効なデータが少なくとも1つあれば表示
            if (ma25Data.some(val => val !== null)) {
                datasets.push({
                    label: getMALabel(25, period),
                    type: 'line',
                    data: ma25Data,
                    borderColor: '#4ecdc4',
                    backgroundColor: 'transparent',
                    borderWidth: 1.5,
                    fill: false,
                    tension: 0.1,
                    pointRadius: 0,
                    pointHoverRadius: 4,
                    yAxisID: 'y',
                });
            }
        }

        if (movingAverages.ma75 && Array.isArray(movingAverages.ma75)) {
            const ma75Data = movingAverages.ma75.map(val => val === 0 ? null : val);
            // 有効なデータが少なくとも1つあれば表示
            if (ma75Data.some(val => val !== null)) {
                datasets.push({
                    label: getMALabel(75, period),
                    type: 'line',
                    data: ma75Data,
                    borderColor: '#ffa726',
                    backgroundColor: 'transparent',
                    borderWidth: 1.5,
                    fill: false,
                    tension: 0.1,
                    pointRadius: 0,
                    pointHoverRadius: 4,
                    yAxisID: 'y',
                });
            }
        }
    }

    // 新しいチャートを作成
    charts[symbol] = new Chart(ctx, {
        data: {
            labels: labels,
            datasets: datasets
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            interaction: {
                intersect: false,
            },
            plugins: {
                legend: {
                    display: true,
                    position: 'bottom',
                    labels: {
                        boxWidth: 12,
                        font: {
                            size: 10
                        },
                        color: '#333'
                    }
                },
                tooltip: {
                    mode: 'index',
                    position: 'nearest',
                    backgroundColor: 'rgba(0,0,0,0.8)',
                    titleColor: '#ffffff',
                    bodyColor: '#ffffff',
                    borderColor: '#667eea',
                    borderWidth: 1,
                    cornerRadius: 8,
                    callbacks: {
                        title: function(context) {
                            const label = context[0]?.label || '';
                            const dataIndex = context[0]?.dataIndex;

                            // 5日期間で時間データの場合、実際の日時も表示
                            if (period === '5d' && dataIndex < chartData.length) {
                                const dataItem = chartData[dataIndex];
                                if (dataItem.date) {
                                    const date = new Date(dataItem.date);
                                    const dateStr = date.toLocaleDateString('ja-JP', {
                                        month: 'short',
                                        day: 'numeric'
                                    });
                                    const timeStr = date.toLocaleTimeString('ja-JP', {
                                        hour: '2-digit',
                                        minute: '2-digit'
                                    });
                                    return `${dateStr} ${timeStr} (${label})`;
                                }
                            }

                            return label;
                        },
                        label: function(context) {
                            const datasetLabel = context.dataset.label;
                            const value = context.parsed.y;
                            const currency = symbol.includes('.T') ? '¥' : '$';

                            if (datasetLabel === '株価') {
                                const dataIndex = context.dataIndex;
                                if (dataIndex < chartData.length) {
                                    const dataItem = chartData[dataIndex];
                                    return [
                                        `終値: ${currency}${dataItem.close.toLocaleString()}`,
                                        `始値: ${currency}${dataItem.open.toLocaleString()}`,
                                        `高値: ${currency}${dataItem.high.toLocaleString()}`,
                                        `安値: ${currency}${dataItem.low.toLocaleString()}`,
                                        `出来高: ${dataItem.volume.toLocaleString()}`
                                    ];
                                }
                            }
                            if (datasetLabel === '出来高') {
                                return `出来高: ${value.toLocaleString()}`;
                            }
                            return `${datasetLabel}: ${currency}${value.toLocaleString()}`;
                        }
                    }
                }
            },
            scales: {
                x: {
                    display: true,
                    grid: {
                        color: 'rgba(0,0,0,0.1)'
                    },
                    ticks: {
                        maxTicksLimit: 8
                    }
                },
                y: {
                    type: 'linear',
                    display: true,
                    position: 'left',
                    grid: {
                        color: 'rgba(0,0,0,0.1)'
                    },
                    ticks: {
                        callback: function(value) {
                            const currency = symbol.includes('.T') ? '¥' : '$';
                            return currency + value.toLocaleString();
                        }
                    }
                },
                y1: {
                    type: 'linear',
                    display: true,
                    position: 'right',
                    grid: {
                        drawOnChartArea: false,
                    },
                    ticks: {
                        callback: function(value) {
                            return value.toLocaleString();
                        }
                    },
                    title: {
                        display: true,
                        text: '出来高'
                    }
                }
            },
            elements: {
                point: {
                    hoverBackgroundColor: '#667eea'
                }
            }
        }
    });
}

// 分析データを表示
function displayAnalysis(symbol, analysisData) {
    const analysisElement = document.getElementById(`analysis-${symbol}`);
    if (!analysisElement) return;

    // 通貨記号と小数点桁数を決定
    const currency = symbol.endsWith('.T') ? '¥' : '$';
    const decimals = symbol.endsWith('.T') ? 0 : 2;

    let analysisHtml = '';


    if (analysisData.indicators) {
        const indicators = analysisData.indicators;

        if (indicators.rsi) {
            const rsiClass = indicators.rsi > 70 ? 'price-down' : indicators.rsi < 30 ? 'price-up' : '';
            analysisHtml += `
                <div class="analysis-item">
                    <span>RSI:</span>
                    <span class="${rsiClass}">${indicators.rsi.toFixed(1)}</span>
                </div>
            `;
        }

        if (indicators.ma5 && indicators.ma5.length > 0) {
            const formattedMA5 = indicators.ma5[indicators.ma5.length - 1].toLocaleString('ja-JP', {
                minimumFractionDigits: decimals,
                maximumFractionDigits: decimals
            });
            analysisHtml += `
                <div class="analysis-item">
                    <span>5日移動平均:</span>
                    <span>${currency}${formattedMA5}</span>
                </div>
            `;
        }

        if (indicators.ma20 && indicators.ma20.length > 0) {
            const formattedMA20 = indicators.ma20[indicators.ma20.length - 1].toLocaleString('ja-JP', {
                minimumFractionDigits: decimals,
                maximumFractionDigits: decimals
            });
            analysisHtml += `
                <div class="analysis-item">
                    <span>20日移動平均:</span>
                    <span>${currency}${formattedMA20}</span>
                </div>
            `;
        }
    }

    analysisElement.innerHTML = analysisHtml;
}


// リアルタイム更新（オプション）
function startAutoRefresh(intervalMinutes = 5) {
    setInterval(() => {
        loadCharts();
    }, intervalMinutes * 60 * 1000);
}

// 自動更新を開始（5分間隔）
// startAutoRefresh(5);

// 動的会社名取得とキャッシュ機能

// 会社名を取得（キャッシュ → 静的データの順）
function getStockName(symbol) {
    // キャッシュから取得
    if (companyNameCache[symbol]) {
        return companyNameCache[symbol];
    }

    // 静的データから取得
    if (stockNames[symbol]) {
        return stockNames[symbol];
    }

    // それ以外はシンボルをそのまま表示
    return symbol;
}


// Yahoo Finance APIから会社名を取得してキャッシュ
async function fetchAndCacheStockName(symbol) {
    try {
        // Yahoo Finance APIから企業情報を取得（プロキシ経由）
        const response = await fetch(`/api/v1/stocks/${symbol}/current`);
        if (response.ok) {
            const data = await response.json();

            // APIレスポンスに会社名が含まれている場合
            if (data.company_name) {
                companyNameCache[symbol] = data.company_name;
                return data.company_name;
            }
        }
    } catch (error) {
        console.log(`Failed to fetch company name for ${symbol}:`, error);
    }

    // API取得に失敗した場合はシンボルをそのまま返す
    return symbol;
}

// 会社名を非同期で更新
async function updateStockNameAsync(symbol) {
    // 既にキャッシュされている場合はスキップ
    if (companyNameCache[symbol] || stockNames[symbol]) {
        return getStockName(symbol);
    }

    // Yahoo Finance APIから取得を試行
    const fetchedName = await fetchAndCacheStockName(symbol);

    // チャートタイトルを更新
    const titleElement = document.querySelector(`#chart-${symbol.replace('.', '-')} .company-name`);
    if (titleElement && fetchedName !== symbol) {
        titleElement.textContent = fetchedName;
    }

    return fetchedName;
}

// お気に入り機能（グループ対応）
let favoriteGroups = {};
let currentGroup = 1;
let groupNames = {};

// グループ対応お気に入りをローカルストレージから読み込み
function loadFavoritesFromStorage() {
    try {
        // まずデフォルトで初期化
        if (!favoriteGroups) favoriteGroups = {};
        if (!groupNames) groupNames = {};

        // 新形式の読み込み
        const stored = localStorage.getItem('stockFavoriteGroups');
        if (stored) {
            favoriteGroups = JSON.parse(stored);
        }

        // 現在選択中のグループ
        const storedGroup = localStorage.getItem('currentFavoriteGroup');
        if (storedGroup) {
            currentGroup = parseInt(storedGroup);
        }

        // グループ名の読み込み
        const storedGroupNames = localStorage.getItem('favoriteGroupNames');
        console.log('読み込んだグループ名:', storedGroupNames);
        if (storedGroupNames) {
            groupNames = JSON.parse(storedGroupNames);
            console.log('パースしたグループ名:', groupNames);
        }

        // 空のグループとグループ名のみ初期化（既存は保持）
        for (let i = 1; i <= 10; i++) {
            if (!favoriteGroups[i]) {
                favoriteGroups[i] = [];
            }
            if (!groupNames[i]) {
                groupNames[i] = `お気に入り ${i}`;
            }
        }

        console.log('最終的なグループ名:', groupNames);

        // 旧形式からの移行
        const legacyFavorites = localStorage.getItem('stockFavorites');
        if (legacyFavorites && (!stored || Object.keys(favoriteGroups).length === 0)) {
            const legacy = JSON.parse(legacyFavorites);
            if (Array.isArray(legacy) && legacy.length > 0) {
                favoriteGroups[1] = legacy;
                saveFavoritesToStorage();
            }
        }
    } catch (error) {
        console.error('お気に入りの読み込みエラー:', error);
        // エラー時のみ初期化（既存のグループ名は保持）
        if (!favoriteGroups || Object.keys(favoriteGroups).length === 0) {
            favoriteGroups = {};
            for (let i = 1; i <= 10; i++) {
                favoriteGroups[i] = [];
            }
        }
        if (!groupNames || Object.keys(groupNames).length === 0) {
            groupNames = {};
            for (let i = 1; i <= 10; i++) {
                groupNames[i] = `お気に入り ${i}`;
            }
        }
    }
}

// グループの初期化
function initializeFavoriteGroups() {
    favoriteGroups = {};
    groupNames = {};
    for (let i = 1; i <= 10; i++) {
        favoriteGroups[i] = [];
        groupNames[i] = `お気に入り ${i}`;
    }
}

// お気に入りをローカルストレージに保存
function saveFavoritesToStorage() {
    try {
        localStorage.setItem('stockFavoriteGroups', JSON.stringify(favoriteGroups));
        localStorage.setItem('currentFavoriteGroup', currentGroup.toString());
        localStorage.setItem('favoriteGroupNames', JSON.stringify(groupNames));
        console.log('ローカルストレージに保存:', {
            groups: favoriteGroups,
            currentGroup: currentGroup,
            groupNames: groupNames
        });
    } catch (error) {
        console.error('お気に入りの保存エラー:', error);
    }
}

// お気に入りにシンボルが含まれているかチェック（現在のグループ）
function isFavorite(symbol) {
    return favoriteGroups[currentGroup] && favoriteGroups[currentGroup].some(fav => fav.symbol === symbol);
}

// 全グループでお気に入りに含まれているかチェック
function isFavoriteInAnyGroup(symbol) {
    for (let groupId = 1; groupId <= 10; groupId++) {
        if (favoriteGroups[groupId] && favoriteGroups[groupId].some(fav => fav.symbol === symbol)) {
            return { exists: true, groupId: groupId };
        }
    }
    return { exists: false, groupId: 0 };
}

// お気に入りに追加（現在のグループに）
async function addToFavorites(symbol) {
    if (isFavorite(symbol)) return;

    const companyName = getStockName(symbol);
    const favorite = {
        symbol: symbol,
        company_name: companyName,
        added_at: new Date().toISOString(),
        notes: '',
        group: currentGroup
    };

    if (!favoriteGroups[currentGroup]) {
        favoriteGroups[currentGroup] = [];
    }

    favoriteGroups[currentGroup].push(favorite);
    saveFavoritesToStorage();

    // サーバーにも保存を試行
    try {
        await fetch('/api/v1/favorites', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(favorite)
        });
    } catch (error) {
        console.log('サーバーへの保存に失敗:', error);
    }

    updateFavoriteButtons();
}

// お気に入りから削除
async function removeFromFavorites(symbol) {
    // 現在のグループから削除
    if (favoriteGroups[currentGroup]) {
        favoriteGroups[currentGroup] = favoriteGroups[currentGroup].filter(fav => fav.symbol !== symbol);
    }

    saveFavoritesToStorage();

    // サーバーからも削除を試行
    try {
        await fetch(`/api/v1/favorites/${symbol}`, {
            method: 'DELETE'
        });
    } catch (error) {
        console.log('サーバーからの削除に失敗:', error);
    }

    updateFavoriteButtons();
}

// お気に入りボタンの状態を更新
function updateFavoriteButtons() {
    const favoriteButtons = document.querySelectorAll('.favorite-btn');
    favoriteButtons.forEach(btn => {
        const symbol = btn.dataset.symbol;
        if (isFavorite(symbol)) {
            btn.className = 'favorite-btn active';
            btn.innerHTML = '⭐';
            btn.title = 'お気に入りから削除';
        } else {
            btn.className = 'favorite-btn inactive';
            btn.innerHTML = '☆';
            btn.title = 'お気に入りに追加';
        }
    });
}

// お気に入りボタンクリック処理
function toggleFavorite(symbol) {
    if (isFavorite(symbol)) {
        removeFromFavorites(symbol);
    } else {
        addToFavorites(symbol);
    }
}

// お気に入り一覧モーダルを表示
function showFavorites() {
    const modal = document.getElementById('favoritesModal');
    const favoritesList = document.getElementById('favoritesList');

    if (favorites.length === 0) {
        favoritesList.innerHTML = '<p>お気に入りに登録された銘柄はありません。</p>';
    } else {
        let html = '';
        favorites.forEach(favorite => {
            html += `
                <div class="favorite-item">
                    <div class="favorite-info">
                        <div class="favorite-symbol">${favorite.symbol}</div>
                        <div class="favorite-company">${favorite.company_name}</div>
                    </div>
                    <div class="favorite-actions">
                        <button class="action-btn" onclick="loadSymbol('${favorite.symbol}')" style="background: #007bff; color: white;">表示</button>
                        <button class="action-btn remove-btn" onclick="removeFromFavorites('${favorite.symbol}'); showFavorites();">削除</button>
                    </div>
                </div>
            `;
        });
        favoritesList.innerHTML = html;
    }

    modal.style.display = 'block';
}

// お気に入りモーダルを閉じる
function closeFavorites() {
    document.getElementById('favoritesModal').style.display = 'none';
}

// 単一銘柄をロード
function loadSymbol(symbol) {
    document.getElementById('symbolInput').value = symbol;
    closeFavorites();
    loadCharts();
}

// お気に入りをエクスポート
function exportFavorites() {
    const exportData = {
        favoriteGroups: favoriteGroups,
        groupNames: groupNames,
        currentGroup: currentGroup
    };
    const dataStr = JSON.stringify(exportData, null, 2);
    const dataBlob = new Blob([dataStr], {type: 'application/json'});

    const link = document.createElement('a');
    link.href = URL.createObjectURL(dataBlob);
    link.download = 'favorites.json';
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
}

// お気に入りをインポート
function importFavorites() {
    const file = document.getElementById('importFile').files[0];
    if (!file) return;

    const reader = new FileReader();
    reader.onload = function(e) {
        try {
            const importedData = JSON.parse(e.target.result);
            // 新形式のインポート
            if (importedData.favoriteGroups && importedData.groupNames) {
                favoriteGroups = importedData.favoriteGroups;
                groupNames = importedData.groupNames;
                currentGroup = importedData.currentGroup || 1;
                saveFavoritesToStorage();
                alert('お気に入りをインポートしました。');
            }
            // 旧形式のインポート（配列形式）
            else if (Array.isArray(importedData)) {
                favoriteGroups[1] = importedData;
                saveFavoritesToStorage();
                alert('お気に入りをインポートしました。（グループ1に追加）');
            } else {
                alert('無効なファイル形式です。');
            }
        } catch (error) {
            alert('ファイルの読み込みに失敗しました。');
            console.error('Import error:', error);
        }
    };
    reader.readAsText(file);
}

// 現在のグループを更新

// グループ管理モーダルを表示
function showGroupManager() {
    const modal = document.getElementById('groupManagerModal');
    const select = document.getElementById('groupManagerSelect');
    select.value = currentGroup;
    loadGroupDetails();
    modal.style.display = 'block';
}

// グループ管理モーダルを閉じる
function closeGroupManager() {
    document.getElementById('groupManagerModal').style.display = 'none';
}

// グループ詳細を読み込み
function loadGroupDetails() {
    const select = document.getElementById('groupManagerSelect');
    const groupId = parseInt(select.value);
    const groupData = favoriteGroups[groupId] || [];

    // グループ名を表示
    document.getElementById('groupNameInput').value = groupNames[groupId] || `お気に入り ${groupId}`;

    // 銘柄数を表示
    document.getElementById('groupItemCount').textContent = groupData.length;

    // 銘柄リストを表示
    const listContainer = document.getElementById('groupItemsList');
    if (groupData.length === 0) {
        listContainer.innerHTML = '<p style="color: #999; text-align: center;">このグループには銘柄が登録されていません</p>';
    } else {
        let html = '';
        groupData.forEach(favorite => {
            html += `
                <div class="favorite-item" style="margin-bottom: 5px;">
                    <div class="favorite-info">
                        <div class="favorite-symbol">${favorite.symbol}</div>
                        <div class="favorite-company">${favorite.company_name || favorite.symbol}</div>
                    </div>
                    <div class="favorite-actions">
                        <button class="action-btn" onclick="removeFromGroup(${groupId}, '${favorite.symbol}'); loadGroupDetails();" style="background: #dc3545; color: white;">削除</button>
                    </div>
                </div>
            `;
        });
        listContainer.innerHTML = html;
    }
}

// グループ名を更新
function updateGroupName() {
    const groupId = parseInt(document.getElementById('groupManagerSelect').value);
    const newName = document.getElementById('groupNameInput').value.trim();

    if (!newName) {
        alert('グループ名を入力してください。');
        return;
    }

    // グループ名を保存
    groupNames[groupId] = newName;
    console.log('グループ名を更新:', groupId, newName);
    console.log('更新後のgroupNames:', groupNames);
    saveFavoritesToStorage();

    // 選択肢を更新
    updateGroupSelectOptions(groupId, newName);
    updateAllGroupSelectOptions();

    // お気に入りボタンのラベルも更新
    updateGroupButtonLabels();

    alert('グループ名を更新しました！');
}

// グループ選択肢を更新
function updateGroupSelectOptions(groupId, newName) {
    const selects = ['groupManagerSelect'];
    selects.forEach(selectId => {
        const select = document.getElementById(selectId);
        if (select) {
            const option = select.querySelector(`option[value="${groupId}"]`);
            if (option) {
                option.textContent = `⭐ ${newName}`;
            }
        }
    });
}

// グループからお気に入りを削除
function removeFromGroup(groupId, symbol) {
    if (favoriteGroups[groupId]) {
        favoriteGroups[groupId] = favoriteGroups[groupId].filter(fav => fav.symbol !== symbol);
        saveFavoritesToStorage();
        updateFavoriteButtons();
    }
}

// グループ名を取得する関数
function getFavoriteGroupName(groupId) {
    return groupNames[groupId] || `お気に入り ${groupId}`;
}

// お気に入りボタンのラベルを更新する関数
function updateGroupButtonLabels() {
    for (let i = 1; i <= 10; i++) {
        const button = document.querySelector(`button[onclick="setPreset('favorites-${i}')"]`);
        if (button) {
            const groupName = getFavoriteGroupName(i);
            button.textContent = groupName;
            // ボタンのタイトル属性を設定（ホバー時の説明）
            button.title = `グループ ${i}: ${groupName}`;
        }
    }
}

// 現在のグループをクリア
function clearCurrentGroup() {
    const groupId = parseInt(document.getElementById('groupManagerSelect').value);
    if (confirm(`グループ ${groupId} のすべての銘柄を削除しますか？`)) {
        favoriteGroups[groupId] = [];
        saveFavoritesToStorage();
        loadGroupDetails();
        updateFavoriteButtons();
    }
}

// 現在の画面の銘柄をグループに保存
function loadSymbolsIntoGroup() {
    const symbolInput = document.getElementById('symbolInput');
    const symbols = symbolInput.value.split(',').map(s => s.trim()).filter(s => s);

    if (symbols.length === 0) {
        alert('保存する銘柄がありません。');
        return;
    }

    const groupId = parseInt(document.getElementById('groupManagerSelect').value);

    if (!favoriteGroups[groupId]) {
        favoriteGroups[groupId] = [];
    }

    let addedCount = 0;
    symbols.forEach(symbol => {
        // 既にグループに存在するかチェック
        const exists = favoriteGroups[groupId].some(fav => fav.symbol === symbol);
        if (!exists) {
            const companyName = getStockName(symbol);
            favoriteGroups[groupId].push({
                symbol: symbol,
                company_name: companyName,
                added_at: new Date().toISOString(),
                notes: '',
                group: groupId
            });
            addedCount++;
        }
    });

    saveFavoritesToStorage();
    loadGroupDetails();
    updateFavoriteButtons();

    alert(`${addedCount}件の銘柄をグループ ${groupId} に追加しました。`);
}

// プリセット機能にお気に入りを追加
const originalSetPreset = window.setPreset;
window.setPreset = function(preset) {
    if (preset.startsWith('favorites-')) {
        const groupId = parseInt(preset.replace('favorites-', ''));
        if (groupId >= 1 && groupId <= 10) {
            const groupFavorites = favoriteGroups[groupId] || [];
            if (groupFavorites.length === 0) {
                alert(`お気に入りグループ ${groupId} に登録された銘柄がありません。`);
                return;
            }
            const symbols = groupFavorites.map(fav => fav.symbol).join(',');
            document.getElementById('symbolInput').value = symbols;
            loadCharts();
        }
    } else {
        if (originalSetPreset) {
            originalSetPreset(preset);
        }
    }
};

// ページ読み込み時にお気に入りを初期化
document.addEventListener('DOMContentLoaded', function() {
    loadFavoritesFromStorage();


    // グループ名を初期化
    updateAllGroupSelectOptions();

    // お気に入りボタンのラベルを更新
    updateGroupButtonLabels();
});

// 全ての選択肢でグループ名を更新
function updateAllGroupSelectOptions() {
    const selects = ['groupManagerSelect'];
    selects.forEach(selectId => {
        const select = document.getElementById(selectId);
        if (select) {
            for (let i = 1; i <= 10; i++) {
                const option = select.querySelector(`option[value="${i}"]`);
                if (option) {
                    const groupName = groupNames[i] || `お気に入り ${i}`;
                    option.textContent = `⭐ ${groupName}`;
                }
            }
        }
    });
}

// モーダル外クリックで閉じる
window.onclick = function(event) {
    const favoritesModal = document.getElementById('favoritesModal');
    const groupManagerModal = document.getElementById('groupManagerModal');

    if (event.target === favoritesModal) {
        closeFavorites();
    }
    if (event.target === groupManagerModal) {
        closeGroupManager();
    }
};