// Package config substitui o Dynaconf do projeto Python.
//
// Lê os mesmos arquivos (settings.toml e .secrets.toml), com as mesmas seções por
// ambiente ([default], [development], [testing], [production]). O ambiente é escolhido
// pela variável ENV_FOR_DYNACONF (mantida por compatibilidade), e qualquer chave pode
// ser sobrescrita por variável de ambiente HEXAGOON_<CHAVE> (ex.: HEXAGOON_DB_PASS).
package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Ambiente string

	RootUser  string
	RootEmail string
	RootPass  string
	RootRole  string

	JWTHash string
	JWTAlgo string

	DBDriver  string // ignorado em Go (era o driver do SQLAlchemy); mantido por compatibilidade
	DBUser    string
	DBPass    string
	DBAddress string
	DBURL     string // opcional: se preenchido, tem precedência sobre DBUser/DBPass/DBAddress

	Porta        string
	EstaticosDir string
}

var chaves = []string{
	"root_user", "root_email", "root_pass", "root_role",
	"jwt_hash", "jwt_algo",
	"db_driver", "db_user", "db_pass", "db_address", "db_url",
	"porta", "estaticos_dir",
}

// Carrega lê a configuração do diretório indicado por HEXAGOON_CONFIG_DIR. Sem ela,
// procura settings.toml no diretório atual e depois no diretório pai (a raiz do
// projeto Python, já que o código Go fica em go/).
func Carrega() (*Config, error) {
	dir := os.Getenv("HEXAGOON_CONFIG_DIR")
	if dir == "" {
		dir = "."
		if _, err := os.Stat(filepath.Join(dir, "settings.toml")); err != nil {
			if _, err := os.Stat(filepath.Join("..", "settings.toml")); err == nil {
				dir = ".."
			}
		}
	}
	ambiente := os.Getenv("ENV_FOR_DYNACONF")
	if ambiente == "" {
		ambiente = "development"
	}
	return CarregaDe(dir, ambiente)
}

// CarregaDe lê settings.toml e .secrets.toml de dir para o ambiente informado.
func CarregaDe(dir, ambiente string) (*Config, error) {
	valores := map[string]string{}

	for _, arquivo := range []string{"settings.toml", ".secrets.toml"} {
		caminho := filepath.Join(dir, arquivo)
		if _, err := os.Stat(caminho); err != nil {
			continue
		}
		var secoes map[string]map[string]any
		if _, err := toml.DecodeFile(caminho, &secoes); err != nil {
			return nil, fmt.Errorf("lendo %s: %w", caminho, err)
		}
		// [default] primeiro, depois o ambiente escolhido sobrescreve.
		for _, secao := range []string{"default", strings.ToLower(ambiente)} {
			for k, v := range secoes[secao] {
				valores[strings.ToLower(k)] = fmt.Sprint(v)
			}
		}
	}

	for _, k := range chaves {
		if v, ok := os.LookupEnv("HEXAGOON_" + strings.ToUpper(k)); ok {
			valores[k] = v
		}
	}
	if v := os.Getenv("PORT"); v != "" && valores["porta"] == "" {
		valores["porta"] = v
	}

	c := &Config{
		Ambiente:     ambiente,
		RootUser:     valores["root_user"],
		RootEmail:    valores["root_email"],
		RootPass:     valores["root_pass"],
		RootRole:     padrao(valores["root_role"], "root"),
		JWTHash:      valores["jwt_hash"],
		JWTAlgo:      padrao(valores["jwt_algo"], "HS256"),
		DBDriver:     valores["db_driver"],
		DBUser:       valores["db_user"],
		DBPass:       valores["db_pass"],
		DBAddress:    valores["db_address"],
		DBURL:        valores["db_url"],
		Porta:        padrao(valores["porta"], "8000"),
		EstaticosDir: valores["estaticos_dir"],
	}
	if c.EstaticosDir == "" {
		c.EstaticosDir = filepath.Join(dir, "estaticos")
	}
	return c, nil
}

// DSN monta a URL de conexão do pgx a partir das mesmas chaves usadas pelo SQLAlchemy.
//
//	db_address = "0.0.0.0:5432/hexagoon"
//	  -> postgres://user:pass@0.0.0.0:5432/hexagoon
//	db_address = "/hexagoon?unix_sock=/cloudsql/proj:reg:inst/.s.PGSQL.5432"
//	  -> postgres://user:pass@/hexagoon?host=/cloudsql/proj:reg:inst
func (c *Config) DSN() string {
	if c.DBURL != "" {
		return c.DBURL
	}
	usuario := url.UserPassword(c.DBUser, c.DBPass).String()
	endereco := c.DBAddress

	if i := strings.Index(endereco, "?unix_sock="); i >= 0 {
		socket := endereco[i+len("?unix_sock="):]
		if strings.HasPrefix(filepath.Base(socket), ".s.PGSQL.") {
			socket = filepath.Dir(socket)
		}
		return fmt.Sprintf("postgres://%s@%s?host=%s", usuario, endereco[:i], url.QueryEscape(socket))
	}
	return fmt.Sprintf("postgres://%s@%s", usuario, endereco)
}

func padrao(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
