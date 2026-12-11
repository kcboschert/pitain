// Package pitain holds the runtime assets embedded into the binary: the
// compose files, the agent Dockerfile, and its build inputs.
package pitain

import "embed"

// FS holds the files pitain needs on disk at runtime.
//
//go:embed compose.deps.yaml compose.agent.yaml Dockerfile image
var FS embed.FS
