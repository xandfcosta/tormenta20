-- A CONTA APAGADA FICA, MARCADA (decisao do dono): os personagens dela seguem
-- nas mesas de outros mestres, e apagar a linha de `users` os levaria pela
-- cascata de `characters.ownerId`. A linha EXISTIR aqui e a marca: a conta nao
-- entra, o e-mail continua tomado, e restaurar e apagar esta linha.
--
-- Tabela propria e nao coluna em `users`: o sqlc v1.31.1 nao propaga
-- ALTER TABLE ADD COLUMN entre arquivos de migracao (ver a 00007).
--
-- Comentario so em ASCII, pela razao do `query.sql`.
-- +goose Up
CREATE TABLE deleted_accounts (
  userId    INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  deletedBy INTEGER REFERENCES users(id) ON DELETE SET NULL,
  deletedAt TEXT    NOT NULL
);

-- +goose Down
DROP TABLE deleted_accounts;
