// Package di — внедрение зависимостей приложения.
package di

import "leadhelper/internal/handler"

// App объединяет готовые к работе компоненты приложения.
type App struct {
	// Server — HTTP-сервер со всеми маршрутами API и фронтендом.
	Server *handler.Server
}
