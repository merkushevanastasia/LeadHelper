package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"leadhelper/internal/model/entity"
)

// errorBody — стандартный формат ошибки API.
type errorBody struct {
	// Error — человекочитаемое описание ошибки.
	Error string `json:"error"`
}

// respondError переводит доменную ошибку в HTTP-код и отправляет JSON-ответ.
// Неизвестные ошибки соответствуют 500.
func respondError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, entity.ErrInvalidInput):
		status = http.StatusBadRequest
	case errors.Is(err, entity.ErrInvalidCredentials):
		status = http.StatusUnauthorized
	case errors.Is(err, entity.ErrForbidden):
		status = http.StatusForbidden
	case errors.Is(err, entity.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, entity.ErrLoginTaken), errors.Is(err, entity.ErrNameTaken):
		status = http.StatusConflict
	}
	c.JSON(status, errorBody{Error: err.Error()})
}
