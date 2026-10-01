package migraciones

import "embed"

//go:embed *.sql
var Archivos embed.FS
