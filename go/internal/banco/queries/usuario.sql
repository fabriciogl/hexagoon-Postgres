-- Todas as consultas filtram explicitamente "deletado_em IS NULL", substituindo o
-- with_loader_criteria global do SQLAlchemy. Exceção: ExisteEmail, que de propósito
-- considera também os registros deletados.

-- name: BuscaUsuario :one
SELECT * FROM usuario
WHERE id = $1 AND deletado_em IS NULL;

-- name: BuscaUsuarioAtivo :one
SELECT * FROM usuario
WHERE id = $1 AND ativo = TRUE AND deletado_em IS NULL;

-- name: BuscaUsuarioPorEmail :one
SELECT * FROM usuario
WHERE email = $1 AND deletado_em IS NULL;

-- name: ExisteEmail :one
SELECT EXISTS (SELECT 1 FROM usuario WHERE email = $1);

-- name: CriaUsuario :one
INSERT INTO usuario (nome, email, senha, ativo, criado_em, criador_id)
VALUES (sqlc.arg(nome), sqlc.arg(email), sqlc.arg(senha), TRUE, now(), sqlc.narg(criador_id))
RETURNING *;

-- name: AtualizaUsuario :one
UPDATE usuario
SET nome         = COALESCE(sqlc.narg(nome), nome),
    email        = COALESCE(sqlc.narg(email), email),
    senha        = COALESCE(sqlc.narg(senha), senha),
    alterado_em  = now(),
    alterador_id = sqlc.narg(alterador_id)
WHERE id = sqlc.arg(id) AND deletado_em IS NULL
RETURNING *;

-- name: InativaUsuario :exec
UPDATE usuario
SET ativo = FALSE, alterado_em = now(), alterador_id = sqlc.narg(alterador_id)
WHERE id = sqlc.arg(id) AND deletado_em IS NULL;

-- name: ReativaUsuario :exec
UPDATE usuario
SET ativo = TRUE, alterado_em = now()
WHERE id = $1 AND deletado_em IS NULL;

-- name: SoftDeleteUsuario :execrows
UPDATE usuario
SET deletado_em = now(), alterado_em = now(), deletador_id = sqlc.narg(deletador_id)
WHERE id = sqlc.arg(id) AND deletado_em IS NULL;

-- name: ListaRolesDoUsuario :many
-- Equivalente a usuario.a_roles (com role carregada).
SELECT aur.criado_em, r.id AS role_id, r.sigla, r.descricao
FROM as_usuario_role aur
JOIN role r ON r.id = aur.role_id AND r.deletado_em IS NULL
WHERE aur.usuario_id = $1 AND aur.deletado_em IS NULL
ORDER BY aur.id;

-- name: ListaSiglasAutorizadas :many
-- Roles diretas do usuário + sub-roles herdadas via as_role_precedencia (um nível),
-- equivalente ao cálculo de all_roles em valida_role.
SELECT r.sigla
FROM as_usuario_role aur
JOIN role r ON r.id = aur.role_id AND r.deletado_em IS NULL
WHERE aur.usuario_id = $1 AND aur.deletado_em IS NULL
UNION
SELECT sr.sigla
FROM as_usuario_role aur
JOIN role r ON r.id = aur.role_id AND r.deletado_em IS NULL
JOIN as_role_precedencia arp ON arp.precedencia_id = r.id AND arp.deletado_em IS NULL
JOIN role sr ON sr.id = arp.sub_role_id AND sr.deletado_em IS NULL
WHERE aur.usuario_id = $1 AND aur.deletado_em IS NULL;
