-- name: BuscaRole :one
SELECT * FROM role
WHERE id = $1 AND deletado_em IS NULL;

-- name: ExisteSigla :one
-- Sigla em uso por outra role (excluir_id = 0 na criação).
SELECT EXISTS (
    SELECT 1 FROM role
    WHERE sigla = sqlc.arg(sigla) AND id <> sqlc.arg(excluir_id) AND deletado_em IS NULL
);

-- name: AtualizaRole :one
UPDATE role
SET sigla        = COALESCE(sqlc.narg(sigla), sigla),
    descricao    = COALESCE(sqlc.narg(descricao), descricao),
    alterado_em  = now(),
    alterador_id = sqlc.narg(alterador_id)
WHERE id = sqlc.arg(id) AND deletado_em IS NULL
RETURNING *;

-- name: SoftDeleteRole :execrows
UPDATE role
SET deletado_em = now(), alterado_em = now(), deletador_id = sqlc.narg(deletador_id)
WHERE id = sqlc.arg(id) AND deletado_em IS NULL;

-- name: CriaRole :one
INSERT INTO role (sigla, descricao, criado_em, criador_id)
VALUES (sqlc.arg(sigla), sqlc.arg(descricao), now(), sqlc.narg(criador_id))
RETURNING *;
