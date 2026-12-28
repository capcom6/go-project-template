package mcpserver

// Config is the MCP server identity configuration. config.Module maps it
// from the application config; NewServer consumes it once at construction.
type Config struct {
	// Name is the server implementation name reported on initialize.
	Name string
	// Title is the human-readable server title reported on initialize.
	Title string
	// Description briefly describes the server and its tools.
	Description string
	// WebsiteURL is the project website reported on initialize.
	WebsiteURL string
}
