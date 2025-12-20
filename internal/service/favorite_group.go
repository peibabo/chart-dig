package service

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/y_awano/chart-dig/internal/model"
)

type FavoriteGroupService struct {
	groups map[int]map[string]model.Favorite // グループID -> シンボル -> Favorite
	names  map[int]string                    // グループID -> グループ名
	mutex  sync.RWMutex
}

func NewFavoriteGroupService() *FavoriteGroupService {
	service := &FavoriteGroupService{
		groups: make(map[int]map[string]model.Favorite),
		names:  make(map[int]string),
	}

	// 1-10のグループを初期化
	for i := 1; i <= 10; i++ {
		service.groups[i] = make(map[string]model.Favorite)
		service.names[i] = fmt.Sprintf("お気に入り %d", i)
	}

	return service
}

func (fs *FavoriteGroupService) validateGroup(groupID int) error {
	if groupID < 1 || groupID > 10 {
		return fmt.Errorf("グループIDは1-10の範囲である必要があります: %d", groupID)
	}
	return nil
}

func (fs *FavoriteGroupService) AddFavorite(groupID int, symbol, companyName, notes string) error {
	if err := fs.validateGroup(groupID); err != nil {
		return err
	}

	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	favorite := model.Favorite{
		Symbol:      symbol,
		CompanyName: companyName,
		AddedAt:     time.Now(),
		Notes:       notes,
		Group:       groupID,
	}

	fs.groups[groupID][symbol] = favorite
	return nil
}

func (fs *FavoriteGroupService) RemoveFavorite(groupID int, symbol string) error {
	if err := fs.validateGroup(groupID); err != nil {
		return err
	}

	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	if _, exists := fs.groups[groupID][symbol]; !exists {
		return fmt.Errorf("お気に入りが見つかりません: グループ%d, %s", groupID, symbol)
	}

	delete(fs.groups[groupID], symbol)
	return nil
}

func (fs *FavoriteGroupService) GetGroup(groupID int) (model.FavoriteGroup, error) {
	if err := fs.validateGroup(groupID); err != nil {
		return model.FavoriteGroup{}, err
	}

	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	favorites := make([]model.Favorite, 0, len(fs.groups[groupID]))
	for _, favorite := range fs.groups[groupID] {
		favorites = append(favorites, favorite)
	}

	return model.FavoriteGroup{
		GroupID:   groupID,
		GroupName: fs.names[groupID],
		Favorites: favorites,
		UpdatedAt: time.Now(),
	}, nil
}

func (fs *FavoriteGroupService) GetAllGroups() model.FavoriteList {
	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	groups := make([]model.FavoriteGroup, 0, 10)
	for i := 1; i <= 10; i++ {
		favorites := make([]model.Favorite, 0, len(fs.groups[i]))
		for _, favorite := range fs.groups[i] {
			favorites = append(favorites, favorite)
		}

		groups = append(groups, model.FavoriteGroup{
			GroupID:   i,
			GroupName: fs.names[i],
			Favorites: favorites,
			UpdatedAt: time.Now(),
		})
	}

	return model.FavoriteList{
		Groups:    groups,
		UpdatedAt: time.Now(),
	}
}

func (fs *FavoriteGroupService) IsFavorite(groupID int, symbol string) bool {
	if err := fs.validateGroup(groupID); err != nil {
		return false
	}

	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	_, exists := fs.groups[groupID][symbol]
	return exists
}

func (fs *FavoriteGroupService) IsFavoriteInAnyGroup(symbol string) (bool, int) {
	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	for groupID := 1; groupID <= 10; groupID++ {
		if _, exists := fs.groups[groupID][symbol]; exists {
			return true, groupID
		}
	}
	return false, 0
}

func (fs *FavoriteGroupService) GetFavorite(groupID int, symbol string) (model.Favorite, error) {
	if err := fs.validateGroup(groupID); err != nil {
		return model.Favorite{}, err
	}

	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	favorite, exists := fs.groups[groupID][symbol]
	if !exists {
		return model.Favorite{}, fmt.Errorf("お気に入りが見つかりません: グループ%d, %s", groupID, symbol)
	}

	return favorite, nil
}

