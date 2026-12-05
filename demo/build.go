package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// demoPage é uma tela da demonstração: o endereço em que ela fica, o
// template de pages/ que a desenha e o arquivo de dados fictícios em data/.
type demoPage struct {
	Route    string
	Template string
	Data     string
}

// As rotas são as mesmas do sistema de verdade, para os links dos
// templates (menu, abas, "Abrir solicitação") funcionarem sem mudança.
// Endereço que não está aqui cai no 404.html.
var demoPages = []demoPage{
	{Route: "/", Template: "login", Data: "login"},
	{Route: "/login", Template: "login", Data: "login"},
	{Route: "/dashboard", Template: "dashboard", Data: "dashboard"},
	{Route: "/obras", Template: "sites", Data: "sites"},
	{Route: "/materiais", Template: "materials", Data: "materials"},
	{Route: "/alterar-material", Template: "edit_material", Data: "edit_material"},
	{Route: "/estoque", Template: "stock", Data: "stock"},
	{Route: "/fornecedores", Template: "suppliers", Data: "suppliers"},
	{Route: "/patrimonio", Template: "assets", Data: "assets"},
	{Route: "/movimentacoes", Template: "movements", Data: "movements"},
	{Route: "/inventarios", Template: "inventories", Data: "inventories"},
	{Route: "/solicitacoes", Template: "requests", Data: "requests"},
	{Route: "/solicitacoes/nova", Template: "request_new", Data: "request_new"},
	{Route: "/solicitacoes/128", Template: "request_detail", Data: "request_detail"},
	{Route: "/relatorios", Template: "reports", Data: "reports"},
	{Route: "/usuarios", Template: "users", Data: "users"},
	{Route: "/minha-senha", Template: "my_password", Data: "my_password"},
}

// pagesHeaders é o _headers do Cloudflare Pages, com o mesmo cache do
// backend/web/render.go: CSS e JS sempre entram com ?v=<hash>, então podem
// ficar um ano em cache, e as fontes nunca mudam de conteúdo sem mudar de
// nome. Sem isso o Pages manda conferir tudo a cada tela, e a fonte
// "piscava" enquanto o navegador esperava a resposta.
const pagesHeaders = `/css/*
  Cache-Control: public, max-age=31536000, immutable

/js/*
  Cache-Control: public, max-age=31536000, immutable
`

// notFoundPage vira o 404.html, que o Cloudflare Pages mostra para
// qualquer endereço que não existe na demonstração.
var notFoundPage = demoPage{Route: "/404.html", Template: "not_found", Data: "not_found"}

// build gera o site estático em outDir: os arquivos de static/ do sistema,
// os da demonstração em /demo/ e uma página HTML por rota.
func build(templates, static, demoFiles fs.FS, outDir string) error {
	if err := os.RemoveAll(outDir); err != nil {
		return err
	}
	if err := copyTree(static, outDir); err != nil {
		return fmt.Errorf("arquivos estáticos: %w", err)
	}
	if err := copyTree(mustSub(demoFiles, "static"), filepath.Join(outDir, "demo")); err != nil {
		return fmt.Errorf("arquivos da demonstração: %w", err)
	}

	if err := writeFile(filepath.Join(outDir, "_headers"), []byte(pagesHeaders)); err != nil {
		return err
	}

	pages, err := loadDemoTemplates(templates, staticVersions(static))
	if err != nil {
		return err
	}

	common, err := readData(demoFiles, "common")
	if err != nil {
		return err
	}

	for _, page := range append(demoPages, notFoundPage) {
		html, err := renderPage(pages, page, common, demoFiles)
		if err != nil {
			return fmt.Errorf("%s: %w", page.Route, err)
		}
		if err := writeFile(filepath.Join(outDir, routeFile(page.Route)), html); err != nil {
			return err
		}
	}
	return nil
}

// renderPage monta a tela com os dados comuns (usuário, obra, menu) e os
// dados dela por cima, e acrescenta o CSS e o JS da demonstração.
func renderPage(pages map[string]*template.Template, page demoPage, common map[string]any, demoFiles fs.FS) ([]byte, error) {
	tmpl, ok := pages[page.Template]
	if !ok {
		return nil, fmt.Errorf("template %q não existe", page.Template)
	}

	pageData, err := readData(demoFiles, page.Data)
	if err != nil {
		return nil, err
	}
	data := map[string]any{}
	for key, value := range common {
		data[key] = value
	}
	for key, value := range pageData {
		data[key] = value
	}

	var content bytes.Buffer
	if err := tmpl.ExecuteTemplate(&content, page.Template+".html", data); err != nil {
		return nil, err
	}

	html := content.String()
	html = strings.Replace(html, "</head>", `    <link rel="stylesheet" href="/demo/demo.css">`+"\n</head>", 1)
	html = strings.Replace(html, "</body>", `    <script src="/demo/demo.js"></script>`+"\n</body>", 1)
	return []byte(html), nil
}

