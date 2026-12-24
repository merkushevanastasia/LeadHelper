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

// parseProjectLabel извлекает идентификаторы проекта и метки из маршрута.
func parseProjectLabel(c *gin.Context) (int64, int64, error) {
	projectID, err := parseProjectID(c)
	if err != nil {
		return 0, 0, err
	}
	labelID, err := strconv.ParseInt(c.Param("lid"), 10, 64)
	if err != nil {
		return 0, 0, entity.ErrInvalidInput
	}
	return projectID, labelID, nil
}

// handleListLabels возвращает метки выбранного проекта.
func (s *Server) handleListLabels(c *gin.Context) {
	projectID, err := parseProjectID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	labels, err := s.labels.List(c.Request.Context(), middleware.ContextUserID(c), projectID)
	if err != nil {
		respondError(c, err)
		return
	}
	resp := make([]dto.LabelResponse, 0, len(labels))
	for _, l := range labels {
		resp = append(resp, mapper.ToLabelResponse(l))
	}
	c.JSON(http.StatusOK, resp)
}

// handleCreateLabel создаёт метку в проекте.
func (s *Server) handleCreateLabel(c *gin.Context) {
	projectID, err := parseProjectID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var req dto.LabelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	l, err := s.labels.Create(c.Request.Context(), middleware.ContextUserID(c), projectID, req.Name, req.Description)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.ToLabelResponse(l))
}

// handleGetLabel возвращает метку проекта.
func (s *Server) handleGetLabel(c *gin.Context) {
	projectID, labelID, err := parseProjectLabel(c)
	if err != nil {
		respondError(c, err)
		return
	}
	l, err := s.labels.Get(c.Request.Context(), middleware.ContextUserID(c), projectID, labelID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToLabelResponse(l))
}

// handleUpdateLabel изменяет метку.
func (s *Server) handleUpdateLabel(c *gin.Context) {
	projectID, labelID, err := parseProjectLabel(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var req dto.LabelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	l, err := s.labels.Update(c.Request.Context(), middleware.ContextUserID(c), projectID, labelID, req.Name, req.Description)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToLabelResponse(l))
}

// handleDeleteLabel удаляет метку.
func (s *Server) handleDeleteLabel(c *gin.Context) {
	projectID, labelID, err := parseProjectLabel(c)
	if err != nil {
		respondError(c, err)
		return
	}
	if err := s.labels.Delete(c.Request.Context(), middleware.ContextUserID(c), projectID, labelID); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
