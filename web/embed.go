package web

import (
	"embed"
	"net/http"
)

//go:embed static/* template.html
var embeddedFiles embed.FS

// FS provides an http.FileSystem view of the embedded web assets.
var FS http.FileSystem = http.FS(embeddedFiles)
