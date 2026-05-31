package templates

import (
	_ "embed"
)

//go:embed index.html
var IndexHTML string

//go:embed item.html
var ItemHTML string

//go:embed world_account_card.html
var WorldAccountCardHTML string