func (fs *FavoriteGroupService) UpdateFavorite(groupID int, symbol, companyName, notes string) error {
	if err := fs.validateGroup(groupID); err != nil {
		return err
	}

	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	favorite, exists := fs.groups[groupID][symbol]
	if !exists {
		return fmt.Errorf("お気に入りが見つかりません: グループ%d, %s", groupID, symbol)
	}

	if companyName != "" {
		favorite.CompanyName = companyName
	}
	favorite.Notes = notes

	fs.groups[groupID][symbol] = favorite
	return nil
}

func (fs *FavoriteGroupService) SetGroupName(groupID int, name string) error {
	if err := fs.validateGroup(groupID); err != nil {
		return err
	}

	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	fs.names[groupID] = name
	return nil
}

func (fs *FavoriteGroupService) GetGroupSymbols(groupID int) ([]string, error) {
	if err := fs.validateGroup(groupID); err != nil {
		return nil, err
	}

	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	symbols := make([]string, 0, len(fs.groups[groupID]))
	for symbol := range fs.groups[groupID] {
		symbols = append(symbols, symbol)
	}

	return symbols, nil
}

func (fs *FavoriteGroupService) GetAllSymbols() map[int][]string {
	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	result := make(map[int][]string)
	for groupID := 1; groupID <= 10; groupID++ {
		symbols := make([]string, 0, len(fs.groups[groupID]))
		for symbol := range fs.groups[groupID] {
			symbols = append(symbols, symbol)
		}
		result[groupID] = symbols
	}

	return result
}

func (fs *FavoriteGroupService) ImportFromJSON(jsonData []byte) error {
	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	// 新形式での読み込みを試行
	var favoriteList model.FavoriteList
	if err := json.Unmarshal(jsonData, &favoriteList); err == nil && len(favoriteList.Groups) > 0 {
		// 新形式での読み込み成功
		for _, group := range favoriteList.Groups {
			if group.GroupID >= 1 && group.GroupID <= 10 {
				if group.GroupName != "" {
					fs.names[group.GroupID] = group.GroupName
				}
				for _, favorite := range group.Favorites {
					favorite.Group = group.GroupID
					fs.groups[group.GroupID][favorite.Symbol] = favorite
				}
			}
		}
		return nil
	}

	// 旧形式での読み込みを試行
	var legacyList model.LegacyFavoriteList
	if err := json.Unmarshal(jsonData, &legacyList); err == nil {
		// 旧形式のデータをグループ1に移行
		for _, favorite := range legacyList.Favorites {
			favorite.Group = 1
			fs.groups[1][favorite.Symbol] = favorite
		}
		return nil
	}

	return fmt.Errorf("お気に入りデータの形式が正しくありません")
}

func (fs *FavoriteGroupService) ExportToJSON() ([]byte, error) {
	favoriteList := fs.GetAllGroups()
	return json.Marshal(favoriteList)
}

func (fs *FavoriteGroupService) ClearGroup(groupID int) error {
	if err := fs.validateGroup(groupID); err != nil {
		return err
	}

	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	fs.groups[groupID] = make(map[string]model.Favorite)
	return nil
}

func (fs *FavoriteGroupService) MoveFavorite(fromGroupID, toGroupID int, symbol string) error {
	if err := fs.validateGroup(fromGroupID); err != nil {
		return err
	}
	if err := fs.validateGroup(toGroupID); err != nil {
		return err
	}

	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	favorite, exists := fs.groups[fromGroupID][symbol]
	if !exists {
		return fmt.Errorf("移動元にお気に入りが見つかりません: グループ%d, %s", fromGroupID, symbol)
	}

	// 移動先に同じシンボルが既に存在するかチェック
	if _, exists := fs.groups[toGroupID][symbol]; exists {
		return fmt.Errorf("移動先に同じ銘柄が既に存在します: グループ%d, %s", toGroupID, symbol)
	}

	// 移動実行
	favorite.Group = toGroupID
	fs.groups[toGroupID][symbol] = favorite
	delete(fs.groups[fromGroupID], symbol)

	return nil
}

func (fs *FavoriteGroupService) GetGroupStats() map[int]int {
	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	stats := make(map[int]int)
	for groupID := 1; groupID <= 10; groupID++ {
		stats[groupID] = len(fs.groups[groupID])
	}

	return stats
}