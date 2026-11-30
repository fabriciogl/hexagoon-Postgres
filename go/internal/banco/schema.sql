-- Schema equivalente ao gerado por Base.metadata.create_all() no projeto Python.
-- Idempotente: pode ser executado em um banco já criado pela versão Python.
-- Também é a fonte de schema usada pelo sqlc (sqlc.yaml).

CREATE TABLE IF NOT EXISTS usuario (
    id           SERIAL PRIMARY KEY,
    nome         VARCHAR(150),
    email        VARCHAR(150),
    senha        VARCHAR,
    ativo        BOOLEAN,
    criado_em    TIMESTAMP,
    alterado_em  TIMESTAMP,
    deletado_em  TIMESTAMP,
    criador_id   INTEGER REFERENCES usuario (id),
    alterador_id INTEGER REFERENCES usuario (id),
    deletador_id INTEGER REFERENCES usuario (id)
);
CREATE INDEX IF NOT EXISTS ix_usuario_id ON usuario (id);
CREATE UNIQUE INDEX IF NOT EXISTS ix_usuario_email ON usuario (email);

CREATE TABLE IF NOT EXISTS role (
    id           SERIAL PRIMARY KEY,
    descricao    VARCHAR(150),
    sigla        VARCHAR(10),
    criado_em    TIMESTAMP,
    alterado_em  TIMESTAMP,
    deletado_em  TIMESTAMP,
    criador_id   INTEGER REFERENCES usuario (id),
    alterador_id INTEGER REFERENCES usuario (id),
    deletador_id INTEGER REFERENCES usuario (id)
);
CREATE INDEX IF NOT EXISTS ix_role_id ON role (id);

CREATE TABLE IF NOT EXISTS as_usuario_role (
    id           SERIAL PRIMARY KEY,
    usuario_id   INTEGER REFERENCES usuario (id),
    role_id      INTEGER REFERENCES role (id),
    criado_em    TIMESTAMP,
    alterado_em  TIMESTAMP,
    deletado_em  TIMESTAMP,
    criador_id   INTEGER REFERENCES usuario (id),
    alterador_id INTEGER REFERENCES usuario (id),
    deletador_id INTEGER REFERENCES usuario (id)
);
CREATE INDEX IF NOT EXISTS ix_as_usuario_role_id ON as_usuario_role (id);

CREATE TABLE IF NOT EXISTS as_role_precedencia (
    id             SERIAL PRIMARY KEY,
    sub_role_id    INTEGER REFERENCES role (id),
    precedencia_id INTEGER REFERENCES role (id),
    criado_em      TIMESTAMP,
    alterado_em    TIMESTAMP,
    deletado_em    TIMESTAMP,
    criador_id     INTEGER REFERENCES usuario (id),
    alterador_id   INTEGER REFERENCES usuario (id),
    deletador_id   INTEGER REFERENCES usuario (id)
);
CREATE INDEX IF NOT EXISTS ix_as_role_precedencia_id ON as_role_precedencia (id);
