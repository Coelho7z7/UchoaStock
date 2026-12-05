# UchôaStock

[![CI](https://github.com/Coelho7z7/UchoaStock/actions/workflows/ci.yml/badge.svg)](https://github.com/Coelho7z7/UchoaStock/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go_1.26-00ADD8?logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-003B57?logo=sqlite&logoColor=white)
![Railway](https://img.shields.io/badge/Railway-0B0D0E?logo=railway&logoColor=white)

Sistema de controle de estoque de materiais de obra da Uchôa Construções: o que entrou, o que saiu, o que está acabando e quem pediu o quê, obra por obra.

Backend em Go puro (biblioteca padrão + `x/crypto` + driver SQLite), interface em HTML, CSS e JS embutida no binário, banco SQLite.

**[Ver a demonstração](https://uchoastock.pages.dev)**: as telas de verdade com dados fictícios, sem precisar de conta.

<img src="docs/screenshots/dashboard.webp" alt="Dashboard do UchôaStock com o resumo do estoque da obra, os materiais acabando e as solicitações em aberto" width="100%" />

<sub>Prints com dados fictícios.</sub>

## O problema

Obra perde tempo e material por falta de controle: ninguém sabe quanto cimento sobrou nem quando o vergalhão vai acabar, e o pedido de material corre por mensagem e papel. O UchôaStock junta tudo isso num lugar só, com o saldo separado por obra e cada movimentação registrada.

## Funcionalidades

- **Obras:** cada obra tem o próprio saldo; obra concluída fica só para consulta.
- **Materiais e estoque:** catálogo de materiais, entradas e saídas com observação, e aviso do que chegou ao limite mínimo.
- **Solicitações de material:** quem está na obra pede, o gestor aprova ou rejeita e o almoxarife atende, total ou parcialmente, com histórico de cada etapa.
- **Inventário:** contagem física com o saldo congelado, diferenças justificadas e ajuste aprovado.
- **Patrimônio e fornecedores:** equipamentos com situação e transferências entre obras, e cadastro de fornecedores.
- **Movimentações e relatórios:** histórico completo com filtros, exportação em CSV e consumo de materiais por período.
- **Usuários e cargos:** seis cargos com permissão por ação (superadmin, admin, gestor, almoxarife, solicitante e auditor), cada um preso à própria obra.

<p>
  <img src="docs/screenshots/solicitacoes.webp" alt="Lista de solicitações de material com número, solicitante, situação e data" width="72%" />
  <img src="docs/screenshots/estoque-celular.webp" alt="Tela de estoque no celular, com cada material num cartão" width="25%" />
</p>

## Como foi feito

- **Camadas com direção única:** handlers HTTP em `web/` nunca escrevem SQL; toda regra de negócio e todo SQL ficam em `services/`.
- **Estoque consistente:** alterar o saldo e registrar a movimentação acontecem na mesma transação, e o saldo nunca fica negativo.
- **Segurança:** senhas com bcrypt, sessão validada pelo hash do token no banco, proteção contra CSRF com `http.CrossOriginProtection`, logout por POST, cabeçalhos de segurança e limite de tentativas de login.
- **Autorização no servidor:** a tela só esconde botões; todo POST confere a permissão e a obra de novo.
- **Testes:** 148 testes cobrindo regras de estoque, solicitações, inventário, isolamento entre obras, permissões e migrações. O CI roda `gofmt`, `go vet`, `go build` e `go test` em todo push e pull request.
- **Interface sem framework:** templates com `html/template`, CSS com design system de tokens, mobile-first, usável de luva na obra (área de toque mínima de 44px).

<img src="docs/screenshots/login.webp" alt="Tela de login com o lado de apresentação desenhado como uma prancha de projeto" width="100%" />

## Estrutura

```
backend/
  cmd/        ponto de entrada: servidor e comandos de linha
  web/        rotas, handlers, sessão, permissões, CSRF, templates
  services/   regras de negócio e todo o SQL
  database/   conexão, tabelas e migrações
  models/     structs de dados
  utils/      validação de entrada
frontend/
  templates/  layouts/, partials/ e pages/ (HTML)
  static/     css/, js/, fontes e imagens
```

HTML, CSS e JS são embutidos no binário: depois de alterar algum deles, reinicie o servidor.

## Como executar

Requer Go 1.26 ou mais novo.

```bash
go run ./backend/cmd
```

Depois, acesse `http://localhost:8080`. Para usar outra porta, defina a variável `PORT`. No Railway, a aplicação usa a porta da variável `PORT` do ambiente e o banco fica no caminho de `DB_PATH`.

Para conferir o projeto como o CI confere:

```bash
gofmt -l .
go vet ./...
go build ./...
go test ./...
```

### Usuários de teste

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

## Demonstração

A pasta `demo/` gera uma versão estática do sistema para mostrar sem servidor nem banco. Ela usa os mesmos templates e o mesmo CSS do sistema, preenchidos com os dados fictícios de `demo/data/`, e salva uma página por rota (`/dashboard`, `/materiais`, `/solicitacoes`...). Na demonstração o login entra com qualquer e-mail e senha, e os formulários avisam que nada é salvo.

```bash
go run ./demo          # gera o site em demo/dist
```

O sistema de verdade não muda: continua no Railway, com o banco SQLite.

A cada push na `main` que mexa em `frontend/` ou `demo/`, o workflow `demo.yml` testa, gera e publica o site no Cloudflare Pages. Para isso, o repositório precisa destes segredos, em *Settings → Secrets and variables → Actions*:

- `CLOUDFLARE_API_TOKEN`: um token criado em *Cloudflare → My Profile → API Tokens*, com a permissão **Cloudflare Pages: Edit**.
- `CLOUDFLARE_ACCOUNT_ID`: o ID da conta, que aparece na lateral do painel do Cloudflare.

Se um template passar a usar um campo novo, acrescente o campo nos dados de `demo/data/`. O `TestBuildDemo` gera a demonstração inteira no CI e quebra se alguma tela não renderizar.

## Autor

Desenvolvido por [Matheus Henrique Coelho Lopes](https://github.com/coelho7z7).
