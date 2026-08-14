package content

import "embed"

//go:embed countries/* sectors/* technologies/* companies/* events/* laws/* names/* scenarios/*
var FS embed.FS
