-- name: BuscaAsRolePrecedencia :one
SELECT * FROM as_role_precedencia
WHERE id = $1 AND deletado_em IS NULL;

-- name: DetalhaAsRolePrecedencia :one
-- Equivalente ao carregamento de .precedencia e .sub_role para o AsRolePrecedenciaOut.
SELECT arp.id, arp.criado_em,
       p.id AS precedencia_id, p.sigla AS precedencia_sigla, p.descricao AS precedencia_descricao,
       s.id AS sub_role_id, s.sigla AS sub_role_sigla, s.descricao AS sub_role_descricao
FROM as_role_precedencia arp
JOIN role p ON p.id = arp.precedencia_id
JOIN role s ON s.id = arp.sub_role_id
WHERE arp.id = $1;

-- name: PrecedenciaPossuiSubRole :one
-- A precedência já tem (em outra associação) uma sub-role com a mesma sigla?
SELECT EXISTS (
    SELECT 1
    FROM as_role_precedencia arp
    JOIN role s ON s.id = arp.sub_role_id AND s.deletado_em IS NULL
    WHERE arp.precedencia_id = sqlc.arg(precedencia_id)
      AND arp.deletado_em IS NULL
      AND arp.id <> sqlc.arg(excluir_id)
      AND s.sigla = (SELECT r2.sigla FROM role r2 WHERE r2.id = sqlc.arg(sub_role_id))
);

-- name: AtualizaAsRolePrecedencia :one
UPDATE as_role_precedencia
SET sub_role_id    = COALESCE(sqlc.narg(sub_role_id), sub_role_id),
    precedencia_id = COALESCE(sqlc.narg(precedencia_id), precedencia_id),
    alterado_em    = now(),
    alterador_id   = sqlc.narg(alterador_id)
WHERE id = sqlc.arg(id) AND deletado_em IS NULL
RETURNING *;

-- name: SoftDeleteAsRolePrecedencia :execrows
UPDATE as_role_precedencia
SET deletado_em = now(), alterado_em = now(), deletador_id = sqlc.narg(deletador_id)
WHERE id = sqlc.arg(id) AND deletado_em IS NULL;

-- name: CriaAsRolePrecedencia :one
INSERT INTO as_role_precedencia (sub_role_id, precedencia_id, criado_em, criador_id)
VALUES (sqlc.arg(sub_role_id), sqlc.arg(precedencia_id), now(), sqlc.narg(criador_id))
RETURNING *;
