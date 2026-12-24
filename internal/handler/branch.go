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

// parseBranchID извлекает идентификатор ветки из пути.
func parseBranchID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return 0, entity.ErrInvalidInput
	}
	return id, nil
}

// handleListBranches возвращает ветки выбранного проекта.
func (s *Server) handleListBranches(c *gin.Context) {
	projectID, err := parseProjectID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	branches, err := s.branches.ListByProject(c.Request.Context(), middleware.ContextUserID(c), projectID)
	if err != nil {
		respondError(c, err)
		return
	}
	resp := make([]dto.BranchResponse, 0, len(branches))
	for _, b := range branches {
		resp = append(resp, mapper.ToBranchResponse(b))
	}
	c.JSON(http.StatusOK, resp)
}

// handleListRepoBranches возвращает ветки выбранного репозитория.
func (s *Server) handleListRepoBranches(c *gin.Context) {
	repoID, err := parseRepoID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	branches, err := s.branches.ListByRepository(c.Request.Context(), middleware.ContextUserID(c), repoID)
	if err != nil {
		respondError(c, err)
		return
	}
	resp := make([]dto.BranchResponse, 0, len(branches))
	for _, b := range branches {
		resp = append(resp, mapper.ToBranchResponse(b))
	}
	c.JSON(http.StatusOK, resp)
}

// handleCreateBranch создаёт ветку выбранного репозитория.
func (s *Server) handleCreateBranch(c *gin.Context) {
	repoID, err := parseRepoID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var req dto.BranchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	b, err := s.branches.Create(c.Request.Context(), middleware.ContextUserID(c), repoID, req.Name, req.Purpose, req.Link)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.ToBranchResponse(b))
}

// handleGetBranch возвращает ветку: её назначение и ссылку.
func (s *Server) handleGetBranch(c *gin.Context) {
	branchID, err := parseBranchID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	b, err := s.branches.Get(c.Request.Context(), middleware.ContextUserID(c), branchID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToBranchResponse(b))
}

// handleUpdateBranch изменяет ветку; repository_id в теле необязателен.
func (s *Server) handleUpdateBranch(c *gin.Context) {
	branchID, err := parseBranchID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var req dto.BranchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	var repoID *int64
	if req.RepositoryID != 0 {
		repoID = &req.RepositoryID
	}
	b, err := s.branches.Update(c.Request.Context(), middleware.ContextUserID(c), branchID, req.Name, req.Purpose, req.Link, repoID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToBranchResponse(b))
}

// handleDeleteBranch удаляет ветку.
func (s *Server) handleDeleteBranch(c *gin.Context) {
	branchID, err := parseBranchID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	if err := s.branches.Delete(c.Request.Context(), middleware.ContextUserID(c), branchID); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
