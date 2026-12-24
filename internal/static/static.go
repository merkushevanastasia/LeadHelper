// Package static содержит встроенный фронтенд приложения (SPA, современная тема
// admin) и предоставляет его файлы через embed.FS для отдачи HTTP-сервером.
package static

import "embed"

// Files — встроенные файлы фронтенда.
//
//go:embed index.html app.js css/* js/*
var Files embed.FS
