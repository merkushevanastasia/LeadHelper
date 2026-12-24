package handler

import (
	"fmt"
	"leadhelper/internal/mapper"
	"leadhelper/internal/middleware"
	"leadhelper/internal/model/dto"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"leadhelper/internal/model/entity"
)

// parseProjectDecomposition извлекает идентификаторы проекта и декомпозиции.
func parseProjectDecomposition(c *gin.Context) (projectID, decompositionID int64, err error) {
	projectID, err = strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return 0, 0, entity.ErrInvalidInput
	}
	if c.Param("did") != "" {
		decompositionID, err = strconv.ParseInt(c.Param("did"), 10, 64)
		if err != nil {
			return 0, 0, entity.ErrInvalidInput
		}
	}
	return projectID, decompositionID, nil
}

// handleListDecompositions возвращает декомпозиции проекта.
func (s *Server) handleListDecompositions(c *gin.Context) {
	projectID, _, err := parseProjectDecomposition(c)
	if err != nil {
		respondError(c, err)
		return
	}
	decomps, err := s.decomps.List(c.Request.Context(), middleware.ContextUserID(c), projectID)
	if err != nil {
		respondError(c, err)
		return
	}
	resp := make([]dto.DecompositionResponse, 0, len(decomps))
	for _, d := range decomps {
		resp = append(resp, mapper.ToDecompositionResponse(d))
	}
	c.JSON(http.StatusOK, resp)
}

// handleCreateDecomposition создаёт декомпозицию в проекте.
func (s *Server) handleCreateDecomposition(c *gin.Context) {
	projectID, _, err := parseProjectDecomposition(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var req dto.DecompositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	d, err := s.decomps.Create(c.Request.Context(), middleware.ContextUserID(c), projectID, req.Title, req.Description)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.ToDecompositionResponse(d))
}

// handleGetDecomposition возвращает декомпозицию.
func (s *Server) handleGetDecomposition(c *gin.Context) {
	projectID, decompositionID, err := parseProjectDecomposition(c)
	if err != nil {
		respondError(c, err)
		return
	}
	d, err := s.decomps.Get(c.Request.Context(), middleware.ContextUserID(c), projectID, decompositionID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToDecompositionResponse(d))
}

// handleUpdateDecomposition изменяет декомпозицию.
func (s *Server) handleUpdateDecomposition(c *gin.Context) {
	projectID, decompositionID, err := parseProjectDecomposition(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var req dto.DecompositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	d, err := s.decomps.Update(c.Request.Context(), middleware.ContextUserID(c), projectID, decompositionID, req.Title, req.Description)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToDecompositionResponse(d))
}

// handleDeleteDecomposition удаляет декомпозицию.
func (s *Server) handleDeleteDecomposition(c *gin.Context) {
	projectID, decompositionID, err := parseProjectDecomposition(c)
	if err != nil {
		respondError(c, err)
		return
	}
	if err := s.decomps.Delete(c.Request.Context(), middleware.ContextUserID(c), projectID, decompositionID); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// handleListTasks возвращает задачи декомпозиции.
func (s *Server) handleListTasks(c *gin.Context) {
	_, decompositionID, err := parseProjectDecomposition(c)
	if err != nil {
		respondError(c, err)
		return
	}
	tasks, err := s.tasks.List(c.Request.Context(), middleware.ContextUserID(c), decompositionID)
	if err != nil {
		respondError(c, err)
		return
	}
	resp := make([]dto.TaskResponse, 0, len(tasks))
	for _, t := range tasks {
		resp = append(resp, mapper.ToTaskResponse(t))
	}
	c.JSON(http.StatusOK, resp)
}

// handleCreateTask создаёт задачу в декомпозиции.
func (s *Server) handleCreateTask(c *gin.Context) {
	_, decompositionID, err := parseProjectDecomposition(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var req dto.TaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	t, err := s.tasks.Create(c.Request.Context(), middleware.ContextUserID(c), decompositionID, mapper.ToEntityTask(req, decompositionID))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.ToTaskResponse(t))
}

// handleGetTask возвращает задачу по её идентификатору.
func (s *Server) handleGetTask(c *gin.Context) {
	taskID, err := strconv.ParseInt(c.Param("tid"), 10, 64)
	if err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	t, err := s.tasks.Get(c.Request.Context(), middleware.ContextUserID(c), taskID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToTaskResponse(t))
}

// handleExportTaskFile отдаёт задачу как файл Markdown для скачивания:
// заголовок, тип, даты, связи и полное собранное описание задачи.
func (s *Server) handleExportTaskFile(c *gin.Context) {
	taskID, err := strconv.ParseInt(c.Param("tid"), 10, 64)
	if err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	filename, content, err := s.tasks.ExportFile(c.Request.Context(), middleware.ContextUserID(c), taskID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Data(http.StatusOK, "text/markdown; charset=utf-8", []byte(content))
}

// handleTaskDescription возвращает собранное описание задачи в wiki-разметке
// (как выглядит/уходит в Confluence) для предпросмотра на странице задачи.
func (s *Server) handleTaskDescription(c *gin.Context) {
	taskID, err := strconv.ParseInt(c.Param("tid"), 10, 64)
	if err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	desc, err := s.tasks.Description(c.Request.Context(), middleware.ContextUserID(c), taskID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"description": desc})
}

// handleUpdateTask изменяет задачу.
func (s *Server) handleUpdateTask(c *gin.Context) {
	taskID, err := strconv.ParseInt(c.Param("tid"), 10, 64)
	if err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	var req dto.TaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	t, err := s.tasks.Update(c.Request.Context(), middleware.ContextUserID(c), taskID, mapper.ToEntityTask(req, 0))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToTaskResponse(t))
}

// handleDeleteTask удаляет задачу.
func (s *Server) handleDeleteTask(c *gin.Context) {
	taskID, err := strconv.ParseInt(c.Param("tid"), 10, 64)
	if err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	if err := s.tasks.Delete(c.Request.Context(), middleware.ContextUserID(c), taskID); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
