package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"uchoastock/frontend"
)

// Gera a demonstração inteira com os templates de verdade. Se um template
// mudar e passar a pedir um campo que os dados fictícios não têm do tipo
// certo, este teste quebra no CI antes de a demonstração ir para o ar.
func TestBuildDemo(t *testing.T) {
	outDir := t.TempDir()
	if err := build(frontend.Templates, frontend.Static, demoFiles, outDir); err != nil {
		t.Fatalf("build: %v", err)
	}

	for _, page := range append(demoPages, notFoundPage) {
		content, err := os.ReadFile(filepath.Join(outDir, routeFile(page.Route)))
		if err != nil {
			t.Errorf("%s: página não gerada: %v", page.Route, err)
			continue
		}
		if !strings.Contains(string(content), `src="/demo/demo.js"`) {
			t.Errorf("%s: página sem o script da demonstração", page.Route)
		}
	}

	for _, asset := range []string{"css/tokens.css", "js/app.js", "demo/demo.css", "demo/demo.js", "_headers"} {
		if _, err := os.Stat(filepath.Join(outDir, asset)); err != nil {
			t.Errorf("arquivo %s não foi copiado: %v", asset, err)
		}
	}
}

func TestNormalizeJSONKeepsTemplateTypes(t *testing.T) {
	data, err := readData(os.DirFS("testdata"), "types")
	if err != nil {
		t.Fatalf("readData: %v", err)
	}

	if _, ok := data["Count"].(int); !ok {
		t.Errorf("número sem ponto deveria virar int, veio %T", data["Count"])
	}
	if _, ok := data["Balance"].(float64); !ok {
		t.Errorf("número com ponto deveria virar float64, veio %T", data["Balance"])
	}
	teams, ok := data["Teams"].(map[int]any)
	if !ok {
		t.Fatalf("objeto com chaves numéricas deveria virar map[int]any, veio %T", data["Teams"])
	}
	if _, ok := teams[3]; !ok {
		t.Errorf("a chave 3 deveria existir no mapa por ID")
	}
	if _, ok := data["Scope"].(map[string]any); !ok {
		t.Errorf("objeto com chaves de texto deveria continuar map[string]any, veio %T", data["Scope"])
	}
}
