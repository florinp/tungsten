// Package lang holds the blog's translations: its own labels, and the
// panels' strings in German (ADR-012).
package lang

import "embed"

// Files are the catalogues, one <locale>.json each.
//
//go:embed *.json
var Files embed.FS
