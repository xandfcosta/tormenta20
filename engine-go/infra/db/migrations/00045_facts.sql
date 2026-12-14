-- O DIARIO: os fatos de cada linha do tempo, em ordem (ver "diario" e "fato"
-- no GLOSSARY.md). E a fonte da verdade da sessao, do tabuleiro e da ficha; o
-- resto e projecao dele.
--
-- `id` e a ordem GLOBAL, e AUTOINCREMENT para um id apagado nunca voltar: a
-- historia de uma sessao apagada nao empresta o numero para outra.
-- `position` numera a linha do tempo a partir de 1, e o UNIQUE e quem recusa
-- dois gestos escrevendo a mesma posicao.
--
-- O DONO de cada fato e uma coluna com chave estrangeira, e nao so o nome da
-- linha do tempo: e a cascata que apaga a historia junto com a sessao ou o
-- heroi. O CHECK exige exatamente um dono.
--
-- `duringSessionId` e a sessao em que o gesto da FICHA aconteceu: a sessao
-- ativa da campanha do heroi naquele momento. Ela NAO e dona, e por isso nao
-- cascateia: apagar a sessao desliga a ligacao e deixa a historia do heroi.
-- +goose Up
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
  duringSessionId INTEGER REFERENCES sessions(id) ON DELETE SET NULL,
  UNIQUE (timeline, position),
  CHECK ((sessionId IS NULL) <> (characterId IS NULL))
);

-- +goose Down
DROP TABLE facts;
