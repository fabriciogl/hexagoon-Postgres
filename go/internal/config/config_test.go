package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDSN(t *testing.T) {
	casos := []struct {
		endereco, quer string
	}{
		{"0.0.0.0:5432/hexagoon", "postgres://postgres:s%40nha@0.0.0.0:5432/hexagoon"},
		{"/hexagoon?unix_sock=/cloudsql/hexsaturn:us-east1:db-hexagoon/.s.PGSQL.5432",
			"postgres://postgres:s%40nha@/hexagoon?host=%2Fcloudsql%2Fhexsaturn%3Aus-east1%3Adb-hexagoon"},
	}
	for _, c := range casos {
		cfg := &Config{DBUser: "postgres", DBPass: "s@nha", DBAddress: c.endereco}
		if got := cfg.DSN(); got != c.quer {
			t.Errorf("DSN(%q)\n  = %s\n  quer %s", c.endereco, got, c.quer)
		}
	}
	if got := (&Config{DBURL: "postgres://x"}).DSN(); got != "postgres://x" {
		t.Errorf("db_url deveria ter precedência: %s", got)
	}
}

func TestCarregaDeComAmbienteESecrets(t *testing.T) {
	dir := t.TempDir()
	escreve := func(nome, conteudo string) {
		if err := os.WriteFile(filepath.Join(dir, nome), []byte(conteudo), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	escreve("settings.toml", `
[default]
root_role = "root"
db_user = ""
[testing]
db_user = "postgres"
db_address = "0.0.0.0:5432/hexagoon_test"
`)
	escreve(".secrets.toml", `
[default]
jwt_hash = "padrao"
[testing]
db_pass = "secret"
`)
	t.Setenv("HEXAGOON_JWT_HASH", "da-env")

	cfg, err := CarregaDe(dir, "testing")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DBUser != "postgres" || cfg.DBPass != "secret" || cfg.RootRole != "root" {
		t.Fatalf("merge default/ambiente incorreto: %+v", cfg)
	}
	if cfg.JWTHash != "da-env" {
		t.Fatalf("variável de ambiente não sobrescreveu: %q", cfg.JWTHash)
	}
	if cfg.JWTAlgo != "HS256" || cfg.Porta != "8000" {
		t.Fatalf("padrões não aplicados: %+v", cfg)
	}
}
