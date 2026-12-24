package service

import (
	"context"
	"errors"
	"leadhelper/internal/repository"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"leadhelper/internal/model/entity"
)

const (
	// MinLoginLength — минимальная длина логина.
	MinLoginLength = 3
	// MinPasswordLength — минимальная длина пароля.
	MinPasswordLength = 6
)

// AuthService аутентифицирует пользователей и выпускает JWT-токены.
type AuthService struct {
	users       repository.UserRepository
	secret      []byte
	tokenTTL    time.Duration
	rememberTTL time.Duration
}

// NewAuthService создаёт сервис аутентификации. secret — ключ подписи JWT,
// tokenTTL — время жизни обычного токена, rememberTTL — время жизни токена
// «запомнить меня».
func NewAuthService(users repository.UserRepository, secret string, tokenTTL, rememberTTL time.Duration) *AuthService {
	return &AuthService{
		users:       users,
		secret:      []byte(secret),
		tokenTTL:    tokenTTL,
		rememberTTL: rememberTTL,
	}
}

// Register регистрирует нового пользователя по паре логин/пароль и
// сразу аутентифицирует его: возвращает созданного пользователя и
// JWT-токен. Возвращает ErrInvalidInput при некорректных данных и
// ErrLoginTaken, если логин уже занят.
func (s *AuthService) Register(ctx context.Context, login, password string) (entity.User, string, error) {
	if err := validateCredentials(login, password); err != nil {
		return entity.User{}, "", err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return entity.User{}, "", err
	}
	user, err := s.users.Create(ctx, entity.User{
		Login:        login,
		PasswordHash: string(hash),
		Name:         login,
	})
	if err != nil {
		return entity.User{}, "", err
	}
	token, err := s.GenerateToken(user.ID, s.tokenTTL)
	if err != nil {
		return entity.User{}, "", err
	}
	return user, token, nil
}

// Login аутентифицирует пользователя по паре логин/пароль и возвращает
// пользователя и JWT-токен. Возвращает ErrInvalidCredentials при неверной
// паре или отсутствии пользователя.
func (s *AuthService) Login(ctx context.Context, login, password string) (entity.User, string, error) {
	user, err := s.users.GetByLogin(ctx, login)
	if err != nil {
		if errors.Is(err, entity.ErrNotFound) {
			return entity.User{}, "", entity.ErrInvalidCredentials
		}
		return entity.User{}, "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return entity.User{}, "", entity.ErrInvalidCredentials
	}
	token, err := s.GenerateToken(user.ID, s.tokenTTL)
	if err != nil {
		return entity.User{}, "", err
	}
	return user, token, nil
}

// GenerateToken выпускает JWT-токен (HS256) для пользователя с временем
// жизни ttl.
func (s *AuthService) GenerateToken(userID int64, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
}

// ParseToken проверяет JWT-токен и возвращает идентификатор пользователя.
// Возвращает ErrInvalidCredentials, если подпись некорректна или срок
// истёк.
func (s *AuthService) ParseToken(tokenString string) (int64, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, entity.ErrInvalidCredentials
		}
		return s.secret, nil
	})
	if err != nil {
		return 0, entity.ErrInvalidCredentials
	}
	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok || !token.Valid {
		return 0, entity.ErrInvalidCredentials
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		return 0, entity.ErrInvalidCredentials
	}
	return userID, nil
}

// validateCredentials проверяет минимальные требования к логину и паролю.
func validateCredentials(login, password string) error {
	if len(login) < MinLoginLength || len(password) < MinPasswordLength {
		return entity.ErrInvalidInput
	}
	return nil
}

// User возвращает пользователя по его идентификатору. Используется
// HTTP-слоем для выдачи данных текущего аутентифицированного пользователя.
func (s *AuthService) User(ctx context.Context, userID int64) (entity.User, error) {
	return s.users.GetByID(ctx, userID)
}
