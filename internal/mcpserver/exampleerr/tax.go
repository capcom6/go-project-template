// Package exampleerr wires the example domain error taxonomy into toolerr
// without toolerr importing the domain package.
package exampleerr

import (
	"github.com/capcom6/go-project-template/internal/example"
	"github.com/capcom6/go-project-template/internal/mcpserver/toolerr"
)

// Taxonomy returns the example sentinel mapping for toolerr.Describe. Only
// ErrExample is defined today; the remaining slots stay nil until the domain
// grows auth, quota, or envelope failures. Tool groups whose service methods
// return errors call toolerr.Describe(err, Taxonomy()) and return the result
// inside an IsError CallToolResult; the Go error channel stays reserved for
// protocol failures.
func Taxonomy() toolerr.Taxonomy {
	return toolerr.Taxonomy{
		Auth:        nil,
		NotFound:    nil,
		Validation:  nil,
		RateLimited: nil,
		Envelope:    nil,
		Upstream:    example.ErrExample,
		RateLimit:   nil,
	}
}
