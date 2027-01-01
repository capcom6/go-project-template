package spa

import (
	"io/fs"
	"strings"
	"time"

	"github.com/capcom6/go-project-template/internal/web"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
)

// Handler serves the embedded SPA (web/ built by `make build-web`):
// static assets, index.html fallback for client-side routes, and
// pass-through for /api paths to the JSON API.
type Handler struct {
	staticFS fs.FS
}

// NewHandler creates a new SPA handler over the embedded frontend.
// One filesystem instance is reused for every request: Fiber caches
// SendFile handlers by filesystem identity, so a fresh web.StaticFS()
// per request would grow its cache without limit on unknown-path traffic.
func NewHandler() *Handler {
	return &Handler{staticFS: web.StaticFS()}
}

// isShell reports whether path serves the SPA shell.
func isShell(path string) bool {
	return path == "/" || path == "/index.html"
}

// ignoreConditional drops the conditional-request headers for the shell:
// [embed.FS] files carry a zero modtime, so fasthttp validates every build
// against the same Last-Modified and a revalidation 304 would keep the
// stale shell (whose hashed assets are gone) instead of the new one.
// Hashed assets keep conditional caching.
func ignoreConditional(c fiber.Ctx) {
	// Address the header field directly: copying it would delete
	// from the copy only.
	c.RequestCtx().Request.Header.Del(fiber.HeaderIfModifiedSince)
	c.RequestCtx().Request.Header.Del(fiber.HeaderIfNoneMatch)
}

// Register registers the SPA static routes on the root router.
func (h *Handler) Register(router fiber.Router) {
	router.Get("/*", static.New("", static.Config{
		FS: h.staticFS,
		Next: func(c fiber.Ctx) bool {
			if isShell(c.Path()) {
				ignoreConditional(c)
			}
			return c.Path() == "/api" || strings.HasPrefix(c.Path(), "/api/")
		},
		NotFoundHandler: func(c fiber.Ctx) error {
			// Missing hashed assets are real 404s; only
			// client-side routes get the SPA shell.
			if strings.HasPrefix(c.Path(), "/_app/") {
				return fiber.NewError(fiber.StatusNotFound)
			}
			ignoreConditional(c)
			c.Status(fiber.StatusOK)
			c.Set(fiber.HeaderCacheControl, "no-cache")
			return c.SendFile("index.html", fiber.SendFile{
				FS:            h.staticFS,
				Compress:      false,
				ByteRange:     false,
				Download:      false,
				CacheDuration: 0,
				MaxAge:        0,
			})
		},
		IndexNames:    []string{"index.html"},
		CacheDuration: 0,
		MaxAge:        int(time.Hour / time.Second),
		// The shell (index.html via IndexNames) must not be
		// cached for MaxAge: it references hashed assets
		// that vanish on redeploy. Hashed assets keep it.
		// Matched by path, not Content-Type: the one-hour policy
		// must not leak onto the shell.
		ModifyResponse: func(c fiber.Ctx) error {
			if isShell(c.Path()) {
				c.Set(fiber.HeaderCacheControl, "no-cache")
			}
			return nil
		},
		Compress:  false,
		ByteRange: false,
		Browse:    false,
		Download:  false,
	}))
}
