-- name: BuscaAsUsuarioRole :one
SELECT * FROM as_usuario_role
WHERE id = $1 AND deletado_em IS NULL;

-- name: DetalhaAsUsuarioRole :one
-- Equivalente ao carregamento de .usuario e .role para o AsUsuarioRoleOut.
SELECT aur.id, aur.criado_em,
       u.id AS usuario_id, u.nome AS usuario_nome, u.email AS usuario_email,
       r.id AS role_id, r.sigla AS role_sigla, r.descricao AS role_descricao
FROM as_usuario_role aur
JOIN usuario u ON u.id = aur.usuario_id
JOIN role r ON r.id = aur.role_id
WHERE aur.id = $1;

-- name: UsuarioPossuiSigla :one
-- O usuário já tem (em outra associação) uma role com a mesma sigla da role informada?
SELECT EXISTS (
    SELECT 1
    FROM as_usuario_role aur
    JOIN role r ON r.id = aur.role_id AND r.deletado_em IS NULL
    WHERE aur.usuario_id = sqlc.arg(usuario_id)
      AND aur.deletado_em IS NULL
      AND aur.id <> sqlc.arg(excluir_id)
      AND r.sigla = (SELECT r2.sigla FROM role r2 WHERE r2.id = sqlc.arg(role_id))
);

-- name: AtualizaAsUsuarioRole :one
UPDATE as_usuario_role
SET usuario_id   = COALESCE(sqlc.narg(usuario_id), usuario_id),
    role_id      = COALESCE(sqlc.narg(role_id), role_id),
    alterado_em  = now(),
    alterador_id = sqlc.narg(alterador_id)
WHERE id = sqlc.arg(id) AND deletado_em IS NULL
RETURNING *;

-- name: SoftDeleteAsUsuarioRole :execrows
UPDATE as_usuario_role
SET deletado_em = now(), alterado_em = now(), deletador_id = sqlc.narg(deletador_id)
WHERE id = sqlc.arg(id) AND deletado_em IS NULL;

-- name: CriaAsUsuarioRole :one
INSERT INTO as_usuario_role (usuario_id, role_id, criado_em, criador_id)
VALUES (sqlc.arg(usuario_id), sqlc.arg(role_id), now(), sqlc.narg(criador_id))
RETURNING *;
