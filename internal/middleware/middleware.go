package middleware

import (
	"bytes"
	"compress/gzip"
	"io"
	"leadhelper/internal/constants"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	// maxLoggedBody — максимальный размер тела (в байтах), логируемого
	// в debug-логах; большие тела обрезаются.
	maxLoggedBody = 64 * 1024
	// traceIDKey — ключ контекста gin для идентификатора трассировки.
	traceIDKey = "traceID"
)

// TraceIDMiddleware обеспечивает сквозной идентификатор запроса (traceId):
// берёт его из заголовка X-Request-ID или генерирует новый UUID, кладёт в
// контекст gin и возвращает в заголовке ответа. Идентификатор доступен
// логам остальных слоёв через TraceIDFromContext.
func TraceIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := c.GetHeader(constants.TraceIDHeader)
		if traceID == "" {
			traceID = uuid.NewString()
		}
		c.Set(traceIDKey, traceID)
		c.Header(constants.TraceIDHeader, traceID)
		c.Next()
	}
}

// TraceIDFromContext возвращает идентификатор трассировки текущего запроса
// (пустая строка, если middleware не установлен).
func TraceIDFromContext(c *gin.Context) string {
	v, ok := c.Get(traceIDKey)
	if !ok {
		return ""
	}
	id, _ := v.(string)
	return id
}

// DebugLogMiddleware логирует на уровне debug ПОЛНОСТЬЮ каждый запрос и
// ответ: метод, путь, query, заголовки (включая токены), тело запроса,
// статус, заголовки ответа и тело ответа. Тела обрезняются до 64KiB;
// gzip-тела запросов распаковываются для лога (оригинал не меняется).
// Middleware должен стоять ДО GzipMiddleware, чтобы логировать
// несжатое тело ответа.
func DebugLogMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		reqBody, _ := readRequestBody(c.Request)
		cw := &captureWriter{ResponseWriter: c.Writer}
		c.Writer = cw
		start := time.Now()
		c.Next()

		fields := []any{
			"trace_id", TraceIDFromContext(c),
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"query", c.Request.URL.RawQuery,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"request_headers", headerMap(c.Request.Header),
			"request_body", truncate(string(reqBody)),
			"response_headers", headerMap(c.Writer.Header()),
			"response_body", truncate(cw.body.String()),
		}
		logger.Debug("http exchange", fields...)
	}
}

// readRequestBody читает тело запроса и восстанавливает его для обработчика;
// gzip-тело дополнительно распаковывается для логирования.
func readRequestBody(r *http.Request) ([]byte, error) {
	if r.Body == nil {
		return nil, nil
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	if strings.EqualFold(r.Header.Get("Content-Encoding"), "gzip") {
		if zr, err := gzip.NewReader(bytes.NewReader(raw)); err == nil {
			defer zr.Close()
			if plain, err := io.ReadAll(zr); err == nil {
				return plain, nil
			}
		}
	}
	return raw, nil
}

// captureWriter перехватывает тело ответа для debug-лога, транслируя его
// дальше без изменений.
type captureWriter struct {
	gin.ResponseWriter
	body bytes.Buffer
}

// Write транслирует данные и запоминает копию для лога.
func (w *captureWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// WriteString транслирует строку и запоминает копию для лога.
func (w *captureWriter) WriteString(s string) (int, error) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

// headerMap превращает заголовки в map для логов.
func headerMap(h http.Header) map[string][]string {
	out := make(map[string][]string, len(h))
	for k, v := range h {
		out[k] = v
	}
	return out
}

// truncate обрезает строку до maxLoggedBody с пометкой.
func truncate(s string) string {
	if len(s) <= maxLoggedBody {
		return s
	}
	return s[:maxLoggedBody] + "...(truncated)"
}

// GzipMiddleware поддерживает сжатие данных HTTP-запросов и ответов:
// запросы с Content-Encoding: gzip распаковываются, а ответы для клиентов,
// указавших Accept-Encoding: gzip, сжимаются.
func GzipMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.EqualFold(c.GetHeader("Content-Encoding"), "gzip") && c.Request.Body != nil {
			zr, err := gzip.NewReader(c.Request.Body)
			if err == nil {
				defer zr.Close()
				c.Request.Body = zr
			}
		}
		if !acceptsGzip(c.GetHeader("Accept-Encoding")) || c.Request.Method == http.MethodHead {
			c.Next()
			return
		}
		gz := newGzipResponseWriter(c.Writer)
		c.Writer = gz
		c.Next()
		gz.finish()
	}
}

// acceptsGzip проверяет, разрешает ли клиент сжатие gzip.
func acceptsGzip(acceptEncoding string) bool {
	for _, part := range strings.Split(acceptEncoding, ",") {
		if strings.EqualFold(strings.TrimSpace(part), "gzip") {
			return true
		}
	}
	return false
}

// gzipResponseWriter сжимает тело ответа и подставляет заголовки gzip.
type gzipResponseWriter struct {
	gin.ResponseWriter
	zw     *gzip.Writer
	header bool
}

// newGzipResponseWriter создаёт обёртку gin.ResponseWriter с gzip-сжатием.
func newGzipResponseWriter(w gin.ResponseWriter) *gzipResponseWriter {
	return &gzipResponseWriter{ResponseWriter: w, zw: gzip.NewWriter(w)}
}

// WriteHeader фиксирует заголовки сжатия один раз, до первого Write.
func (g *gzipResponseWriter) WriteHeader(code int) {
	if !g.header {
		g.header = true
		g.ResponseWriter.Header().Set("Content-Encoding", "gzip")
		g.ResponseWriter.Header().Set("Vary", "Accept-Encoding")
		g.ResponseWriter.Header().Del("Content-Length")
	}
	g.ResponseWriter.WriteHeader(code)
}

// Write транслирует данные в gzip-поток.
func (g *gzipResponseWriter) Write(b []byte) (int, error) {
	if !g.header {
		g.WriteHeader(http.StatusOK)
	}
	return g.zw.Write(b)
}

// finish закрывает gzip-поток после обработки запроса.
func (g *gzipResponseWriter) finish() {
	if g.header {
		_ = g.zw.Close()
	}
}

// RequestLogMiddleware логирует каждый HTTP-запрос: метод, путь, статус,
// длительность и IP клиента. Уровень логирования конфигурируется через
// LEADHELPER_LOG_LEVEL (debug, info, warn, error).
func RequestLogMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Info("request",
			"trace_id", TraceIDFromContext(c),
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"ip", c.ClientIP(),
		)
	}
}
