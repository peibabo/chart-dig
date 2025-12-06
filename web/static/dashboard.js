// グローバル変数
let charts = {};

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

// 銘柄名取得関数
function getStockName(symbol) {
    return stockNames[symbol] || symbol;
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

        // 各銘柄のチャートを作成
        data.data.forEach(stockData => {
            createChart(stockData, period);
        });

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
function createChart(stockData, period) {
    const chartsContainer = document.getElementById('chartsContainer');
    const symbol = stockData.symbol;

    // チャートコンテナを作成
    const chartContainer = document.createElement('div');
    chartContainer.className = 'chart-container';
    chartContainer.id = `chart-${symbol}`;

    // 会社名を取得
    const companyName = getStockName(symbol);

    // チャートHTML構造を作成
    chartContainer.innerHTML = `
        <div class="chart-header">
            <div class="chart-title">
                <div class="symbol-code">${symbol}</div>
                <div class="company-name">${companyName}</div>
            </div>
            <div class="chart-price" id="price-${symbol}">-</div>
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
}

// 現在価格を表示
function displayCurrentPrice(symbol, currentData) {
    const priceElement = document.getElementById(`price-${symbol}`);
    if (priceElement && currentData.price) {
        priceElement.textContent = `$${currentData.price.toFixed(2)}`;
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

    const chartData = stockChart.data;
    const movingAverages = stockChart.moving_averages || {};

    // データを整形
    const labels = chartData.map(item => {
        const date = new Date(item.date);
        return date.toLocaleDateString('ja-JP', {
            month: 'short',
            day: 'numeric'
        });
    });

    const prices = chartData.map(item => item.close);

    // 既存のチャートを破棄
    if (charts[symbol]) {
        charts[symbol].destroy();
    }

    // データセットを準備
    const datasets = [{
        label: '株価',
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
    }];

    // 移動平均線を追加
    if (movingAverages && typeof movingAverages === 'object') {
        // 期間に応じたラベルを設定
        const getMALabel = (maPeriod, chartPeriod) => {
            const unit = chartPeriod === 'monthly' ? 'ヶ月' : chartPeriod === 'weekly' ? '週' : '日';
            return `${maPeriod}${unit}移動平均`;
        };

        if (movingAverages.ma5 && Array.isArray(movingAverages.ma5)) {
            datasets.push({
                label: getMALabel(5, period),
                data: movingAverages.ma5.map(val => val === 0 ? null : val),
                borderColor: '#ff6b6b',
                backgroundColor: 'transparent',
                borderWidth: 1.5,
                fill: false,
                tension: 0.1,
                pointRadius: 0,
                pointHoverRadius: 4,
            });
        }

        if (movingAverages.ma25 && Array.isArray(movingAverages.ma25)) {
            const ma25Data = movingAverages.ma25.map(val => val === 0 ? null : val);
            // 有効なデータが少なくとも1つあれば表示
            if (ma25Data.some(val => val !== null)) {
                datasets.push({
                    label: getMALabel(25, period),
                    data: ma25Data,
                    borderColor: '#4ecdc4',
                    backgroundColor: 'transparent',
                    borderWidth: 1.5,
                    fill: false,
                    tension: 0.1,
                    pointRadius: 0,
                    pointHoverRadius: 4,
                });
            }
        }

        if (movingAverages.ma75 && Array.isArray(movingAverages.ma75)) {
            const ma75Data = movingAverages.ma75.map(val => val === 0 ? null : val);
            // 有効なデータが少なくとも1つあれば表示
            if (ma75Data.some(val => val !== null)) {
                datasets.push({
                    label: getMALabel(75, period),
                    data: ma75Data,
                    borderColor: '#ffa726',
                    backgroundColor: 'transparent',
                    borderWidth: 1.5,
                    fill: false,
                    tension: 0.1,
                    pointRadius: 0,
                    pointHoverRadius: 4,
                });
            }
        }
    }

    // 新しいチャートを作成
    charts[symbol] = new Chart(ctx, {
        type: 'line',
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
                    display: true,
                    grid: {
                        color: 'rgba(0,0,0,0.1)'
                    },
                    ticks: {
                        callback: function(value) {
                            const currency = symbol.includes('.T') ? '¥' : '$';
                            return currency + value.toLocaleString();
                        }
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

    let analysisHtml = '';

    if (analysisData.trend) {
        const trendClass = getTrendClass(analysisData.trend);
        analysisHtml += `
            <div class="analysis-item">
                <span>トレンド:</span>
                <span class="${trendClass}">${analysisData.trend}</span>
            </div>
        `;
    }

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
            analysisHtml += `
                <div class="analysis-item">
                    <span>5日移動平均:</span>
                    <span>$${indicators.ma5[indicators.ma5.length - 1].toFixed(2)}</span>
                </div>
            `;
        }

        if (indicators.ma20 && indicators.ma20.length > 0) {
            analysisHtml += `
                <div class="analysis-item">
                    <span>20日移動平均:</span>
                    <span>$${indicators.ma20[indicators.ma20.length - 1].toFixed(2)}</span>
                </div>
            `;
        }
    }

    analysisElement.innerHTML = analysisHtml;
}

// トレンドに応じたCSSクラスを返す
function getTrendClass(trend) {
    if (trend.includes('上昇') || trend.includes('強気')) {
        return 'trend-up';
    } else if (trend.includes('下降') || trend.includes('弱気')) {
        return 'trend-down';
    }
    return '';
}

// リアルタイム更新（オプション）
function startAutoRefresh(intervalMinutes = 5) {
    setInterval(() => {
        loadCharts();
    }, intervalMinutes * 60 * 1000);
}

// 自動更新を開始（5分間隔）
// startAutoRefresh(5);