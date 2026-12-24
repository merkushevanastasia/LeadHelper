package handler

import (
	"leadhelper/internal/mapper"
	"leadhelper/internal/middleware"
	"leadhelper/internal/model/dto"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"leadhelper/internal/model/entity"
)

// parseChecklistItemID извлекает идентификатор пункта чек-листа из пути.
func parseChecklistItemID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("iid"), 10, 64)
	if err != nil {
		return 0, entity.ErrInvalidInput
	}
	return id, nil
}

// handleListChecklistItems возвращает чек-лист проекта: разделы «Действия в
// рамках текущей задачи» (scope) и DOD (dod). Пункты хранятся в базе данных.
func (s *Server) handleListChecklistItems(c *gin.Context) {
	projectID, err := parseProjectID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	items, err := s.checklists.List(c.Request.Context(), middleware.ContextUserID(c), projectID)
	if err != nil {
		respondError(c, err)
		return
	}
	resp := make([]dto.ChecklistItemResponse, 0, len(items))
	for _, i := range items {
		resp = append(resp, mapper.ToChecklistItemResponse(i))
	}
	c.JSON(http.StatusOK, resp)
}

// handleCreateChecklistItem добавляет пункт чек-листа проекта.
func (s *Server) handleCreateChecklistItem(c *gin.Context) {
	projectID, err := parseProjectID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var req dto.ChecklistItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	i, err := s.checklists.Create(c.Request.Context(), middleware.ContextUserID(c), projectID, req.Section, req.Text)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.ToChecklistItemResponse(i))
}

// handleUpdateChecklistItem изменяет текст и порядок пункта чек-листа.
func (s *Server) handleUpdateChecklistItem(c *gin.Context) {
	itemID, err := parseChecklistItemID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var req dto.ChecklistItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	i, err := s.checklists.Update(c.Request.Context(), middleware.ContextUserID(c), itemID, req.Text, req.Position)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToChecklistItemResponse(i))
}

// handleDeleteChecklistItem удаляет пункт чек-листа.
func (s *Server) handleDeleteChecklistItem(c *gin.Context) {
	itemID, err := parseChecklistItemID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	if err := s.checklists.Delete(c.Request.Context(), middleware.ContextUserID(c), itemID); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
