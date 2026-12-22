package handler

import (
	"leadhelper/internal/mapper"
	"leadhelper/internal/middleware"
	"leadhelper/internal/model/dto"
	"net/http"

	"github.com/gin-gonic/gin"

	"leadhelper/internal/model/entity"
)

// handleRegister регистрирует нового пользователя и автоматически
// аутентифицирует его: 200 — успех, 400 — неверный формат, 409 — логин занят,
// 500 — внутренняя ошибка. Токен выдаётся в cookie и в теле ответа.
func (s *Server) handleRegister(c *gin.Context) {
	var req dto.AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		s.logger.Warn("register: bind error", "err", err.Error())
		respondError(c, entity.ErrInvalidInput)
		return
	}
	user, token, err := s.auth.Register(c.Request.Context(), req.Login, req.Password)
	if err != nil {
		respondError(c, err)
		return
	}
	s.setAuthCookie(c, token, req.Remember)
	c.JSON(http.StatusOK, dto.AuthResponse{User: mapper.ToUserResponse(user), Token: token})
}

// handleLogin аутентифицирует пользователя по паре логин/пароль: 200 — успех,
// 400 — неверный формат, 401 — неверная пара логин/пароль, 500 — внутренняя
// ошибка.
func (s *Server) handleLogin(c *gin.Context) {
	var req dto.AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, entity.ErrInvalidInput)
		return
	}
	user, token, err := s.auth.Login(c.Request.Context(), req.Login, req.Password)
	if err != nil {
		respondError(c, err)
		return
	}
	s.setAuthCookie(c, token, req.Remember)
	c.JSON(http.StatusOK, dto.AuthResponse{User: mapper.ToUserResponse(user), Token: token})
}

// handleLogout удаляет cookie аутентификации.
func (s *Server) handleLogout(c *gin.Context) {
	c.SetCookie(middleware.TokenCookieName, "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// handleMe возвращает данные текущего аутентифицированного пользователя.
func (s *Server) handleMe(c *gin.Context) {
	userID := middleware.ContextUserID(c)
	user, err := s.auth.User(c.Request.Context(), userID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToUserResponse(user))
}

// setAuthCookie выставляет JWT в cookie; rememberTTL даёт «запомнить меня».
func (s *Server) setAuthCookie(c *gin.Context, token string, remember bool) {
	ttl := s.cfg.Auth.TokenTTL
	if remember {
		ttl = s.cfg.Auth.RememberTTL
	}
	c.SetCookie(middleware.TokenCookieName, token, int(ttl.Seconds()), "/", "", false, true)
}
