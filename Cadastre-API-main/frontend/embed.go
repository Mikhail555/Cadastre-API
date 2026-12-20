package frontend

import "embed"

//go:embed *.html *.css *.js *.json vendor
var Files embed.FS
