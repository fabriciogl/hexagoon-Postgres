-- Consultas usadas pela carga inicial (equivalente a banco_dados/sql_alchemy/load_data.py).
-- Os CRUDs de role e das associações serão adicionados junto com seus domínios.

-- name: ExisteRolePorSigla :one
SELECT EXISTS (SELECT 1 FROM role WHERE sigla = $1 AND deletado_em IS NULL);

-- name: CriaRole :one
INSERT INTO role (sigla, descricao, criado_em, criador_id)
VALUES (sqlc.arg(sigla), sqlc.arg(descricao), now(), sqlc.narg(criador_id))
RETURNING *;

-- name: CriaAsUsuarioRole :one
INSERT INTO as_usuario_role (usuario_id, role_id, criado_em, criador_id)
VALUES (sqlc.arg(usuario_id), sqlc.arg(role_id), now(), sqlc.narg(criador_id))
RETURNING *;

-- name: CriaAsRolePrecedencia :one
INSERT INTO as_role_precedencia (sub_role_id, precedencia_id, criado_em, criador_id)
VALUES (sqlc.arg(sub_role_id), sqlc.arg(precedencia_id), now(), sqlc.narg(criador_id))
RETURNING *;
