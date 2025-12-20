package service

import (
	"testing"
)

func TestFavoriteService(t *testing.T) {
	service := NewFavoriteService()

	// 初期状態のテスト
	favorites := service.GetFavorites()
	if len(favorites.Favorites) != 0 {
		t.Errorf("初期状態ではお気に入りは空である必要があります。取得数: %d", len(favorites.Favorites))
	}

	// お気に入り追加のテスト
	err := service.AddFavorite("7203.T", "トヨタ自動車", "自動車大手")
	if err != nil {
		t.Errorf("お気に入り追加でエラーが発生しました: %v", err)
	}

	// お気に入り確認のテスト
	if !service.IsFavorite("7203.T") {
		t.Errorf("追加されたお気に入りが見つかりません")
	}

	// お気に入り取得のテスト
	favorite, err := service.GetFavorite("7203.T")
	if err != nil {
		t.Errorf("お気に入り取得でエラーが発生しました: %v", err)
	}

	if favorite.Symbol != "7203.T" {
		t.Errorf("期待される銘柄コード: 7203.T, 実際: %s", favorite.Symbol)
	}

	if favorite.CompanyName != "トヨタ自動車" {
		t.Errorf("期待される会社名: トヨタ自動車, 実際: %s", favorite.CompanyName)
	}

	if favorite.Notes != "自動車大手" {
		t.Errorf("期待されるメモ: 自動車大手, 実際: %s", favorite.Notes)
	}

	// 2つ目のお気に入り追加
	err = service.AddFavorite("AAPL", "Apple Inc.", "米国テック大手")
	if err != nil {
		t.Errorf("2つ目のお気に入り追加でエラーが発生しました: %v", err)
	}

	// お気に入り一覧のテスト
	favorites = service.GetFavorites()
	if len(favorites.Favorites) != 2 {
		t.Errorf("期待されるお気に入り数: 2, 実際: %d", len(favorites.Favorites))
	}

	// シンボル一覧のテスト
	symbols := service.GetSymbols()
	if len(symbols) != 2 {
		t.Errorf("期待されるシンボル数: 2, 実際: %d", len(symbols))
	}

	// お気に入り更新のテスト
	err = service.UpdateFavorite("7203.T", "トヨタ自動車株式会社", "世界最大の自動車メーカー")
	if err != nil {
		t.Errorf("お気に入り更新でエラーが発生しました: %v", err)
	}

	updatedFavorite, err := service.GetFavorite("7203.T")
	if err != nil {
		t.Errorf("更新後のお気に入り取得でエラーが発生しました: %v", err)
	}

	if updatedFavorite.CompanyName != "トヨタ自動車株式会社" {
		t.Errorf("期待される更新後会社名: トヨタ自動車株式会社, 実際: %s", updatedFavorite.CompanyName)
	}

	if updatedFavorite.Notes != "世界最大の自動車メーカー" {
		t.Errorf("期待される更新後メモ: 世界最大の自動車メーカー, 実際: %s", updatedFavorite.Notes)
	}

	// お気に入り削除のテスト
	err = service.RemoveFavorite("AAPL")
	if err != nil {
		t.Errorf("お気に入り削除でエラーが発生しました: %v", err)
	}

	if service.IsFavorite("AAPL") {
		t.Errorf("削除されたお気に入りがまだ存在しています")
	}

	// 存在しないお気に入りの削除テスト
	err = service.RemoveFavorite("INVALID")
	if err == nil {
		t.Errorf("存在しないお気に入りの削除でエラーが発生すべきでした")
	}

	// 存在しないお気に入りの取得テスト
	_, err = service.GetFavorite("INVALID")
	if err == nil {
		t.Errorf("存在しないお気に入りの取得でエラーが発生すべきでした")
	}

	// JSON エクスポート/インポートのテスト
	jsonData, err := service.ExportToJSON()
	if err != nil {
		t.Errorf("JSON エクスポートでエラーが発生しました: %v", err)
	}

	// 新しいサービスインスタンスでインポートテスト
	newService := NewFavoriteService()
	err = newService.ImportFromJSON(jsonData)
	if err != nil {
		t.Errorf("JSON インポートでエラーが発生しました: %v", err)
	}

	importedFavorites := newService.GetFavorites()
	if len(importedFavorites.Favorites) != 1 {
		t.Errorf("期待されるインポート後お気に入り数: 1, 実際: %d", len(importedFavorites.Favorites))
	}

	if !newService.IsFavorite("7203.T") {
		t.Errorf("インポートされたお気に入りが見つかりません")
	}
}

func TestFavoriteServiceConcurrency(t *testing.T) {
	service := NewFavoriteService()

	// 並行実行テスト
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(index int) {
			symbol := "TEST" + string(rune('A'+index))
			service.AddFavorite(symbol, "Test Company", "Test Note")

			if !service.IsFavorite(symbol) {
				t.Errorf("並行追加されたお気に入りが見つかりません: %s", symbol)
			}

			done <- true
		}(i)
	}

	// すべてのgoroutineの完了を待機
	for i := 0; i < 10; i++ {
		<-done
	}

	favorites := service.GetFavorites()
	if len(favorites.Favorites) != 10 {
		t.Errorf("期待される並行追加後お気に入り数: 10, 実際: %d", len(favorites.Favorites))
	}
}

func TestFavoriteServiceUpdateEmpty(t *testing.T) {
	service := NewFavoriteService()

	// 存在しないお気に入りの更新テスト
	err := service.UpdateFavorite("NONEXISTENT", "Company", "Notes")
	if err == nil {
		t.Errorf("存在しないお気に入りの更新でエラーが発生すべきでした")
	}

	// お気に入りを追加して部分更新テスト
	service.AddFavorite("TEST.T", "Test Company", "Original Note")

	// 会社名のみ更新
	err = service.UpdateFavorite("TEST.T", "Updated Company", "")
	if err != nil {
		t.Errorf("お気に入り部分更新でエラーが発生しました: %v", err)
	}

	favorite, _ := service.GetFavorite("TEST.T")
	if favorite.CompanyName != "Updated Company" {
		t.Errorf("期待される更新後会社名: Updated Company, 実際: %s", favorite.CompanyName)
	}

	if favorite.Notes != "" {
		t.Errorf("期待される更新後メモ: (空), 実際: %s", favorite.Notes)
	}

	// メモのみ更新（会社名は空文字で更新されない）
	err = service.UpdateFavorite("TEST.T", "", "New Note")
	if err != nil {
		t.Errorf("お気に入りメモ更新でエラーが発生しました: %v", err)
	}

	favorite, _ = service.GetFavorite("TEST.T")
	if favorite.CompanyName != "Updated Company" {
		t.Errorf("会社名が予期せず変更されました: %s", favorite.CompanyName)
	}

	if favorite.Notes != "New Note" {
		t.Errorf("期待される更新後メモ: New Note, 実際: %s", favorite.Notes)
	}
}