package content

import "embed"

//go:embed countries/* sectors/* technologies/* companies/* events/* laws/* names/* scenarios/* arcs/*
var FS embed.FS
