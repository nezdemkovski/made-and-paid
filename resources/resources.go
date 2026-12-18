package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var views embed.FS

var Views, _ = fs.Sub(views, "views")

//go:embed fonts/*.woff2
var Fonts embed.FS

//go:embed js/i18n/locales/*/home.json
var Landing embed.FS
