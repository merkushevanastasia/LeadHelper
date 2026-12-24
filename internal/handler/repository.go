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

// parseRepoID извлекает идентификатор репозитория из пути.
func parseRepoID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return 0, entity.ErrInvalidInput
	}
	return id, nil
}

// handleListRepositories возвращает все репозитории пользователя.
func (s *Server) handleListRepositories(c *gin.Context) {
	repos, err := s.repos.ListOwned(c.Request.Context(), middleware.ContextUserID(c))
	if err != nil {
		respondError(c, err)
		return
	}
	resp := make([]dto.RepositoryResponse, 0, len(repos))
	for _, r := range repos {
		resp = append(resp, mapper.ToRepositoryResponse(r))
	}
	c.JSON(http.StatusOK, resp)
}

// handleListProjectRepositories возвращает репозитории выбранного проекта.
func (s *Server) handleListProjectRepositories(c *gin.Context) {
	projectID, err := parseProjectID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	repos, err := s.repos.ListByProject(c.Request.Context(), middleware.ContextUserID(c), projectID)
	if err != nil {
		respondError(c, err)
		return
	}
	resp := make([]dto.RepositoryResponse, 0, len(repos))
	for _, r := range repos {
		resp = append(resp, mapper.ToRepositoryResponse(r))
	}
	c.JSON(http.StatusOK, resp)
}

// handleCreateRepository создаёт репозиторий и привязывает его к проектам.
func (s *Server) handleCreateRepository(c *gin.Context) {
	var req dto.RepositoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	r, err := s.repos.Create(c.Request.Context(), middleware.ContextUserID(c), req.Name, req.Description, req.Link, req.ProjectIDs)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.ToRepositoryResponse(r))
}

// handleGetRepository возвращает репозиторий.
func (s *Server) handleGetRepository(c *gin.Context) {
	repoID, err := parseRepoID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	r, err := s.repos.Get(c.Request.Context(), middleware.ContextUserID(c), repoID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToRepositoryResponse(r))
}

// handleUpdateRepository изменяет репозиторий и его связи с проектами.
func (s *Server) handleUpdateRepository(c *gin.Context) {
	repoID, err := parseRepoID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var req dto.RepositoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	r, err := s.repos.Update(c.Request.Context(), middleware.ContextUserID(c), repoID, req.Name, req.Description, req.Link, req.ProjectIDs)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToRepositoryResponse(r))
}

// handleDeleteRepository удаляет репозиторий.
func (s *Server) handleDeleteRepository(c *gin.Context) {
	repoID, err := parseRepoID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	if err := s.repos.Delete(c.Request.Context(), middleware.ContextUserID(c), repoID); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
