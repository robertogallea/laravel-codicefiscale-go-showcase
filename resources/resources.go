// Package resources embeds the views and the language files in the binary.
package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var files embed.FS

// Views is the views directory.
var Views, _ = fs.Sub(files, "views")

// Lang holds the language files, one flat JSON object per locale.
//
//go:embed lang/*.json
var Lang embed.FS
