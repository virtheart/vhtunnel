package web

import "embed"

//go:embed templates/*
//go:embed static/*
var TemplatesFS embed.FS
