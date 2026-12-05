// Gerador da demonstração do UchôaStock: monta uma versão estática do
// sistema, com os templates e o CSS de verdade e dados fictícios, para
// publicar no Cloudflare Pages sem banco nem servidor Go.
//
// O sistema de verdade não muda: ele continua no Railway, com SQLite. A
// demonstração só mostra as telas; os formulários não salvam nada (ver
// static/demo.js).
//
//	go run ./demo            gera em demo/dist
//	go run ./demo -out site  gera em outra pasta
package main

import (
	"embed"
	"flag"
	"log"

	"uchoastock/frontend"
)

//go:embed data static
var demoFiles embed.FS

func main() {
	outDir := flag.String("out", "demo/dist", "pasta onde o site estático é gerado")
	flag.Parse()

	if err := build(frontend.Templates, frontend.Static, demoFiles, *outDir); err != nil {
		log.Fatalf("erro ao gerar a demonstração: %v", err)
	}
	log.Printf("demonstração gerada em %s", *outDir)
}
