<div align="center">

<img src="frontend/static/images/uchoa-logo.png" alt="Logo da Uchôa Construções" width="88" />

# UchôaStock

**O controle de estoque das obras da Uchôa Construções.**
Materiais, entradas e saídas, solicitações e inventário de cada obra, num só lugar.

[![CI](https://github.com/Coelho7z7/UchoaStock/actions/workflows/ci.yml/badge.svg)](https://github.com/Coelho7z7/UchoaStock/actions/workflows/ci.yml)
[![Demo](https://github.com/Coelho7z7/UchoaStock/actions/workflows/demo.yml/badge.svg)](https://github.com/Coelho7z7/UchoaStock/actions/workflows/demo.yml)
![Go](https://img.shields.io/badge/Go_1.26-00ADD8?logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-003B57?logo=sqlite&logoColor=white)
![HTML, CSS e JS](https://img.shields.io/badge/HTML_CSS_JS-E34F26?logo=html5&logoColor=white)
![Railway](https://img.shields.io/badge/Railway-0B0D0E?logo=railway&logoColor=white)
![Cloudflare Pages](https://img.shields.io/badge/Cloudflare_Pages-F38020?logo=cloudflarepages&logoColor=white)

[Ver a demonstração](https://uchoastock.pages.dev) · [Funcionalidades](#funcionalidades) · [Como rodar](#como-rodar)

<br />

<img src="docs/screenshots/dashboard.webp" alt="Dashboard do UchôaStock com o resumo do estoque da obra, os materiais acabando e as solicitações em aberto" width="100%" />

<sub>Prints e demonstração com dados fictícios.</sub>

</div>

## Sobre

Obra perde tempo e material por falta de controle: ninguém sabe quanto cimento sobrou nem quando o vergalhão vai acabar, e o pedido de material corre por mensagem e papel. O UchôaStock junta tudo isso num lugar só, com o saldo separado por obra e cada movimentação registrada.

É um backend em Go puro, só com a biblioteca padrão, o `x/crypto` e o driver do SQLite. A interface em HTML, CSS e JS fica embutida no binário: um executável sobe o sistema inteiro.

## Funcionalidades

**Estoque por obra**
- Cada obra tem o próprio saldo; obra concluída fica só para consulta
- Entradas e saídas com observação de etapa ou de quem retirou
- Aviso do que chegou ao limite mínimo de cada material

**Solicitações de material**
- Quem está na obra pede, o gestor aprova ou rejeita e o almoxarife atende
- Atendimento total ou parcial, com o saldo da obra conferido na hora
- Histórico de cada etapa, com quem fez e quando

**Inventário**
- Contagem física com o saldo congelado no início
- Diferenças justificadas e ajuste que só entra depois de aprovado

**Patrimônio e fornecedores**
- Equipamentos com número de patrimônio, situação e transferências entre obras
- Cadastro de fornecedores, que são desativados em vez de apagados

**Movimentações e relatórios**
- Histórico completo com filtros por tipo, material e período
- Exportação em CSV e consumo de materiais por período

**Usuários e cargos**
- Seis cargos com permissão por ação: superadmin, admin, gestor, almoxarife, solicitante e auditor
- Cada pessoa presa à própria obra; o admin vê todas

**Interface**
- Feita primeiro para o celular e usável de luva na obra, com área de toque de 44px
- Busca em tempo real nas listas, sem recarregar a página

<p>
  <img src="docs/screenshots/solicitacoes.webp" alt="Lista de solicitações de material com número, solicitante, situação e data" width="72%" />
  <img src="docs/screenshots/estoque-celular.webp" alt="Tela de estoque no celular, com cada material num cartão" width="25%" />
</p>

## Segurança e consistência

As regras que não podem falhar ficam no servidor e têm teste automatizado.

- **Estoque consistente:** alterar o saldo e registrar a movimentação acontecem na mesma transação, e o saldo nunca fica negativo.
- **Autorização no servidor:** a tela só esconde botões; todo POST confere a permissão e a obra de novo. Ninguém aprova a própria solicitação.
- **Senhas e sessões:** senhas com bcrypt, sessão validada pelo hash do token no banco e limite de tentativas de login.
- **Proteção da navegação:** CSRF barrado com `http.CrossOriginProtection`, logout por POST e cabeçalhos de segurança.
- **Sem segredo no código:** as senhas das contas iniciais vêm de variáveis de ambiente.

O projeto tem 148 testes, entre regras de estoque, solicitações, inventário, isolamento entre obras, permissões e migrações. O CI roda `gofmt`, `go vet`, `go build` e `go test` em todo push e pull request.

## Stack

| Camada | Tecnologia |
| --- | --- |
| Backend | Go 1.26, com `net/http` e `html/template` da biblioteca padrão |
| Banco | SQLite, com migrações na inicialização |
| Interface | HTML, CSS com design system de tokens e JS sem framework |
| Testes | `go test`, com um banco SQLite temporário por teste |
| Hospedagem | Railway (sistema) e Cloudflare Pages (demonstração) |
| CI/CD | GitHub Actions: formatação, vet, build, testes e publicação da demonstração |

<img src="docs/screenshots/login.webp" alt="Tela de login com a marca da Uchôa Construções e o lado de apresentação desenhado como uma prancha de projeto" width="100%" />

## Estrutura

```text
backend/
├── cmd/        # Ponto de entrada: servidor e comandos de linha
├── web/        # Rotas, handlers, sessão, permissões, CSRF e templates
├── services/   # Regras de negócio e todo o SQL
├── database/   # Conexão, tabelas e migrações
├── models/     # Structs de dados
└── utils/      # Validação de entrada
frontend/
├── templates/  # layouts/, partials/ e pages/ (HTML)
└── static/     # css/, js/, fontes e imagens
demo/           # Gerador da demonstração estática, com dados fictícios
```

## Como rodar

Requer Go 1.26 ou mais novo.

```bash
go run ./backend/cmd
```

Depois, acesse `http://localhost:8080`. Para usar outra porta, defina a variável `PORT`. HTML, CSS e JS são embutidos no binário: depois de alterar algum deles, reinicie o servidor.

Para conferir o projeto como o CI confere:

```bash
gofmt -l .
go vet ./...
go build ./...
go test ./...
```

<details>
<summary><strong>Usuários de teste</strong></summary>

As contas padrão são criadas na inicialização, quando ainda não existem. As senhas **não** ficam no código nem neste arquivo: cada uma vem de uma variável de ambiente.

| Conta | Email | Role | Variável de ambiente da senha |
|---|---|---|---|
| SuperAdmin | `example@gmail.com` | `superadmin` | `SEED_SUPERADMIN_PASSWORD` |
| Administrador | `example@gmail.com` | `admin` | `SEED_ADMIN_PASSWORD` |
| Gestor | `example@gmail.com` | `gestor` | `SEED_GESTOR_PASSWORD` |
| Almoxarife | `example@gmail.com` | `almoxarife` | `SEED_ALMOXARIFE_PASSWORD` |
| Solicitante | `example@gmail.com` | `solicitante` | `SEED_SOLICITANTE_PASSWORD` |
| Auditor | `example@gmail.com` | `auditor` | `SEED_AUDITOR_PASSWORD` |
| Usuário (somente leitura) | `example@gmail.com` | `basico` | `SEED_USUARIO_PASSWORD` |

O que cada cargo pode fazer está em `backend/web/permissions.go` e no `INFORMACOES.MD`. Se a variável de uma conta não estiver definida, **a conta não é criada**, e o log de inicialização diz qual variável falta. Nenhuma senha é escrita no log.

Cada pessoa troca a própria senha em **Minha senha**, no rodapé da barra lateral. Pela linha de comando:

```bash
go run ./backend/cmd reset-password <email> <nova-senha>
```

Trocar a senha encerra as sessões abertas daquela conta em outros aparelhos.

</details>

<details>
<summary><strong>Deploy</strong></summary>

O sistema roda no Railway, que usa a porta da variável `PORT` do ambiente. O banco fica no volume persistente, no caminho de `DB_PATH`.

</details>

<details>
<summary><strong>Demonstração</strong></summary>

A pasta `demo/` gera uma versão estática do sistema para mostrar sem servidor nem banco. Ela usa os mesmos templates e o mesmo CSS do sistema, preenchidos com os dados fictícios de `demo/data/`, e salva uma página por rota (`/dashboard`, `/materiais`, `/solicitacoes`...). Na demonstração o login entra com qualquer e-mail e senha, e os formulários avisam que nada é salvo.

```bash
go run ./demo          # gera o site em demo/dist
```

A cada push na `main` que mexa em `frontend/` ou `demo/`, o workflow `demo.yml` testa, gera e publica o site no Cloudflare Pages. Para isso, o repositório precisa destes segredos, em *Settings → Secrets and variables → Actions*:

- `CLOUDFLARE_API_TOKEN`: um token criado em *Cloudflare → My Profile → API Tokens*, com a permissão **Cloudflare Pages: Edit**.
- `CLOUDFLARE_ACCOUNT_ID`: o ID da conta, que aparece no endereço do painel do Cloudflare.

Se um template passar a usar um campo novo, acrescente o campo nos dados de `demo/data/`. O `TestBuildDemo` gera a demonstração inteira no CI e quebra se alguma tela não renderizar.

</details>

## Autor

Feito por **Matheus Henrique Coelho Lopes**, do TI da Uchôa Construções.

[![GitHub](https://img.shields.io/badge/GitHub-Coelho7z7-181717?logo=github)](https://github.com/Coelho7z7)
[![LinkedIn](https://img.shields.io/badge/LinkedIn-Matheus_Henrique-0A66C2?logo=linkedin)](https://www.linkedin.com/in/matheus-henrique-390458440/)
