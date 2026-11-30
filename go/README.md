# Hexagoon em Go

Este é o port da API Python (FastAPI + SQLAlchemy) para Go. Ele fica nesta pasta, ao lado do código Python, e usa o mesmo banco, o mesmo `settings.toml` e o mesmo `.secrets.toml`.

**Stack:** [chi](https://github.com/go-chi/chi) para as rotas, [pgx v5](https://github.com/jackc/pgx) com [sqlc](https://sqlc.dev) para o banco, [golang-jwt v5](https://github.com/golang-jwt/jwt) para os tokens, `x/crypto/bcrypt` para as senhas e `BurntSushi/toml` para a configuração.

## Status da migração

| Domínio | Python | Go |
|---|---|---|
| `/` (hello world), `/estaticos`, CORS | ✅ | ✅ |
| `/autenticacao`, `/autenticacao/recuperar` | ✅ | ✅ |
| `/usuario` (find, create, update, delete, inactivate) | ✅ | ✅ |
| `/role` | ✅ | ⏳ próxima etapa |
| `/as_usuario_role` | ✅ | ⏳ próxima etapa |
| `/as_role_precedencia` | ✅ | ⏳ próxima etapa |
| OpenAPI / Swagger | ✅ | ⏳ próxima etapa |

## Estrutura

```
cmd/api/                  main: config → banco → criar tabelas → carga inicial → HTTP
internal/config/          substitui o Dynaconf (settings.toml + .secrets.toml + ENV_FOR_DYNACONF)
internal/banco/
  schema.sql              equivalente a Base.metadata.create_all (idempotente)
  queries/*.sql           consultas SQL explícitas → sqlc
  dados/                  código gerado pelo sqlc (NÃO editar)
  banco.go                conexão, criação de tabelas, carga inicial (load_data)
internal/pipeline/        RegrasInitiallizer/AcoesInitiallizer com registro explícito
internal/web/             ResponseHandler, transação por requisição, valida_token/valida_role
internal/auth/            geração e validação do JWT
internal/erros/           as HTTPException do projeto (SQLFind 406, Regra 422, ...)
internal/<dominio>/       model.go, regras.go, acoes.go, endpoints.go
teste/                    testes de integração (port de testes/endpoints)
```

## Equivalências com o Python

| Python | Go |
|---|---|
| `"""use : [create_1, update_2]"""` na docstring | `pipeline.Novo[...]().Registra(fn, "create_1", "update_2")` |
| `UsuarioRegras(...regra='create')` seguido de `UsuarioAcoes(...acao='create')` | `Regras.Executa("create", o)` seguido de `Acoes.Executa("create", o)` |
| `handler.sucesso` (interrompe o pipeline e faz commit) | `rq.Sucesso` |
| `raise SQLFindException(id, 'Usuário')` | `return erros.SQLFind(id, "Usuário")` |
| `Security(valida_role, scopes=["root","admin"])` | `a.Endpoint(status, []string{"root","admin"}, fn)` |
| `with_loader_criteria(... deletado_em IS NULL)` | `deletado_em IS NULL` escrito em cada query |
| listeners `blame_insert` / `blame_update` | `criador_id`, `alterador_id` e `deletador_id` passados explicitamente às queries |
| commit no `finally` de `create_session` se houver `sucesso` | `web.App.Endpoint`: commit **antes** de responder; rollback em caso de erro |

Regras e ações de uma operação compartilham o mesmo estado (`operacao`). Por isso o registro carregado por uma regra é reaproveitado pelas ações, e a consulta repetida que o Python fazia em `acao_0` deixa de existir.

### Diferenças intencionais (correções)

- **Senha no update:** no Python, `PUT /usuario` gravava a senha nova em texto puro. Em Go ela é gravada com bcrypt.
- **Campos obrigatórios no create:** `POST /usuario` exige `nome`, `email` e `senha` e responde 422 se faltar algum. No Python o usuário era gravado sem esses campos e a resposta quebrava com 500.
- **Login sem email ou senha:** `POST /autenticacao` sem `email` ou `senha` responde 422 em vez de 500.
- **Resposta do delete:** `DELETE /usuario/{id}` devolve `{"resultado": "Conteúdo deletado."}`. No Python faltava o `return` e a resposta era `null`.
- **Campo `sub` do JWT:** é emitido como string, como pede a RFC 7519. A validação aceita string ou número, então tokens emitidos pela versão Python continuam válidos.
- **Senha do root na carga inicial:** usa `root_pass`. O `load_data.py` usava `settings.root_senha`, uma chave que não existe.
- **Commit:** o commit acontece antes de enviar a resposta. Assim o cliente nunca recebe sucesso de uma escrita que falhou.

Hashes bcrypt já gravados pelo passlib (`$2b$07$...`) continuam válidos, então os usuários existentes não precisam trocar de senha.

## Configuração

O programa lê `settings.toml` e `.secrets.toml`. Ele procura esses arquivos em `HEXAGOON_CONFIG_DIR`, depois no diretório atual e por fim em `..` (a raiz do repositório). O ambiente é escolhido por `ENV_FOR_DYNACONF`, como antes; o padrão é `development`.

Qualquer chave pode ser sobrescrita por uma variável de ambiente `HEXAGOON_<CHAVE>`, por exemplo `HEXAGOON_DB_PASS` ou `HEXAGOON_JWT_HASH`. Há duas chaves novas, ambas opcionais:

- `db_url`: uma URL Postgres completa, que tem precedência sobre `db_user`, `db_pass` e `db_address`.
- `porta`: a porta HTTP. Se não for definida, o programa usa `PORT` e, na falta dela, `8000`.

O `db_address` no formato do pg8000 (`/hexagoon?unix_sock=/cloudsql/.../.s.PGSQL.5432`) é convertido automaticamente para o formato do pgx.

## Rodando

```bash
# Postgres (como no README principal)
docker run --name postgres -p 5432:5432 -e POSTGRES_PASSWORD=secret -d postgres
docker exec postgres createdb -U postgres hexagoon

cd go
ENV_FOR_DYNACONF=development HEXAGOON_DB_ADDRESS=localhost:5432/hexagoon go run ./cmd/api
```

## Testes

```bash
cd go
go test ./...
```

Os testes de integração (`teste/`) recriam o banco `hexagoon_test` a cada execução. O endereço vem de `HEXAGOON_TEST_DB_URL`; o padrão é `postgres://postgres:secret@localhost:5432/hexagoon_test?sslmode=disable`. Se o Postgres não estiver acessível, esses testes são pulados.

## Alterando consultas

1. Edite `internal/banco/schema.sql` ou `internal/banco/queries/*.sql`.
2. Rode `sqlc generate` dentro de `go/`. O sqlc é instalado com `go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.27.0`.
3. Faça commit também do código gerado em `internal/banco/dados/`.

## Docker

```bash
docker build -f go/Dockerfile -t hexagoon-go .   # a partir da raiz do repositório
```
