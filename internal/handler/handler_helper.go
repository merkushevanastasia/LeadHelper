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

// parseProjectID извлекает идентификатор проекта из пути.
func parseProjectID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return 0, entity.ErrInvalidInput
	}
	return id, nil
}

// parseProjectNote извлекает идентификаторы проекта и заметки.
func parseProjectNote(c *gin.Context) (projectID, noteID int64, err error) {
	projectID, err = parseProjectID(c)
	if err != nil {
		return 0, 0, err
	}
	if c.Param("nid") != "" {
		noteID, err = strconv.ParseInt(c.Param("nid"), 10, 64)
		if err != nil {
			return 0, 0, entity.ErrInvalidInput
		}
	}
	return projectID, noteID, nil
}

// handleListNotes возвращает заметки проекта.
func (s *Server) handleListNotes(c *gin.Context) {
	projectID, _, err := parseProjectNote(c)
	if err != nil {
		respondError(c, err)
		return
	}
	notes, err := s.notes.List(c.Request.Context(), middleware.ContextUserID(c), projectID)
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

// handleCreateNote создаёт заметку проекта.
func (s *Server) handleCreateNote(c *gin.Context) {
	projectID, _, err := parseProjectNote(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var req dto.NoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	n, err := s.notes.Create(c.Request.Context(), middleware.ContextUserID(c), projectID, req.Title, req.Content)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.ToNoteResponse(n))
}

// handleGetNote возвращает заметку.
func (s *Server) handleGetNote(c *gin.Context) {
	_, noteID, err := parseProjectNote(c)
	if err != nil {
		respondError(c, err)
		return
	}
	n, err := s.notes.Get(c.Request.Context(), middleware.ContextUserID(c), noteID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToNoteResponse(n))
}

// handleUpdateNote изменяет заметку.
func (s *Server) handleUpdateNote(c *gin.Context) {
	_, noteID, err := parseProjectNote(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var req dto.NoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	n, err := s.notes.Update(c.Request.Context(), middleware.ContextUserID(c), noteID, req.Title, req.Content)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToNoteResponse(n))
}

// handleDeleteNote удаляет заметку.
func (s *Server) handleDeleteNote(c *gin.Context) {
	_, noteID, err := parseProjectNote(c)
	if err != nil {
		respondError(c, err)
		return
	}
	if err := s.notes.Delete(c.Request.Context(), middleware.ContextUserID(c), noteID); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// parseProjectRelease извлекает идентификаторы проекта и релиза.
func parseProjectRelease(c *gin.Context) (projectID, releaseID int64, err error) {
	projectID, err = parseProjectID(c)
	if err != nil {
		return 0, 0, err
	}
	if c.Param("relid") != "" {
		releaseID, err = strconv.ParseInt(c.Param("relid"), 10, 64)
		if err != nil {
			return 0, 0, entity.ErrInvalidInput
		}
	}
	return projectID, releaseID, nil
}

// handleListReleases возвращает релизы проекта.
func (s *Server) handleListReleases(c *gin.Context) {
	projectID, _, err := parseProjectRelease(c)
	if err != nil {
		respondError(c, err)
		return
	}
	releases, err := s.releases.List(c.Request.Context(), middleware.ContextUserID(c), projectID)
	if err != nil {
		respondError(c, err)
		return
	}
	resp := make([]dto.ReleaseResponse, 0, len(releases))
	for _, r := range releases {
		resp = append(resp, mapper.ToReleaseResponse(r))
	}
	c.JSON(http.StatusOK, resp)
}

// handleCreateRelease создаёт релиз проекта.
func (s *Server) handleCreateRelease(c *gin.Context) {
	projectID, _, err := parseProjectRelease(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var req dto.ReleaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	r, err := s.releases.Create(c.Request.Context(), middleware.ContextUserID(c), projectID, req.Version, req.Description, req.ReleasedAt)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.ToReleaseResponse(r))
}

// handleGetRelease возвращает релиз.
func (s *Server) handleGetRelease(c *gin.Context) {
	projectID, releaseID, err := parseProjectRelease(c)
	if err != nil {
		respondError(c, err)
		return
	}
	r, err := s.releases.Get(c.Request.Context(), middleware.ContextUserID(c), projectID, releaseID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToReleaseResponse(r))
}

// handleUpdateRelease изменяет релиз.
func (s *Server) handleUpdateRelease(c *gin.Context) {
	projectID, releaseID, err := parseProjectRelease(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var req dto.ReleaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	r, err := s.releases.Update(c.Request.Context(), middleware.ContextUserID(c), projectID, releaseID, req.Version, req.Description, req.ReleasedAt)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToReleaseResponse(r))
}

// handleDeleteRelease удаляет релиз.
func (s *Server) handleDeleteRelease(c *gin.Context) {
	projectID, releaseID, err := parseProjectRelease(c)
	if err != nil {
		respondError(c, err)
		return
	}
	if err := s.releases.Delete(c.Request.Context(), middleware.ContextUserID(c), projectID, releaseID); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
