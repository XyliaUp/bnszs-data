package static

import (
	_ "embed"
)

//go:embed css/main.css
var MainCSS string

//go:embed js/app.js
var AppJS string