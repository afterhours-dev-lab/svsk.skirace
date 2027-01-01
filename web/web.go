// Package web embeds the pages, fonts and images into the program.
package web

import "embed"

//go:embed *.html static
var Files embed.FS
