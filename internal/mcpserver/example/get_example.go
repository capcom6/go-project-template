package example

import (
	"context"

	"github.com/capcom6/go-project-template/internal/mcpserver/tool"
	"github.com/capcom6/go-project-template/internal/mcpserver/toolerr"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// getExampleInput is intentionally empty: the demo tool takes no arguments.
type getExampleInput struct{}

// Validate rejects invalid get_example input before any service call.
func (in getExampleInput) Validate() string {
	return ""
}

type getExampleOutput struct {
	Value string `json:"value" jsonschema:"the configured example value"`
}

func (t *Tool) registerGetExample(server *mcp.Server) {
	const title = "Get example"

	mcp.AddTool(server, &mcp.Tool{
		Meta:        nil,
		Annotations: tool.ReadOnlyAnnotations(title),
		Description: "Get the configured example value from the template example service. " +
			"This demo tool proves the MCP server pattern end-to-end; it takes no arguments.",
		InputSchema:  nil,
		Name:         "get_example",
		OutputSchema: nil,
		Title:        title,
		Icons:        nil,
	}, t.handleGetExample)
}

func (t *Tool) handleGetExample(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	in getExampleInput,
) (*mcp.CallToolResult, getExampleOutput, error) {
	if msg := in.Validate(); msg != "" {
		return toolerr.Error(msg), getExampleOutput{Value: ""}, nil
	}

	value := t.exampleSvc.Example(ctx)

	return nil, getExampleOutput{Value: value}, nil
}
