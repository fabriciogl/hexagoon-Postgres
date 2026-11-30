// Package teste contém os testes de integração dos endpoints, portados de
// testes/endpoints (pytest). Equivale ao conftest.py: recria o banco de teste,
// cria as tabelas, carrega os dados de fixture e sobe o servidor.
//
// Banco: HEXAGOON_TEST_DB_URL (padrão postgres://postgres:secret@localhost:5432/hexagoon_test).
// Se o Postgres não estiver acessível os testes são pulados.
package teste

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/config"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/servidor"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/web"
)

var (
	srv  *httptest.Server
	pool *pgxpool.Pool
)

func TestMain(m *testing.M) {
	os.Exit(executa(m))
}

func executa(m *testing.M) int {
	ctx := context.Background()
	dsn := os.Getenv("HEXAGOON_TEST_DB_URL")
	if dsn == "" {
		dsn = "postgres://postgres:secret@localhost:5432/hexagoon_test?sslmode=disable"
	}

	if err := recriaBanco(ctx, dsn); err != nil {
		fmt.Fprintf(os.Stderr, "Postgres indisponível, testes de integração pulados: %v\n", err)
		return 0
	}

	var err error
	pool, err = banco.Conecta(ctx, dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer pool.Close()

	if err := banco.CriaTabelas(ctx, pool); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := carregaFixture(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	cfg := &config.Config{
		Ambiente: "testing", JWTHash: "hash-de-teste", JWTAlgo: "HS256",
		RootRole: "root", RootEmail: "joao@hexsaturn.space",
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv = httptest.NewServer(servidor.Novo(&web.App{Pool: pool, Cfg: cfg, Log: log}))
	defer srv.Close()

	return m.Run()
}

// recriaBanco equivale a drop_database/create_database do sqlalchemy_utils.
func recriaBanco(ctx context.Context, dsn string) error {
	u, err := url.Parse(dsn)
	if err != nil {
		return err
	}
	nome := strings.TrimPrefix(u.Path, "/")
	u.Path = "/postgres"
	admin, err := pgx.Connect(ctx, u.String())
	if err != nil {
		return err
	}
	defer admin.Close(ctx)

	ident := pgx.Identifier{nome}.Sanitize()
	if _, err := admin.Exec(ctx, "DROP DATABASE IF EXISTS "+ident+" WITH (FORCE)"); err != nil {
		return err
	}
	_, err = admin.Exec(ctx, "CREATE DATABASE "+ident)
	return err
}

// carregaFixture reproduz o fixture load_data do conftest.py, mais dois usuários
// usados apenas nos testes Go (permissões).
func carregaFixture(ctx context.Context) error {
	hash := func(s string) string {
		h, _ := bcrypt.GenerateFromPassword([]byte(s), banco.CustoBcrypt)
		return string(h)
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO usuario (id, nome, email, senha, ativo, criado_em) VALUES
		  (1, 'João da Silva',  'joao@hexsaturn.space',  $1, TRUE,  now()),
		  (2, 'Maria da Silva', 'maria@hexsaturn.space', $2, FALSE, now()),
		  (3, 'Ana Admin',      'ana@hexsaturn.space',   $3, TRUE,  now()),
		  (4, 'Beto Usuário',   'beto@hexsaturn.space',  $3, TRUE,  now())`,
		hash("segredodojoao"), hash("segredodamaria"), hash("segredo"))
	if err != nil {
		return err
	}
	// Sem parâmetros: o pgx usa o protocolo simples, que aceita vários comandos.
	_, err = pool.Exec(ctx, `
		SELECT setval('usuario_id_seq', 4);

		INSERT INTO role (id, sigla, descricao, criado_em) VALUES
		  (1, 'root',  'acesso com poder de superusuário', now()),
		  (2, 'admin', 'acesso com poder de administração', now()),
		  (3, 'user',  'acesso com poder de usuário', now());
		SELECT setval('role_id_seq', 3);

		INSERT INTO as_usuario_role (usuario_id, role_id, criado_em) VALUES
		  (1, 1, now()), (3, 2, now()), (4, 3, now());

		INSERT INTO as_role_precedencia (sub_role_id, precedencia_id, criado_em) VALUES
		  (2, 1, now()), (3, 1, now()), (3, 2, now());`)
	return err
}

// ---------- cliente HTTP ----------

type resposta struct {
	status int
	corpo  map[string]any
	bruto  []byte
}

func requisita(t *testing.T, metodo, caminho, token string, corpo any) resposta {
	t.Helper()
	var leitor io.Reader
	if corpo != nil {
		b, _ := json.Marshal(corpo)
		leitor = bytes.NewReader(b)
	}
	req, err := http.NewRequest(metodo, srv.URL+caminho, leitor)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	bruto, _ := io.ReadAll(res.Body)
	r := resposta{status: res.StatusCode, bruto: bruto}
	_ = json.Unmarshal(bruto, &r.corpo)
	return r
}

func login(t *testing.T, email, senha string) string {
	t.Helper()
	r := requisita(t, "POST", "/autenticacao", "", map[string]string{"email": email, "senha": senha})
	tok, _ := r.corpo["token"].(string)
	if r.status != http.StatusCreated || tok == "" {
		t.Fatalf("login de %s falhou: %d %s", email, r.status, r.bruto)
	}
	return tok
}

func esperaStatus(t *testing.T, r resposta, status int) {
	t.Helper()
	if r.status != status {
		t.Fatalf("status %d, esperado %d; corpo: %s", r.status, status, r.bruto)
	}
}
