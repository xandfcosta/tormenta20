-- O MONTADO SAI JUNTO COM A PRESENCA da montaria chamada (p84).
--
-- A Montaria Sagrada so esta com o paladino enquanto o efeito da invocacao
-- vive, e o montado guardado a parte sobrevivia a ela: a montaria invocada na
-- cena seguinte chegava com ele em cima. `presenceEffectId` aponta para o
-- efeito que sustenta a montaria, em cascata: apagar o efeito, por qualquer
-- caminho, apaga o montado. NULL e a montaria que esta sempre la (o companheiro
-- animal, o cavalo comprado, a que a regra da mesa mantem), e ai nada a leva.
--
-- TABELA NOVA, e nao coluna em `character_mount`: o sqlc nao enxerga
-- `ADD COLUMN` de outro arquivo, nem o `RENAME` do rebuild (docs/infra.md).
-- +goose Up
CREATE TABLE character_riding (
  characterId      INTEGER PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
  partner          TEXT    NOT NULL,
  presenceEffectId INTEGER REFERENCES active_effects(id) ON DELETE CASCADE
);
INSERT INTO character_riding (characterId, partner) SELECT characterId, partner FROM character_mount;
DROP TABLE character_mount;

-- +goose Down
CREATE TABLE character_mount (
  characterId INTEGER PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
  partner     TEXT    NOT NULL
);
INSERT INTO character_mount (characterId, partner) SELECT characterId, partner FROM character_riding;
DROP TABLE character_riding;
