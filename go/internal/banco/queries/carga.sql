-- Consultas usadas pela carga inicial (equivalente a banco_dados/sql_alchemy/load_data.py).
-- As inserções (CriaRole, CriaAsUsuarioRole, ...) ficam nos arquivos de cada domínio.

-- name: ExisteRolePorSigla :one
SELECT EXISTS (SELECT 1 FROM role WHERE sigla = $1 AND deletado_em IS NULL);
