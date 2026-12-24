package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	// TokenCookieName — имя cookie, в котором передаётся JWT.
	TokenCookieName = "leadhelper_token"
	// UserIDKey — ключ контекста gin, в котором хранится ID пользователя.
	UserIDKey = "userID"
)

var (
	// ErrMissingCredentials — запрос без учётных данных (нет токена).
	ErrMissingCredentials = errors.New("требуется авторизация")
	// ErrInvalidToken — токен отсутствует или невалиден.
	ErrInvalidToken = errors.New("недействительный токен")
)

// ContextUserID извлекает ID аутентифицированного пользователя из контекста.
func ContextUserID(c *gin.Context) int64 {
	v, ok := c.Get(UserIDKey)
	if !ok {
		return 0
	}
	id, _ := v.(int64)
	return id
}

// AuthMiddleware проверяет JWT в cookie leadhelper_token или в заголовке
// Authorization (схема Bearer) и кладёт ID пользователя в контекст запроса.
// При отсутствии или невалидности токена возвращает 401.
func AuthMiddleware(parse func(tokenString string) (int64, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := ""
		if ck, err := c.Cookie(TokenCookieName); err == nil && ck != "" {
			token = ck
		} else if h := c.GetHeader("Authorization"); h != "" {
			if rest, ok := strings.CutPrefix(h, "Bearer "); ok && rest != "" {
				token = rest
			}
		}
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": ErrMissingCredentials.Error()})
			return
		}
		userID, err := parse(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": ErrInvalidToken.Error()})
			return
		}
		c.Set(UserIDKey, userID)
		c.Next()
	}
}
