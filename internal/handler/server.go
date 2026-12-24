package handler

import (
	"context"
	"errors"
	"io/fs"
	"leadhelper/internal/middleware"
	"log/slog"
	"mime"
	"net/http"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"leadhelper/internal/config"
	"leadhelper/internal/jira"
	"leadhelper/internal/service"
)

// Server связывает HTTP-роуты gin со всеми сервисами приложения и
// встроенным фронтендом.
type Server struct {
	cfg        config.Config
	logger     *slog.Logger
	auth       *service.AuthService
	projects   *service.ProjectService
	repos      *service.RepositoryService
	branches   *service.BranchService
	decomps    *service.DecompositionService
	tasks      *service.TaskService
	labels     *service.LabelService
	notes      *service.NoteService
	checklists *service.ChecklistService
	releases   *service.ReleaseService
	files      *service.FileService
	jira       *jira.Client
	webFS      fs.FS
	router     *gin.Engine
	httpServer *http.Server
}

// NewServer создаёт HTTP-сервер. webFS — встроенный фронтенд; tokenTTL и
// rememberTTL берутся из конфигурации и определяют срок cookie-токена.
func NewServer(
	cfg config.Config,
	logger *slog.Logger,
	auth *service.AuthService,
	projects *service.ProjectService,
	repos *service.RepositoryService,
	branches *service.BranchService,
	decomps *service.DecompositionService,
	tasks *service.TaskService,
	labels *service.LabelService,
	notes *service.NoteService,
	checklists *service.ChecklistService,
	releases *service.ReleaseService,
	files *service.FileService,
	jiraClient *jira.Client,
	webFS fs.FS,
) *Server {
	return &Server{
		cfg: cfg, logger: logger, auth: auth, projects: projects, repos: repos, branches: branches,
		decomps: decomps, tasks: tasks, labels: labels, notes: notes, checklists: checklists,
		releases: releases, files: files, jira: jiraClient, webFS: webFS,
	}
}

