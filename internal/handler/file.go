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

// handleListFiles возвращает файлы проекта; при заданном query-параметре
// decomposition_id — файлы конкретной декомпозиции.
func (s *Server) handleListFiles(c *gin.Context) {
	projectID, err := parseProjectID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var decompositionID *int64
	if raw := c.Query("decomposition_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			respondError(c, entity.ErrInvalidInput)
			return
		}
		decompositionID = &id
	}
	files, err := s.files.List(c.Request.Context(), middleware.ContextUserID(c), projectID, decompositionID)
	if err != nil {
		respondError(c, err)
		return
	}
	resp := make([]dto.FileResponse, 0, len(files))
	for _, f := range files {
		resp = append(resp, mapper.ToFileResponse(f))
	}
	c.JSON(http.StatusOK, resp)
}

// handleUploadFile принимает файл (multipart-поле file, опционально
// decomposition_id) и сохраняет его в проекте или декомпозиции.
func (s *Server) handleUploadFile(c *gin.Context) {
	projectID, err := parseProjectID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	var decompositionID *int64
	if raw := c.PostForm("decomposition_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			respondError(c, entity.ErrInvalidInput)
			return
		}
		decompositionID = &id
	}
	fh, err := c.FormFile("file")
	if err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	opened, err := fh.Open()
	if err != nil {
		respondError(c, err)
		return
	}
	defer opened.Close()
	content := make([]byte, fh.Size)
	if _, err := opened.Read(content); err != nil {
		respondError(c, err)
		return
	}
	f, err := s.files.Create(c.Request.Context(), middleware.ContextUserID(c), projectID, decompositionID, fh.Filename, content)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.ToFileResponse(f))
}

// handleDownloadFile отдаёт содержимое файла.
func (s *Server) handleDownloadFile(c *gin.Context) {
	projectID, err := parseProjectID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	fileID, err := strconv.ParseInt(c.Param("fid"), 10, 64)
	if err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	f, err := s.files.Get(c.Request.Context(), middleware.ContextUserID(c), projectID, fileID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.Data(http.StatusOK, "application/octet-stream", f.Content)
	c.Header("Content-Disposition", "attachment; filename="+f.Name)
}

// handleDeleteFile удаляет файл.
func (s *Server) handleDeleteFile(c *gin.Context) {
	projectID, err := parseProjectID(c)
	if err != nil {
		respondError(c, err)
		return
	}
	fileID, err := strconv.ParseInt(c.Param("fid"), 10, 64)
	if err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	if err := s.files.Delete(c.Request.Context(), middleware.ContextUserID(c), projectID, fileID); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// handleExportDecomposition отправляет декомпозицию и её задачи в Jira.
// При сбое отправка повторяется согласно конфигу (число попыток и пауза).
func (s *Server) handleExportDecomposition(c *gin.Context) {
	projectID, decompositionID, err := parseProjectDecomposition(c)
	if err != nil {
		respondError(c, err)
		return
	}
	ownerID := middleware.ContextUserID(c)
	d, err := s.decomps.Get(c.Request.Context(), ownerID, projectID, decompositionID)
	if err != nil {
		respondError(c, err)
		return
	}
	tasks, err := s.tasks.List(c.Request.Context(), ownerID, decompositionID)
	if err != nil {
		respondError(c, err)
		return
	}
	p, err := s.projects.Get(c.Request.Context(), ownerID, projectID)
	if err != nil {
		respondError(c, err)
		return
	}
	keys, err := s.jira.ExportDecomposition(c.Request.Context(), d, tasks, p.JiraProjectKey)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ExportResponse{Keys: keys})
}
