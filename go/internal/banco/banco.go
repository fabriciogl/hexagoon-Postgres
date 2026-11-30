// Package banco substitui SQLSincrono e criar_tabelas() de
// banco_dados/sql_alchemy/configuracao/data_schema.py.
package banco

import (
	"context"
	_ "embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco/dados"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/config"
)

//go:embed schema.sql
var Schema string

// CustoBcrypt equivale a bcrypt.using(rounds=7) do passlib.
const CustoBcrypt = 7

func Conecta(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("conectando ao banco: %w", err)
	}
	return pool, nil
}

// CriaTabelas equivale a Base.metadata.create_all(): cria o que não existir.
func CriaTabelas(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, Schema)
	return err
}

// CargaInicial equivale a load_data(): se a role root ainda não existe, cria o
// usuário root, as roles root/admin/user e as precedências entre elas.
func CargaInicial(ctx context.Context, pool *pgxpool.Pool, cfg *config.Config) error {
	q := dados.New(pool)
	existe, err := q.ExisteRolePorSigla(ctx, &cfg.RootRole)
	if err != nil || existe {
		return err
	}

	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := q.WithTx(tx)

		hash, err := bcrypt.GenerateFromPassword([]byte(cfg.RootPass), CustoBcrypt)
		if err != nil {
			return err
		}
		senha := string(hash)
		root, err := q.CriaUsuario(ctx, dados.CriaUsuarioParams{
			Nome: &cfg.RootUser, Email: &cfg.RootEmail, Senha: &senha,
		})
		if err != nil {
			return fmt.Errorf("criando usuário root: %w", err)
		}

		roles := map[string]int32{}
		for _, r := range []struct{ sigla, descricao string }{
			{cfg.RootRole, "acesso com poder de superusuário"},
			{"admin", "acesso com poder de administração"},
			{"user", "acesso com poder de usuário"},
		} {
			row, err := q.CriaRole(ctx, dados.CriaRoleParams{Sigla: &r.sigla, Descricao: &r.descricao})
			if err != nil {
				return fmt.Errorf("criando role %s: %w", r.sigla, err)
			}
			roles[r.sigla] = row.ID
		}

		rootRole := roles[cfg.RootRole]
		if _, err := q.CriaAsUsuarioRole(ctx, dados.CriaAsUsuarioRoleParams{UsuarioID: &root.ID, RoleID: &rootRole}); err != nil {
			return err
		}

		for _, p := range [][2]string{{"admin", cfg.RootRole}, {"user", cfg.RootRole}, {"user", "admin"}} {
			sub, prec := roles[p[0]], roles[p[1]]
			if _, err := q.CriaAsRolePrecedencia(ctx, dados.CriaAsRolePrecedenciaParams{SubRoleID: &sub, PrecedenciaID: &prec}); err != nil {
				return err
			}
		}
		return nil
	})
}

// NaoEncontrado equivale a capturar NoResultFound.
func NaoEncontrado(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

// ErroDeDados equivale a capturar IntegrityError / DataError do SQLAlchemy
// (classes SQLSTATE 23 e 22).
func ErroDeDados(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && len(pgErr.Code) >= 2 {
		return pgErr.Code[:2] == "23" || pgErr.Code[:2] == "22"
	}
	return false
}
