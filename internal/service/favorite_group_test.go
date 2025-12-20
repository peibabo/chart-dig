package service

import (
	"testing"
)

func TestFavoriteGroupService(t *testing.T) {
	service := NewFavoriteGroupService()

	// 初期状態のテスト
	allGroups := service.GetAllGroups()
	if len(allGroups.Groups) != 10 {
		t.Errorf("期待されるグループ数: 10, 実際: %d", len(allGroups.Groups))
	}

	// 各グループが空であることを確認
	for _, group := range allGroups.Groups {
		if len(group.Favorites) != 0 {
			t.Errorf("グループ %d は初期状態で空である必要があります。要素数: %d", group.GroupID, len(group.Favorites))
		}
	}

	// グループ1にお気に入り追加
	err := service.AddFavorite(1, "7203.T", "トヨタ自動車", "自動車大手")
	if err != nil {
		t.Errorf("グループ1へのお気に入り追加でエラー: %v", err)
	}

	// グループ2に別のお気に入り追加
	err = service.AddFavorite(2, "AAPL", "Apple Inc.", "米国テック大手")
	if err != nil {
		t.Errorf("グループ2へのお気に入り追加でエラー: %v", err)
	}

	// お気に入り確認テスト
	if !service.IsFavorite(1, "7203.T") {
		t.Errorf("グループ1に追加されたお気に入りが見つかりません")
	}

	if service.IsFavorite(2, "7203.T") {
		t.Errorf("グループ2に存在しないはずのお気に入りが見つかりました")
	}

	// 任意グループでの存在確認テスト
	exists, groupID := service.IsFavoriteInAnyGroup("7203.T")
	if !exists || groupID != 1 {
		t.Errorf("任意グループでの存在確認に失敗。存在: %t, グループID: %d", exists, groupID)
	}

	// グループ取得テスト
	group1, err := service.GetGroup(1)
	if err != nil {
		t.Errorf("グループ1取得でエラー: %v", err)
	}

	if len(group1.Favorites) != 1 {
		t.Errorf("グループ1の期待される要素数: 1, 実際: %d", len(group1.Favorites))
	}

	favorite := group1.Favorites[0]
	if favorite.Symbol != "7203.T" {
		t.Errorf("期待されるシンボル: 7203.T, 実際: %s", favorite.Symbol)
	}

	if favorite.Group != 1 {
		t.Errorf("期待されるグループID: 1, 実際: %d", favorite.Group)
	}

	// グループ名変更テスト
	err = service.SetGroupName(1, "東証主要銘柄")
	if err != nil {
		t.Errorf("グループ名変更でエラー: %v", err)
	}

	group1, _ = service.GetGroup(1)
	if group1.GroupName != "東証主要銘柄" {
		t.Errorf("期待されるグループ名: 東証主要銘柄, 実際: %s", group1.GroupName)
	}

	// シンボル一覧取得テスト
	symbols, err := service.GetGroupSymbols(1)
	if err != nil {
		t.Errorf("グループ1のシンボル一覧取得でエラー: %v", err)
	}

	if len(symbols) != 1 || symbols[0] != "7203.T" {
		t.Errorf("期待されるシンボル一覧: [7203.T], 実際: %v", symbols)
	}

	// お気に入り移動テスト
	err = service.MoveFavorite(1, 3, "7203.T")
	if err != nil {
		t.Errorf("お気に入り移動でエラー: %v", err)
	}

	// 移動後の確認
	if service.IsFavorite(1, "7203.T") {
		t.Errorf("移動元グループにお気に入りが残っています")
	}

	if !service.IsFavorite(3, "7203.T") {
		t.Errorf("移動先グループにお気に入りが見つかりません")
	}

	// グループクリアテスト
	err = service.ClearGroup(3)
	if err != nil {
		t.Errorf("グループクリアでエラー: %v", err)
	}

	group3, _ := service.GetGroup(3)
	if len(group3.Favorites) != 0 {
		t.Errorf("クリア後のグループは空である必要があります。要素数: %d", len(group3.Favorites))
	}

	// 統計取得テスト
	stats := service.GetGroupStats()
	if len(stats) != 10 {
		t.Errorf("期待される統計エントリ数: 10, 実際: %d", len(stats))
	}

	if stats[2] != 1 { // グループ2にAPPLが1件
		t.Errorf("グループ2の期待される要素数: 1, 実際: %d", stats[2])
	}
}

