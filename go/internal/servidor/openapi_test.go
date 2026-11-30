package servidor

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/fabriciogl/hexagoon-postgres/go/internal/config"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/web"
)

// Rotas que não são parte da API documentada.
var foraDoSpec = map[string]bool{
	"GET /estaticos/*":  true,
	"GET /docs":         true,
	"GET /openapi.json": true,
}

// TestOpenAPICobreTodasAsRotas falha se uma rota existir no roteador e não no
// openapi.yaml, ou vice-versa — o spec é manual, então este teste o mantém honesto.
func TestOpenAPICobreTodasAsRotas(t *testing.T) {
	app := &web.App{Cfg: &config.Config{EstaticosDir: t.TempDir()}}
	roteador := Novo(app).(chi.Routes)

	noCodigo := map[string]bool{}
	err := chi.Walk(roteador, func(metodo, rota string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if metodo == http.MethodHead || metodo == http.MethodOptions {
			return nil
		}
		rota = strings.ReplaceAll(rota, "/*/", "/")
		if len(rota) > 1 {
			rota = strings.TrimSuffix(rota, "/")
		}
		chave := metodo + " " + rota
		if !foraDoSpec[chave] {
			noCodigo[chave] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(openapiJSON, &doc); err != nil {
		t.Fatal(err)
	}
	noSpec := map[string]bool{}
	for rota, ops := range doc.Paths {
		for metodo := range ops {
			if metodo == "parameters" {
				continue
			}
			noSpec[strings.ToUpper(metodo)+" "+rota] = true
		}
	}

	for _, r := range ordenadas(noCodigo) {
		if !noSpec[r] {
			t.Errorf("rota sem documentação no openapi.yaml: %s", r)
		}
	}
	for _, r := range ordenadas(noSpec) {
		if !noCodigo[r] {
			t.Errorf("rota documentada mas inexistente no código: %s", r)
		}
	}
	if len(noCodigo) < 20 {
		t.Fatalf("poucas rotas encontradas (%d), Walk não funcionou como esperado: %v", len(noCodigo), ordenadas(noCodigo))
	}
}

func ordenadas(m map[string]bool) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
