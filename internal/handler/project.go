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

// handleListProjects возвращает список проектов текущего пользователя.
func (s *Server) handleListProjects(c *gin.Context) {
	projects, err := s.projects.List(c.Request.Context(), middleware.ContextUserID(c))
	if err != nil {
		respondError(c, err)
		return
	}
	resp := make([]dto.ProjectResponse, 0, len(projects))
	for _, p := range projects {
		resp = append(resp, mapper.ToProjectResponse(p))
	}
	c.JSON(http.StatusOK, resp)
}

// handleCreateProject создаёт новый проект.
func (s *Server) handleCreateProject(c *gin.Context) {
	var req dto.ProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	p, err := s.projects.Create(c.Request.Context(), middleware.ContextUserID(c), req.Name, req.Description, req.JiraProjectKey)
	if err != nil {
		respondError(c, err)
		return
	}
	if err := s.repos.BindToProject(c.Request.Context(), middleware.ContextUserID(c), p.ID, req.RepositoryIDs); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.ToProjectResponse(p))
}

// handleGetProject возвращает проект по идентификатору из пути.
func (s *Server) handleGetProject(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	p, err := s.projects.Get(c.Request.Context(), middleware.ContextUserID(c), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToProjectResponse(p))
}

// handleUpdateProject изменяет название и описание проекта.
func (s *Server) handleUpdateProject(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	var req dto.ProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	p, err := s.projects.Update(c.Request.Context(), middleware.ContextUserID(c), id, req.Name, req.Description, req.JiraProjectKey)
	if err != nil {
		respondError(c, err)
		return
	}
	if err := s.repos.BindToProject(c.Request.Context(), middleware.ContextUserID(c), id, req.RepositoryIDs); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToProjectResponse(p))
}

// handleDeleteProject удаляет проект.
func (s *Server) handleDeleteProject(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	if err := s.projects.Delete(c.Request.Context(), middleware.ContextUserID(c), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
