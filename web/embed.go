package web

import "embed"

//go:embed layout.html static/*
var FS embed.FS
