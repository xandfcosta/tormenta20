-- A CAMPANHA GANHA LINHA DO TEMPO (ver "linha do tempo" no GLOSSARY.md): o
-- diario passa a ter um terceiro dono, `campaignId`, e o CHECK passa a exigir
-- exatamente um dos tres. Apagar a campanha leva a historia dela na cascata,
-- como apagar a sessao ou o heroi.
--
-- Copiar, refazer e copiar de volta, e nao ALTER TABLE: o CHECK nao se troca
-- no SQLite sem refazer a tabela, e o sqlc v1.31.1 nao acompanha nem
-- ADD COLUMN entre arquivos nem RENAME TO (ver a 00010). O `id` vai junto,
-- porque ele e a ordem global que junta as abas e a sessao, e a sequencia do
-- AUTOINCREMENT tambem: o id de um fato apagado nao volta.
--
-- Comentario so em ASCII, pela razao do `query.sql`.
-- +goose Up
CREATE TABLE facts_copy (
  id          INTEGER NOT NULL,
  timeline    TEXT    NOT NULL,
  position    INTEGER NOT NULL,
  kind        TEXT    NOT NULL,
  payload     TEXT    NOT NULL,
  actorId     INTEGER,
  recordedAt  TEXT    NOT NULL,
  sessionId   INTEGER,
  characterId INTEGER
);
INSERT INTO facts_copy (id, timeline, position, kind, payload, actorId, recordedAt, sessionId, characterId)
SELECT id, timeline, position, kind, payload, actorId, recordedAt, sessionId, characterId FROM facts;

CREATE TABLE facts_sequence (seq INTEGER NOT NULL);
INSERT INTO facts_sequence (seq) SELECT seq FROM sqlite_sequence WHERE name = 'facts';

DROP TABLE facts;

CREATE TABLE facts (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  timeline    TEXT    NOT NULL,
  position    INTEGER NOT NULL,
  kind        TEXT    NOT NULL,
  payload     TEXT    NOT NULL,
  actorId     INTEGER REFERENCES users(id) ON DELETE SET NULL,
  recordedAt  TEXT    NOT NULL,
  sessionId   INTEGER REFERENCES sessions(id) ON DELETE CASCADE,
  characterId INTEGER REFERENCES characters(id) ON DELETE CASCADE,
  campaignId  INTEGER REFERENCES campaigns(id) ON DELETE CASCADE,
  UNIQUE (timeline, position),
  CHECK ((sessionId IS NOT NULL) + (characterId IS NOT NULL) + (campaignId IS NOT NULL) = 1)
);
INSERT INTO facts (id, timeline, position, kind, payload, actorId, recordedAt, sessionId, characterId)
SELECT id, timeline, position, kind, payload, actorId, recordedAt, sessionId, characterId FROM facts_copy ORDER BY id;
-- O diario sem fato nenhum nao deixa linha em sqlite_sequence para trocar.
INSERT INTO sqlite_sequence (name, seq) SELECT 'facts', MAX(seq) FROM facts_sequence
WHERE NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'facts') AND EXISTS (SELECT 1 FROM facts_sequence);
UPDATE sqlite_sequence SET seq = (SELECT MAX(seq) FROM facts_sequence)
WHERE name = 'facts' AND seq < (SELECT MAX(seq) FROM facts_sequence);

DROP TABLE facts_copy;
DROP TABLE facts_sequence;

-- +goose Down
-- A volta perde a historia das campanhas: a tabela de antes nao tem dono para ela.
CREATE TABLE facts_copy (
  id          INTEGER NOT NULL,
  timeline    TEXT    NOT NULL,
  position    INTEGER NOT NULL,
  kind        TEXT    NOT NULL,
  payload     TEXT    NOT NULL,
  actorId     INTEGER,
  recordedAt  TEXT    NOT NULL,
  sessionId   INTEGER,
  characterId INTEGER
);
INSERT INTO facts_copy (id, timeline, position, kind, payload, actorId, recordedAt, sessionId, characterId)
SELECT id, timeline, position, kind, payload, actorId, recordedAt, sessionId, characterId FROM facts
WHERE campaignId IS NULL;
DROP TABLE facts;
CREATE TABLE facts (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  timeline    TEXT    NOT NULL,
  position    INTEGER NOT NULL,
  kind        TEXT    NOT NULL,
  payload     TEXT    NOT NULL,
  actorId     INTEGER REFERENCES users(id) ON DELETE SET NULL,
  recordedAt  TEXT    NOT NULL,
  sessionId   INTEGER REFERENCES sessions(id) ON DELETE CASCADE,
  characterId INTEGER REFERENCES characters(id) ON DELETE CASCADE,
  UNIQUE (timeline, position),
  CHECK ((sessionId IS NULL) <> (characterId IS NULL))
);
INSERT INTO facts (id, timeline, position, kind, payload, actorId, recordedAt, sessionId, characterId)
SELECT id, timeline, position, kind, payload, actorId, recordedAt, sessionId, characterId FROM facts_copy ORDER BY id;
DROP TABLE facts_copy;
