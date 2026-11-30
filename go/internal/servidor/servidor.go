// Package servidor monta o roteador HTTP (equivalente ao main.py do FastAPI).
package servidor

import (
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/fabriciogl/hexagoon-postgres/go/internal/asroleprecedencia"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/asusuariorole"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/autenticacao"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/role"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/usuario"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/web"
)

func Novo(a *web.App) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:8000"},
		AllowCredentials: false,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"Authorization"},
	}))

	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		web.EscreveJSON(w, http.StatusNotFound, map[string]string{"detail": "Not Found"})
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		web.EscreveJSON(w, http.StatusMethodNotAllowed, map[string]string{"detail": "Method Not Allowed"})
	})

	r.Get("/", func(w http.ResponseWriter, _ *http.Request) {
		web.EscreveJSON(w, http.StatusOK, map[string]string{"resultado": "Hello World"})
	})

	r.Get("/openapi.json", servirOpenAPI)
	r.Get("/docs", servirDocs)

	if st, err := os.Stat(a.Cfg.EstaticosDir); err == nil && st.IsDir() {
		arquivos := http.StripPrefix("/estaticos/", http.FileServer(http.Dir(a.Cfg.EstaticosDir)))
		r.Get("/estaticos/*", arquivos.ServeHTTP)
		r.Head("/estaticos/*", arquivos.ServeHTTP)
	}

	r.Mount("/usuario", usuario.Rotas(a))
	r.Mount("/role", role.Rotas(a))
	r.Mount("/as_usuario_role", asusuariorole.Rotas(a))
	r.Mount("/autenticacao", autenticacao.Rotas(a))
	r.Mount("/as_role_precedencia", asroleprecedencia.Rotas(a))

	return r
}
