// Package mcp bridges the MCP streamable HTTP handler into the Fiber app.
package mcp

import (
	"net/http"

	"github.com/capcom6/go-project-template/internal/mcpserver"
	"github.com/go-core-fx/fiberfx/handler"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
)

// Handler exposes the MCP endpoint over the Fiber serve command.
type Handler struct {
	httpHandler http.Handler
}

// New creates the MCP bridge handler.
func New(server *mcpserver.Server) handler.Handler {
	return &Handler{httpHandler: mcpserver.NewHandler(server)}
}

// Register mounts the adapted net/http MCP handler on the router.
func (h *Handler) Register(r fiber.Router) {
	r.Post("/mcp", withLocalAddr, adaptor.HTTPHandler(h.httpHandler))
}

// withLocalAddr supplies [http.LocalAddrContextKey] from the connection's real
// local address so the MCP SDK keeps its localhost Host (DNS-rebinding)
// protection through the fasthttp adaptor, which would otherwise drop it:
// the SDK applies the check only when the key is present, and the adaptor's
// request context reads values from fasthttp user values.
func withLocalAddr(c fiber.Ctx) error {
	c.RequestCtx().SetUserValue(http.LocalAddrContextKey, c.RequestCtx().LocalAddr())
	return c.Next()
}
