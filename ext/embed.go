package ext

import "embed"

//go:embed README.md
var ConfigHelper []byte

//go:embed all:client/dist
var WebFs embed.FS
