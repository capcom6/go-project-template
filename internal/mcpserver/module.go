package mcpserver

import (
	"github.com/capcom6/go-project-template/internal/mcpserver/example"
	"github.com/capcom6/go-project-template/internal/mcpserver/tool"
	"github.com/go-core-fx/logger"
	"go.uber.org/fx"
)

// Module wires the MCP server. It has no background work; the server is
// provided so consumers receive it from the Fx graph instead of building it.
// Domain tool groups contribute to the mcp_tools Fx group here, mirroring how
// HTTP handlers contribute to the handlers group in server.Module; NewServer
// collects the group and registers every tool on the MCP server.
// The tool metrics collector is provided privately here; promauto registers it
// once per process, so NewServer receives the single shared instance.
func Module() fx.Option {
	return fx.Module(
		"mcpserver",
		logger.WithNamedLogger("mcpserver"),
		fx.Provide(
			fx.Annotate(example.New, fx.ResultTags(`group:"mcp_tools"`)),
			fx.Private,
		),
		fx.Provide(tool.NewMetrics, fx.Private),
		fx.Provide(fx.Annotate(
			NewServer,
			fx.ParamTags("", "", `group:"mcp_tools"`, ""),
		)),
	)
}