// SetupRoutes регистрирует все маршруты API и отдачу фронтенда.
func (s *Server) SetupRoutes() {
	if gin.Mode() == gin.DebugMode {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery(), middleware.TraceIDMiddleware(), middleware.DebugLogMiddleware(s.logger), middleware.RequestLogMiddleware(s.logger), middleware.GzipMiddleware())

	api := r.Group("/api")
	public := api.Group("")
	{
		public.POST("/user/register", s.handleRegister)
		public.POST("/user/login", s.handleLogin)
	}
	authed := api.Group("")
	authed.Use(middleware.AuthMiddleware(s.auth.ParseToken))
	{
		authed.POST("/user/logout", s.handleLogout)
		authed.GET("/user/me", s.handleMe)

		authed.GET("/projects", s.handleListProjects)
		authed.POST("/projects", s.handleCreateProject)
		authed.GET("/projects/:id", s.handleGetProject)
		authed.PUT("/projects/:id", s.handleUpdateProject)
		authed.DELETE("/projects/:id", s.handleDeleteProject)

		authed.GET("/repositories", s.handleListRepositories)
		authed.POST("/repositories", s.handleCreateRepository)
		authed.GET("/repositories/:id", s.handleGetRepository)
		authed.PUT("/repositories/:id", s.handleUpdateRepository)
		authed.DELETE("/repositories/:id", s.handleDeleteRepository)
		authed.GET("/projects/:id/repositories", s.handleListProjectRepositories)

		authed.GET("/projects/:id/labels", s.handleListLabels)
		authed.POST("/projects/:id/labels", s.handleCreateLabel)
		authed.GET("/projects/:id/labels/:lid", s.handleGetLabel)
		authed.PUT("/projects/:id/labels/:lid", s.handleUpdateLabel)
		authed.DELETE("/projects/:id/labels/:lid", s.handleDeleteLabel)

		authed.GET("/projects/:id/branches", s.handleListBranches)
		authed.GET("/repositories/:id/branches", s.handleListRepoBranches)
		authed.POST("/repositories/:id/branches", s.handleCreateBranch)
		authed.GET("/branches/:id", s.handleGetBranch)
		authed.PUT("/branches/:id", s.handleUpdateBranch)
		authed.DELETE("/branches/:id", s.handleDeleteBranch)

		authed.GET("/projects/:id/decompositions", s.handleListDecompositions)
		authed.POST("/projects/:id/decompositions", s.handleCreateDecomposition)
		authed.GET("/projects/:id/decompositions/:did", s.handleGetDecomposition)
		authed.PUT("/projects/:id/decompositions/:did", s.handleUpdateDecomposition)
		authed.DELETE("/projects/:id/decompositions/:did", s.handleDeleteDecomposition)

		authed.GET("/projects/:id/decompositions/:did/tasks", s.handleListTasks)
		authed.POST("/projects/:id/decompositions/:did/tasks", s.handleCreateTask)
		authed.GET("/tasks/:tid", s.handleGetTask)
		authed.GET("/tasks/:tid/export", s.handleExportTaskFile)
		authed.GET("/tasks/:tid/description", s.handleTaskDescription)
		authed.PUT("/tasks/:tid", s.handleUpdateTask)
		authed.DELETE("/tasks/:tid", s.handleDeleteTask)

		authed.GET("/projects/:id/notes", s.handleListNotes)
		authed.POST("/projects/:id/notes", s.handleCreateNote)
		authed.GET("/projects/:id/notes/:nid", s.handleGetNote)
		authed.PUT("/projects/:id/notes/:nid", s.handleUpdateNote)
		authed.DELETE("/projects/:id/notes/:nid", s.handleDeleteNote)
		authed.GET("/projects/:id/notes-export", s.handleExportProjectNotes)
		authed.GET("/repositories/:id/notes", s.handleListRepoNotes)
		authed.POST("/repositories/:id/notes", s.handleCreateRepoNote)
		authed.GET("/repositories/:id/notes-export", s.handleExportRepoNotes)

		authed.GET("/projects/:id/releases", s.handleListReleases)
		authed.POST("/projects/:id/releases", s.handleCreateRelease)
		authed.GET("/projects/:id/releases/:relid", s.handleGetRelease)
		authed.PUT("/projects/:id/releases/:relid", s.handleUpdateRelease)
		authed.DELETE("/projects/:id/releases/:relid", s.handleDeleteRelease)

		authed.GET("/projects/:id/files", s.handleListFiles)
		authed.POST("/projects/:id/files", s.handleUploadFile)
		authed.GET("/projects/:id/files/:fid/download", s.handleDownloadFile)
		authed.DELETE("/projects/:id/files/:fid", s.handleDeleteFile)

		authed.POST("/projects/:id/decompositions/:did/export", s.handleExportDecomposition)
		authed.GET("/projects/:id/decompositions/:did/export.csv", s.handleExportDecompositionCSV)

		authed.GET("/projects/:id/checklist-items", s.handleListChecklistItems)
		authed.POST("/projects/:id/checklist-items", s.handleCreateChecklistItem)
		authed.PUT("/checklist-items/:iid", s.handleUpdateChecklistItem)
		authed.DELETE("/checklist-items/:iid", s.handleDeleteChecklistItem)
	}

	// Фронтенд: статические файлы и SPA-fallback на index.html.
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, errorBody{Error: "маршрут не найден"})
			return
		}
		s.serveStatic(c)
	})
	r.GET("/", func(c *gin.Context) { s.serveStatic(c) })
	s.router = r
}

// serveStatic отдаёт файл из встроенного фронтенда; неизвестные пути
// отдают index.html (SPA-роутинг на клиенте).
// Это полностью сделал ИИ! Фронт не трогала, но нужен для удобства!
func (s *Server) serveStatic(c *gin.Context) {
	name := strings.TrimPrefix(c.Request.URL.Path, "/")
	if name == "" {
		name = "index.html"
	}
	name = path.Clean(name)
	data, err := fs.ReadFile(s.webFS, name)
	if err != nil {
		data, err = fs.ReadFile(s.webFS, "index.html")
		if err != nil {
			c.String(http.StatusNotFound, "not found")
			return
		}
		name = "index.html"
	}
	if ext := path.Ext(name); ext != "" {
		if ct := mime.TypeByExtension(ext); ct != "" {
			c.Data(http.StatusOK, ct, data)
			return
		}
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", data)
}

// Run запускает HTTP-сервер на указанном адресе и корректно завершает
// работу по сигналу ОС (graceful shutdown).
func (s *Server) Run(addr string) error {
	s.SetupRoutes()
	s.httpServer = &http.Server{
		Addr:              addr,
		Handler:           s.router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.httpServer.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return s.httpServer.Shutdown(shutdownCtx)
	}
}

// Handler возвращает настроенный gin-роутер.
func (s *Server) Handler() http.Handler {
	s.SetupRoutes()
	return s.router
}
