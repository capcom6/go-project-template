// Package example implements the demo MCP read tools over the example service.
package example

import (
	"github.com/capcom6/go-project-template/internal/example"
	"github.com/capcom6/go-project-template/internal/mcpserver/tool"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Tool registers the example demo tools on an MCP server.
type Tool struct {
	exampleSvc *example.Service
}

// New builds the example tool group on top of the shared example service.
func New(exampleSvc *example.Service) tool.Tool {
	return &Tool{exampleSvc: exampleSvc}
}

// Register adds every example tool to the server.
func (t *Tool) Register(server *mcp.Server) {
	t.registerGetExample(server)
}
