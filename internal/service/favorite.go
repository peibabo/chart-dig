package service

import (
	"fmt"
	"github.com/y_awano/chart-dig/internal/model"
)

// FavoriteService は後方互換性のため、FavoriteGroupService をラップする
type FavoriteService struct {
	groupService *FavoriteGroupService
}

func NewFavoriteService() *FavoriteService {
	return &FavoriteService{
		groupService: NewFavoriteGroupService(),
	}
}

// グループサービスへのアクセサ
func (fs *FavoriteService) GroupService() *FavoriteGroupService {
	return fs.groupService
}

// 後方互換性メソッド（デフォルトでグループ1を使用）
func (fs *FavoriteService) AddFavorite(symbol, companyName, notes string) error {
	return fs.groupService.AddFavorite(1, symbol, companyName, notes)
}

func (fs *FavoriteService) RemoveFavorite(symbol string) error {
	// どのグループに存在するか探して削除
	exists, groupID := fs.groupService.IsFavoriteInAnyGroup(symbol)
	if !exists {
		return fmt.Errorf("favorite not found: %s", symbol)
	}
	return fs.groupService.RemoveFavorite(groupID, symbol)
}

func (fs *FavoriteService) GetFavorites() model.LegacyFavoriteList {
	// 後方互換性のため、すべてのグループを統合して返す
	allGroups := fs.groupService.GetAllGroups()

	allFavorites := make([]model.Favorite, 0)
	for _, group := range allGroups.Groups {
		allFavorites = append(allFavorites, group.Favorites...)
	}

	return model.LegacyFavoriteList{
		Favorites: allFavorites,
		UpdatedAt: allGroups.UpdatedAt,
	}
}

func (fs *FavoriteService) IsFavorite(symbol string) bool {
	exists, _ := fs.groupService.IsFavoriteInAnyGroup(symbol)
	return exists
}

func (fs *FavoriteService) GetFavorite(symbol string) (model.Favorite, error) {
	exists, groupID := fs.groupService.IsFavoriteInAnyGroup(symbol)
	if !exists {
		return model.Favorite{}, fmt.Errorf("favorite not found: %s", symbol)
	}
	return fs.groupService.GetFavorite(groupID, symbol)
}

func (fs *FavoriteService) UpdateFavorite(symbol, companyName, notes string) error {
	exists, groupID := fs.groupService.IsFavoriteInAnyGroup(symbol)
	if !exists {
		return fmt.Errorf("favorite not found: %s", symbol)
	}
	return fs.groupService.UpdateFavorite(groupID, symbol, companyName, notes)
}

func (fs *FavoriteService) ImportFromJSON(jsonData []byte) error {
	return fs.groupService.ImportFromJSON(jsonData)
}

func (fs *FavoriteService) ExportToJSON() ([]byte, error) {
	return fs.groupService.ExportToJSON()
}

func (fs *FavoriteService) GetSymbols() []string {
	allSymbols := fs.groupService.GetAllSymbols()

	symbols := make([]string, 0)
	for _, groupSymbols := range allSymbols {
		symbols = append(symbols, groupSymbols...)
	}

	return symbols
}