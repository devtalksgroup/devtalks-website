// Package content embeds static, file-based site content into the binary.
//
// Member profiles live in members/<username>.json with an optional avatar
// in members/img/. See members/README.md for the schema and workflow.
package content

import "embed"

//go:embed members
var FS embed.FS
