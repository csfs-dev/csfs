// Package csfsschema embeds the CSFS JSON schemas so validator/ can compile
// them without relying on a filesystem path relative to the caller's cwd.
package csfsschema

import "embed"

//go:embed schema/*.json
var FS embed.FS