// loadDemoTemplates prepara os templates do mesmo jeito que o
// backend/web/render.go: layouts/ e partials/ como base e uma cópia dela
// por tela. As funções layout e asset fazem o mesmo que as de lá.
func loadDemoTemplates(files fs.FS, versions map[string]string) (map[string]*template.Template, error) {
	funcs := template.FuncMap{
		"layout": func(page any, active string) map[string]any {
			return map[string]any{"Page": page, "Active": active}
		},
		"asset": func(name string) (string, error) {
			version, ok := versions[name]
			if !ok {
				return "", fmt.Errorf("arquivo estático não encontrado: %s", name)
			}
			return "/" + name + "?v=" + version, nil
		},
	}

	base, err := template.New("base").Funcs(funcs).ParseFS(files, "layouts/*.html", "partials/*.html")
	if err != nil {
		return nil, fmt.Errorf("templates base: %w", err)
	}

	names, err := fs.Glob(files, "pages/*.html")
	if err != nil {
		return nil, err
	}

	loaded := make(map[string]*template.Template, len(names))
	for _, name := range names {
		page, err := base.Clone()
		if err != nil {
			return nil, err
		}
		if _, err := page.ParseFS(files, name); err != nil {
			return nil, fmt.Errorf("template %s: %w", name, err)
		}
		loaded[strings.TrimSuffix(path.Base(name), ".html")] = page
	}
	return loaded, nil
}

// readData lê data/<nome>.json. Arquivo que não existe é tela sem dados
// próprios, só os comuns.
func readData(demoFiles fs.FS, name string) (map[string]any, error) {
	raw, err := fs.ReadFile(demoFiles, "data/"+name+".json")
	if os.IsNotExist(err) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var data map[string]any
	if err := decoder.Decode(&data); err != nil {
		return nil, fmt.Errorf("data/%s.json: %w", name, err)
	}
	for key, value := range data {
		data[key] = normalizeJSON(value)
	}
	return data, nil
}

// normalizeJSON deixa os dados do JSON com os tipos que os templates
// esperam dos structs de verdade, porque o template não compara int com
// float ({{ if gt .TotalPages 1 }}, {{ if lt .Balance 0.0 }}). Número
// escrito sem ponto vira int e com ponto ("-62.0") vira float64, como o
// campo do Go. E os mapas indexados por ID ({{ index $.Teams .ID }}) têm
// chave int no Go, então um objeto cujas chaves são todas números vira
// map[int]any.
func normalizeJSON(value any) any {
	switch typed := value.(type) {
	case json.Number:
		if strings.ContainsAny(typed.String(), ".eE") {
			number, _ := typed.Float64()
			return number
		}
		number, _ := typed.Int64()
		return int(number)
	case []any:
		for index, item := range typed {
			typed[index] = normalizeJSON(item)
		}
	case map[string]any:
		byID := make(map[int]any, len(typed))
		for key, item := range typed {
			typed[key] = normalizeJSON(item)
			if id, err := strconv.Atoi(key); err == nil {
				byID[id] = typed[key]
			}
		}
		if len(typed) > 0 && len(byID) == len(typed) {
			return byID
		}
	}
	return value
}

// staticVersions faz o mesmo hash do backend/web/render.go, para os
// endereços ?v= da demonstração seguirem a mesma regra.
func staticVersions(files fs.FS) map[string]string {
	versions := map[string]string{}
	_ = fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(content)
		versions[name] = hex.EncodeToString(sum[:])[:10]
		return nil
	})
	return versions
}

// routeFile diz onde salvar a página de cada rota: "/" vira index.html e
// "/obras" vira obras/index.html, que o Cloudflare Pages serve em /obras.
func routeFile(route string) string {
	if strings.HasSuffix(route, ".html") {
		return strings.TrimPrefix(route, "/")
	}
	return filepath.Join(strings.TrimPrefix(route, "/"), "index.html")
}

func copyTree(files fs.FS, outDir string) error {
	return fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		return writeFile(filepath.Join(outDir, name), content)
	})
}

func writeFile(name string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	return os.WriteFile(name, content, 0o644)
}

func mustSub(files fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(files, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
