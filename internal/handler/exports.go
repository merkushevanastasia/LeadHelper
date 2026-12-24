package handler

import (
	"leadhelper/internal/mapper"
	"leadhelper/internal/middleware"
	"leadhelper/internal/model/dto"
	"net/http"

	"github.com/gin-gonic/gin"

	"leadhelper/internal/model/entity"
)

// handleListRepoNotes возвращает заметки выбранного репозитория (информация о
// запуске, важная информация и т.п.).
func (s *Server) handleListRepoNotes(c *gin.Context) {
	repoID, err := parseRepoID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	notes, err := s.notes.ListByRepository(c.Request.Context(), middleware.ContextUserID(c), repoID)
	if err != nil {
		respondError(c, err)
		return
	}
	resp := make([]dto.NoteResponse, 0, len(notes))
	for _, n := range notes {
		resp = append(resp, mapper.ToNoteResponse(n))
	}
	c.JSON(http.StatusOK, resp)
}

// handleCreateRepoNote создаёт заметку репозитория.
func (s *Server) handleCreateRepoNote(c *gin.Context) {
	repoID, err := parseRepoID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var req dto.NoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	n, err := s.notes.CreateRepoNote(c.Request.Context(), middleware.ContextUserID(c), repoID, req.Title, req.Content)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.ToNoteResponse(n))
}

// handleExportRepoNotes выгружает все заметки репозитория в markdown-файл.
func (s *Server) handleExportRepoNotes(c *gin.Context) {
	repoID, err := parseRepoID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	filename, md, err := s.notes.ExportRepoNotes(c.Request.Context(), middleware.ContextUserID(c), repoID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.Header("Content-Disposition", "attachment; filename=\""+filename+"\"")
	c.Data(http.StatusOK, "text/markdown; charset=utf-8", []byte(md))
}

// handleExportProjectNotes выгружает все заметки проекта в markdown-файл.
func (s *Server) handleExportProjectNotes(c *gin.Context) {
	projectID, err := parseProjectID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	filename, md, err := s.notes.ExportProjectNotes(c.Request.Context(), middleware.ContextUserID(c), projectID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.Header("Content-Disposition", "attachment; filename=\""+filename+"\"")
	c.Data(http.StatusOK, "text/markdown; charset=utf-8", []byte(md))
}

// handleExportDecompositionCSV выгружает всю декомпозицию в CSV для ручного
// импорта задач в Jira.
func (s *Server) handleExportDecompositionCSV(c *gin.Context) {
	projectID, decompositionID, err := parseProjectDecomposition(c)
	if err != nil {
		respondError(c, err)
		return
	}
	filename, csvData, err := s.decomps.ExportCSV(c.Request.Context(), middleware.ContextUserID(c), projectID, decompositionID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.Header("Content-Disposition", "attachment; filename=\""+filename+"\"")
	c.Data(http.StatusOK, "text/csv; charset=utf-8", []byte(csvData))
}
