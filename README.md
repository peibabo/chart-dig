# Chart Dig - 株価チャートダッシュボード

**複数銘柄同時表示対応**の株価チャートダッシュボードです。Web UIで最大50銘柄の株価チャート、移動平均線、テクニカル分析を一覧表示できます。

![Dashboard Preview](https://via.placeholder.com/800x400/667eea/ffffff?text=Chart+Dig+Dashboard)

## ✨ 主要機能

- 🎯 **複数銘柄ダッシュボード** - 最大50銘柄を同時表示
- 📈 **移動平均線表示** - 5/25/75期間の移動平均線（期間適応型）
- 🏢 **会社名表示** - 銘柄コード + 会社名の2段表示
- 🎨 **プリセット機能** - 業界別銘柄をワンクリック選択
- 🌏 **多市場対応** - 東証・米国株（通貨自動切り替え）
- 📱 **レスポンシブデザイン** - PC・タブレット・スマホ対応
- ⚡ **高速レスポンス** - インメモリキャッシュによる最適化

## 🛠️ 技術スタック

- **バックエンド**: Go + Fiber v2
- **フロントエンド**: HTML5 + CSS3 + JavaScript ES6
- **チャート**: Chart.js
- **アーキテクチャ**: Clean Architecture
- **API**: Alpha Vantage、Yahoo Finance、モッククライアント

## 🚀 必要環境

- Go 1.21以上
- モダンなWebブラウザ
- Alpha Vantage APIキー（オプション）

## インストールと実行

### 1. プロジェクトのクローン

```bash
git clone <repository-url>
cd chart-dig
```

### 2. 依存関係のインストール

```bash
go mod download
```

### 3. ビルド

```bash
go build -o chart-dig cmd/server/main.go
```

### 4. 実行

#### 🎯 推奨: モッククライアントで開始

```bash
./chart-dig
```

#### Yahoo Finance API（制限あり）

```bash
API_PROVIDER=yahoo ./chart-dig
```

#### Alpha Vantage API（要APIキー）

```bash
API_PROVIDER=alphavantage ALPHAVANTAGE_API_KEY=your_api_key ./chart-dig
```

#### 開発モードで実行

```bash
go run cmd/server/main.go
```

### 5. Webダッシュボードアクセス

ブラウザで以下にアクセス：

```
http://localhost:8080/
```

🎉 **複数銘柄チャートダッシュボードが表示されます！**

## 環境変数

| 変数名 | 説明 | デフォルト値 |
|--------|------|-------------|
| `PORT` | サーバーポート | `8080` |
| `API_PROVIDER` | APIプロバイダー (`yahoo`/`alphavantage`) | `yahoo` |
| `CACHE_TTL_MINUTES` | キャッシュTTL（分） | `5` |
| `ALPHAVANTAGE_API_KEY` | Alpha Vantage APIキー | 未設定（モック使用） |

## 📊 ダッシュボードの使い方

### 1. 基本操作

1. **銘柄入力**: カンマ区切りで複数銘柄を入力
   ```
   7203.T,6758.T,7974.T,9984.T
   ```

2. **期間選択**: 日次・週次・月次から選択

3. **チャート更新**: ボタンをクリックしてデータを取得・表示

### 2. プリセット機能

| プリセット | 内容 |
|-----------|------|
| **東証主要10銘柄** | トヨタ、ソニー、任天堂等 |
| **テック系** | IT・テクノロジー関連銘柄 |
| **金融系** | 銀行・保険・証券会社 |
| **自動車系** | 自動車メーカー・関連企業 |
| **米国テック** | Apple、Google、Microsoft等 |
| **🔥 東証50銘柄** | 東証の代表的な50銘柄 |

### 3. チャートの見方

- **株価ライン** (青): メインの価格推移
- **5期間移動平均** (赤): 短期トレンド
- **25期間移動平均** (青緑): 中期トレンド
- **75期間移動平均** (オレンジ): 長期トレンド

### 4. 銘柄コード例

#### 東京証券取引所 (.T付き)
```
7203.T  # トヨタ自動車
6758.T  # ソニーグループ
7974.T  # 任天堂
9984.T  # ソフトバンクグループ
```

#### 米国株式市場
```
AAPL    # Apple Inc.
GOOGL   # Alphabet Inc.
MSFT    # Microsoft Corporation
AMZN    # Amazon.com Inc.
```

## API使用方法

### 基本情報

- **Base URL**: `http://localhost:8080`
- **Content-Type**: `application/json`

### 主要エンドポイント

#### 1. Webダッシュボード
```bash
curl http://localhost:8080/
```

#### 2. 複数銘柄同時取得（ダッシュボード用）
```bash
curl "http://localhost:8080/api/v1/stocks/multiple?symbols=7203.T,6758.T,AAPL&period=daily"
```

#### 3. チャートデータ取得（移動平均線付き）
```bash
curl http://localhost:8080/api/v1/stocks/7203.T/chart?period=daily
```

**レスポンス例:**
```json
{
  "symbol": "7203.T",
  "period": "daily",
  "data": [
    {
      "symbol": "7203.T",
      "open": 2790.0,
      "high": 2820.0,
      "low": 2780.0,
      "close": 2810.0,
      "volume": 1234567,
      "date": "2025-12-06"
    }
  ],
  "moving_averages": {
    "ma5": [0, 0, 0, 0, 2805.2, 2815.4],
    "ma25": [0, 0, ..., 2790.5, 2795.1],
    "ma75": [0, 0, ..., 2785.3, 2788.7]
  }
}
```

#### 4. 現在の株価取得
```bash
curl http://localhost:8080/api/v1/stocks/7203.T/current
```

#### 5. テクニカル分析
```bash
curl http://localhost:8080/api/v1/stocks/7203.T/analysis?period=daily
```

> 📝 **完全なAPI仕様は** `CLAUDE.md` **を参照してください**

## 💻 開発者向けAPI使用例

### Python - 複数銘柄取得

```python
import requests

# 複数銘柄を同時取得
response = requests.get(
    "http://localhost:8080/api/v1/stocks/multiple",
    params={"symbols": "7203.T,6758.T,AAPL", "period": "daily"}
)
data = response.json()

for stock in data['data']:
    symbol = stock['symbol']
    price = stock['current']['price']
    currency = "¥" if symbol.endswith('.T') else "$"
    print(f"{symbol}: {currency}{price:,.2f}")
```

### JavaScript - チャートデータ取得

```javascript
// 移動平均線付きチャートデータを取得
async function getChartData(symbol, period = 'daily') {
  const response = await fetch(`/api/v1/stocks/${symbol}/chart?period=${period}`);
  const data = await response.json();

  console.log(`${symbol} - ${period}:`);
  console.log('価格データ:', data.data.length, '件');
  console.log('移動平均線:', Object.keys(data.moving_averages || {}));

  return data;
}

// 使用例
getChartData('7203.T', 'daily').then(data => {
  // Chart.js等でチャート描画
});
```

### curl - プリセット相当の一括取得

```bash
# 東証主要10銘柄を一括取得
curl -s "http://localhost:8080/api/v1/stocks/multiple?symbols=7203.T,6758.T,7974.T,9984.T,4519.T,6367.T,8031.T,4568.T,9434.T,6954.T" | jq -r '.data[] | "\(.symbol): ¥\(.current.price // "N/A")"'
```

## テスト

### 全テスト実行

```bash
go test ./...
```

### カバレッジ付きテスト

```bash
go test -cover ./...
```

### 特定パッケージのテスト

```bash
go test ./internal/cache
go test ./internal/analyzer
go test ./internal/handler
```

## 開発

### プロジェクト構造

```
chart-dig/
├── cmd/server/          # エントリーポイント
├── internal/            # プライベートパッケージ
│   ├── cache/           # キャッシュ実装
│   ├── config/          # 設定管理
│   ├── handler/         # HTTPハンドラー（複数銘柄API対応）
│   ├── model/           # データモデル（移動平均線対応）
│   ├── service/         # ビジネスロジック（移動平均線計算）
│   └── analyzer/        # テクニカル分析
├── pkg/stockapi/        # 株価APIクライアント
│   ├── client.go        # Alpha Vantage クライアント
│   ├── yahoofinance.go  # Yahoo Finance クライアント
│   ├── mock.go          # モッククライアント（東証対応）
│   └── utils.go         # ユーティリティ
└── web/static/          # Webダッシュボード
    ├── index.html       # メインダッシュボード
    └── dashboard.js     # チャート描画・プリセット機能
```

## トラブルシューティング

### ポート既に使用中

```bash
PORT=3000 ./chart-dig
```

### Alpha Vantage APIエラー

- API_KEYを確認してください
- API制限を確認してください（1分間5リクエスト制限）

### ビルドエラー

```bash
go mod tidy
go mod download
```

## 🎯 今後の拡張予定

- [ ] **アラート機能** - 価格・指標閾値通知
- [ ] **お気に入り機能** - 銘柄リスト保存
- [ ] **パフォーマンス表示** - 騰落率・ランキング表示
- [ ] **リアルタイム更新** - WebSocket対応
- [ ] **追加指標** - MACD、ボリンジャーバンド、一目均衡表
- [ ] **ポートフォリオ機能** - 保有銘柄管理
- [ ] **データベース連携** - 長期データ保存
- [ ] **ユーザー認証** - 個人設定保存

## 📈 対応銘柄

### 東京証券取引所 (70銘柄以上)
トヨタ自動車、ソニーグループ、任天堂、ソフトバンクグループ等の主要銘柄から50銘柄まで同時表示可能

### 米国株式市場
Apple、Google、Microsoft、Amazon等のNASDAQ・NYSE銘柄対応

### データソース
- **モッククライアント**: 開発・テスト用（推奨開始方法）
- **Yahoo Finance**: 制限あり
- **Alpha Vantage**: APIキー必要、1分5リクエスト制限

## 📄 ライセンス

MIT License

## 🤝 貢献

プルリクエストやイシューの報告を歓迎します。

## 📞 サポート

- **詳細仕様**: `CLAUDE.md` を参照
- **API仕様**: `/api` エンドポイントで確認
- **問題報告**: GitHubイシューを作成

---

**最終更新**: 2025-12-06
**バージョン**: 2.0.0 - 複数銘柄ダッシュボード + 移動平均線対応

### 📝 更新履歴

**v2.0.0** (2025-12-06): 複数銘柄ダッシュボード、移動平均線、会社名表示、プリセット機能追加
**v1.0.0** (2025-12-06): 初期リリース - 基本株価API機能