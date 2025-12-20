package handler

import (
	"strconv"
	"github.com/y_awano/chart-dig/internal/service"
	"github.com/gofiber/fiber/v2"
)

type FavoriteHandler struct {
	favoriteService *service.FavoriteService
}

func NewFavoriteHandler(favoriteService *service.FavoriteService) *FavoriteHandler {
	return &FavoriteHandler{
		favoriteService: favoriteService,
	}
}

type AddFavoriteRequest struct {
	Symbol      string `json:"symbol" validate:"required"`
	CompanyName string `json:"company_name,omitempty"`
	Notes       string `json:"notes,omitempty"`
	Group       int    `json:"group,omitempty"` // 1-10、デフォルト1
}

type UpdateFavoriteRequest struct {
	CompanyName string `json:"company_name,omitempty"`
	Notes       string `json:"notes,omitempty"`
}

func (h *FavoriteHandler) GetFavorites(c *fiber.Ctx) error {
	favorites := h.favoriteService.GetFavorites()
	return c.JSON(favorites)
}

func (h *FavoriteHandler) AddFavorite(c *fiber.Ctx) error {
	var req AddFavoriteRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Symbol == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Symbol is required",
		})
	}

	// グループIDのデフォルト設定
	if req.Group < 1 || req.Group > 10 {
		req.Group = 1
	}

	// 既にお気に入りに存在するかチェック
	if exists, _ := h.favoriteService.GroupService().IsFavoriteInAnyGroup(req.Symbol); exists {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error": "Symbol already in favorites",
		})
	}

	err := h.favoriteService.GroupService().AddFavorite(req.Group, req.Symbol, req.CompanyName, req.Notes)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Favorite added successfully",
		"group":   req.Group,
	})
}

func (h *FavoriteHandler) RemoveFavorite(c *fiber.Ctx) error {
	symbol := c.Params("symbol")
	if symbol == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Symbol parameter is required",
		})
	}

	err := h.favoriteService.RemoveFavorite(symbol)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Favorite removed successfully",
	})
}

func (h *FavoriteHandler) GetFavorite(c *fiber.Ctx) error {
	symbol := c.Params("symbol")
	if symbol == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Symbol parameter is required",
		})
	}

	favorite, err := h.favoriteService.GetFavorite(symbol)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(favorite)
}

func (h *FavoriteHandler) UpdateFavorite(c *fiber.Ctx) error {
	symbol := c.Params("symbol")
	if symbol == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Symbol parameter is required",
		})
	}

	var req UpdateFavoriteRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	err := h.favoriteService.UpdateFavorite(symbol, req.CompanyName, req.Notes)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Favorite updated successfully",
	})
}

func (h *FavoriteHandler) CheckFavorite(c *fiber.Ctx) error {
	symbol := c.Params("symbol")
	if symbol == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Symbol parameter is required",
		})
	}

	isFavorite := h.favoriteService.IsFavorite(symbol)
	return c.JSON(fiber.Map{
		"symbol":     symbol,
		"is_favorite": isFavorite,
	})
}

func (h *FavoriteHandler) GetFavoriteSymbols(c *fiber.Ctx) error {
	symbols := h.favoriteService.GetSymbols()
	return c.JSON(fiber.Map{
		"symbols": symbols,
	})
}

func (h *FavoriteHandler) ImportFavorites(c *fiber.Ctx) error {
	body := c.Body()
	if len(body) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Request body is required",
		})
	}

	err := h.favoriteService.ImportFromJSON(body)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Favorites imported successfully",
	})
}

func (h *FavoriteHandler) ExportFavorites(c *fiber.Ctx) error {
	jsonData, err := h.favoriteService.ExportToJSON()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	c.Set("Content-Type", "application/json")
	c.Set("Content-Disposition", "attachment; filename=favorites.json")
	return c.Send(jsonData)
}

// グループ対応エンドポイント
func (h *FavoriteHandler) GetAllGroups(c *fiber.Ctx) error {
	groups := h.favoriteService.GroupService().GetAllGroups()
	return c.JSON(groups)
}

func (h *FavoriteHandler) GetGroup(c *fiber.Ctx) error {
	groupIDStr := c.Params("groupId")
	groupID, err := strconv.Atoi(groupIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid group ID",
		})
	}

	group, err := h.favoriteService.GroupService().GetGroup(groupID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(group)
}

func (h *FavoriteHandler) SetGroupName(c *fiber.Ctx) error {
	groupIDStr := c.Params("groupId")
	groupID, err := strconv.Atoi(groupIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid group ID",
		})
	}

	var req struct {
		Name string `json:"name"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	err = h.favoriteService.GroupService().SetGroupName(groupID, req.Name)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Group name updated successfully",
	})
}

func (h *FavoriteHandler) ClearGroup(c *fiber.Ctx) error {
	groupIDStr := c.Params("groupId")
	groupID, err := strconv.Atoi(groupIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid group ID",
		})
	}

	err = h.favoriteService.GroupService().ClearGroup(groupID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Group cleared successfully",
	})
}

func (h *FavoriteHandler) MoveFavorite(c *fiber.Ctx) error {
	symbol := c.Params("symbol")
	if symbol == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Symbol parameter is required",
		})
	}

	var req struct {
		FromGroup int `json:"from_group"`
		ToGroup   int `json:"to_group"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	err := h.favoriteService.GroupService().MoveFavorite(req.FromGroup, req.ToGroup, symbol)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Favorite moved successfully",
	})
}

func (h *FavoriteHandler) GetGroupStats(c *fiber.Ctx) error {
	stats := h.favoriteService.GroupService().GetGroupStats()
	return c.JSON(stats)
}

func (h *FavoriteHandler) RegisterRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	// 既存のエンドポイント（後方互換性）
	favorites := api.Group("/favorites")
	favorites.Get("/", h.GetFavorites)
	favorites.Post("/", h.AddFavorite)
	favorites.Get("/symbols", h.GetFavoriteSymbols)
	favorites.Post("/import", h.ImportFavorites)
	favorites.Get("/export", h.ExportFavorites)
	favorites.Get("/:symbol", h.GetFavorite)
	favorites.Put("/:symbol", h.UpdateFavorite)
	favorites.Delete("/:symbol", h.RemoveFavorite)
	favorites.Get("/:symbol/check", h.CheckFavorite)

	// 新しいグループ対応エンドポイント
	favGroups := api.Group("/favorite-groups")
	favGroups.Get("/", h.GetAllGroups)
	favGroups.Get("/stats", h.GetGroupStats)
	favGroups.Get("/:groupId", h.GetGroup)
	favGroups.Put("/:groupId/name", h.SetGroupName)
	favGroups.Delete("/:groupId", h.ClearGroup)
	favGroups.Post("/:symbol/move", h.MoveFavorite)
}