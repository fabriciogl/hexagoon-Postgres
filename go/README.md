# Hexagoon em Go

Este é o port da API Python (FastAPI + SQLAlchemy) para Go. Ele fica nesta pasta, ao lado do código Python, e usa o mesmo banco, o mesmo `settings.toml` e o mesmo `.secrets.toml`.

**Stack:** [chi](https://github.com/go-chi/chi) para as rotas, [pgx v5](https://github.com/jackc/pgx) com [sqlc](https://sqlc.dev) para o banco, [golang-jwt v5](https://github.com/golang-jwt/jwt) para os tokens, `x/crypto/bcrypt` para as senhas e `BurntSushi/toml` para a configuração.

## Status da migração

Todos os endpoints do Python foram portados:

| Domínio | Rotas |
|---|---|
| raiz, estáticos, CORS | `GET /`, `GET /estaticos/*` |
| Auth | `POST /autenticacao`, `POST /autenticacao/recuperar` |
| Usuário | `GET/PUT/DELETE /usuario/{id}`, `POST /usuario`, `DELETE /usuario/{id}/inactivate` |
| Role | `GET/PUT/DELETE /role/{id}`, `POST /role` |
| Associação usuário-role | `GET/PUT/DELETE /as_usuario_role/{id}`, `POST /as_usuario_role` |
| Associação role-precedência | `GET/PUT/DELETE /as_role_precedencia/{id}`, `POST /as_role_precedencia` |
| Documentação | `GET /docs` (Swagger UI) e `GET /openapi.json` |

Não foram portados os templates Jinja2 de artigos, o `extrator/` (MongoDB), o notebook e o logger do GCP, que já estava desativado no Python.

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
internal/usuario/         model.go, regras.go, acoes.go, endpoints.go
internal/role/            model.go + role.go (regras, ações e endpoints)
internal/asusuariorole/   associação usuário-role
internal/asroleprecedencia/ associação role-precedência
internal/servidor/        roteador, openapi.yaml, /docs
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
- **Role (`POST/PUT /role`):** `sigla` e `descricao` são obrigatórios no create. A sigla também precisa ser única, já que a autorização é decidida pela sigla; duplicada, a resposta é 422.
- **Associações (`/as_usuario_role` e `/as_role_precedencia`):** os dois ids são obrigatórios no create. No update, o código passa a verificar se os ids informados existem (406) e se a associação ficaria duplicada (422). No Python, um id inexistente virava um 406 genérico por erro de chave estrangeira, e a duplicidade não era verificada.
- **Mensagem de usuário inexistente em `/as_usuario_role`:** a mensagem mostrava `id None`; agora mostra o `usuario_id` informado.
- **Role root (`/role`):** a role root não pode ser removida (`DELETE /role/{id}` responde 422) e sua sigla não pode ser trocada (`PUT` responde 422; a descrição continua editável). No Python era possível apagá-la, o que deixava o sistema sem superusuário.
- **Usuário root (`/usuario`):** o usuário root (o do `root_email`) não pode ser inativado nem deletado; `DELETE /usuario/{id}` e `DELETE /usuario/{id}/inactivate` respondem 422. Nome e senha continuam editáveis.
- **Só root mexe no que é root:** no Python, qualquer admin podia se promover a superusuário. Agora as operações abaixo exigem que quem chama já seja root; um admin recebe 401 "Usuário sem permissão.":
  - alterar, inativar ou remover um usuário que tem a role root, por exemplo trocar a senha do root;
  - criar, alterar ou remover uma associação usuário-role que envolva a role root;
  - criar, alterar ou remover uma precedência com `sub_role` = root. Uma precedência `admin > root` daria root a todos os admins.

  Fora disso, o admin continua administrando usuários, roles e associações comuns. As regras usam `Requisicao.ExigeRoot` (`internal/web/seguranca.go`) e estão cobertas por `teste/escalada_test.go`.
- **Proteção da role root:** a regra "não remover a role root do usuário root" passa a valer também no `PUT /as_usuario_role/{id}`, porque trocar o usuário ou a role dessa associação tem o mesmo efeito que removê-la.
- **Precedência duplicada:** a verificação em `POST /as_role_precedencia` acessava um atributo inexistente (`a.role.sigla`) e respondia 500 sempre que a precedência já tinha alguma sub-role. Agora responde 422 "Precedencia possui a role informada.".
- **Arquivos estáticos:** `/estaticos` aceita apenas GET e HEAD, como o `StaticFiles` do Starlette.
- **Senha do root na carga inicial:** usa `root_pass`. O `load_data.py` usava `settings.root_senha`, uma chave que não existe.
- **Commit:** o commit acontece antes de enviar a resposta. Assim o cliente nunca recebe sucesso de uma escrita que falhou.

Hashes bcrypt já gravados pelo passlib (`$2b$07$...`) continuam válidos, então os usuários existentes não precisam trocar de senha.

## Documentação da API (OpenAPI)

O spec fica em `internal/servidor/openapi.yaml` e é escrito à mão. Ele é servido em `/openapi.json` e visualizado em `/docs` (Swagger UI carregado de CDN).

O teste `TestOpenAPICobreTodasAsRotas` falha se uma rota existir no código e não no spec, ou o contrário. Por isso, ao criar ou remover um endpoint, atualize também o `openapi.yaml`.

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