func TestFavoriteGroupServiceValidation(t *testing.T) {
	service := NewFavoriteGroupService()

	// 無効なグループIDテスト
	err := service.AddFavorite(0, "TEST", "Test Company", "")
	if err == nil {
		t.Errorf("無効なグループID(0)でエラーが発生すべきでした")
	}

	err = service.AddFavorite(11, "TEST", "Test Company", "")
	if err == nil {
		t.Errorf("無効なグループID(11)でエラーが発生すべきでした")
	}

	err = service.RemoveFavorite(-1, "TEST")
	if err == nil {
		t.Errorf("無効なグループID(-1)でエラーが発生すべきでした")
	}

	_, err = service.GetGroup(15)
	if err == nil {
		t.Errorf("無効なグループID(15)でエラーが発生すべきでした")
	}

	// 存在しないお気に入りの操作テスト
	err = service.RemoveFavorite(1, "NONEXISTENT")
	if err == nil {
		t.Errorf("存在しないお気に入りの削除でエラーが発生すべきでした")
	}

	err = service.UpdateFavorite(1, "NONEXISTENT", "New Company", "New Note")
	if err == nil {
		t.Errorf("存在しないお気に入りの更新でエラーが発生すべきでした")
	}

	// 移動時の重複テスト
	service.AddFavorite(1, "TEST", "Test Company", "")
	service.AddFavorite(2, "TEST", "Test Company 2", "")

	err = service.MoveFavorite(1, 2, "TEST")
	if err == nil {
		t.Errorf("移動先に同じシンボルが存在する場合はエラーが発生すべきでした")
	}
}

func TestFavoriteGroupServiceJSONOperations(t *testing.T) {
	service := NewFavoriteGroupService()

	// テストデータ追加
	service.AddFavorite(1, "7203.T", "トヨタ自動車", "自動車大手")
	service.AddFavorite(1, "6758.T", "ソニーグループ", "エンタメ・テック")
	service.AddFavorite(2, "AAPL", "Apple Inc.", "米国テック")
	service.SetGroupName(1, "日本株メイン")
	service.SetGroupName(2, "米国株メイン")

	// JSON エクスポートテスト
	jsonData, err := service.ExportToJSON()
	if err != nil {
		t.Errorf("JSON エクスポートでエラー: %v", err)
	}

	// 新しいサービスでインポートテスト
	newService := NewFavoriteGroupService()
	err = newService.ImportFromJSON(jsonData)
	if err != nil {
		t.Errorf("JSON インポートでエラー: %v", err)
	}

	// インポート後の確認
	group1, _ := newService.GetGroup(1)
	if len(group1.Favorites) != 2 {
		t.Errorf("インポート後のグループ1要素数: 期待2, 実際: %d", len(group1.Favorites))
	}

	if group1.GroupName != "日本株メイン" {
		t.Errorf("インポート後のグループ名: 期待「日本株メイン」, 実際: %s", group1.GroupName)
	}

	group2, _ := newService.GetGroup(2)
	if len(group2.Favorites) != 1 {
		t.Errorf("インポート後のグループ2要素数: 期待1, 実際: %d", len(group2.Favorites))
	}

	if !newService.IsFavorite(1, "7203.T") {
		t.Errorf("インポート後にお気に入りが見つかりません: 7203.T")
	}

	if !newService.IsFavorite(2, "AAPL") {
		t.Errorf("インポート後にお気に入りが見つかりません: AAPL")
	}
}

func TestFavoriteGroupServiceConcurrency(t *testing.T) {
	service := NewFavoriteGroupService()

	// 並行実行テスト
	done := make(chan bool, 50)

	for i := 0; i < 50; i++ {
		go func(index int) {
			groupID := (index % 10) + 1
			symbol := "TEST" + string(rune('A'+index))

			service.AddFavorite(groupID, symbol, "Test Company", "Test Note")

			if !service.IsFavorite(groupID, symbol) {
				t.Errorf("並行追加されたお気に入りが見つかりません: グループ%d, %s", groupID, symbol)
			}

			done <- true
		}(i)
	}

	// すべてのgoroutineの完了を待機
	for i := 0; i < 50; i++ {
		<-done
	}

	// 結果確認
	stats := service.GetGroupStats()
	totalFavorites := 0
	for _, count := range stats {
		totalFavorites += count
	}

	if totalFavorites != 50 {
		t.Errorf("並行実行後の期待される総お気に入り数: 50, 実際: %d", totalFavorites)
	}

	// 各グループに5件ずつ追加されているか確認
	for groupID := 1; groupID <= 10; groupID++ {
		if stats[groupID] != 5 {
			t.Errorf("グループ%dの期待される要素数: 5, 実際: %d", groupID, stats[groupID])
		}
	}
}