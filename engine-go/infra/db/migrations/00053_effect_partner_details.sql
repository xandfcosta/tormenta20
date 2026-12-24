-- O QUE O ELEMENTAL E O DESPERTAR CONSCIENCIA GUARDAM A MAIS: o segundo tipo, o elemento, quem
-- ele ajuda, e o parceiro que a magia melhorou (`raises` e a chave dele, `engine.Partner.Key`).
--
-- A tabela e REFEITA, e nao estendida: o sqlc nao enxerga `ALTER TABLE ADD COLUMN` de um
-- arquivo de migracao novo. A copia existe porque a tabela nova tem de NASCER com o nome dela: o
-- `schema_check` le o `CREATE TABLE`, e nao um `RENAME`. As linhas de hoje ficam como estao, com
-- o vazio do que nao tinham.
-- +goose Up
CREATE TABLE effect_partners_copy (
  effectId INTEGER NOT NULL,
  position INTEGER NOT NULL,
  type TEXT NOT NULL,
  tier TEXT NOT NULL,
  sizeSteps INTEGER NOT NULL,
  maxPmPenalty INTEGER NOT NULL
);
INSERT INTO effect_partners_copy (effectId, position, type, tier, sizeSteps, maxPmPenalty)
SELECT effectId, position, type, tier, sizeSteps, maxPmPenalty FROM effect_partners;
DROP TABLE effect_partners;
CREATE TABLE effect_partners (
  effectId INTEGER NOT NULL REFERENCES active_effects(id) ON DELETE CASCADE,
  position INTEGER NOT NULL,
  type TEXT NOT NULL,
  tier TEXT NOT NULL,
  sizeSteps INTEGER NOT NULL,
  maxPmPenalty INTEGER NOT NULL,
  secondType TEXT NOT NULL,
  element TEXT NOT NULL,
  withAlly BOOLEAN NOT NULL,
  raises TEXT NOT NULL,
  PRIMARY KEY (effectId, position)
);
INSERT INTO effect_partners (effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, element, withAlly, raises)
SELECT effectId, position, type, tier, sizeSteps, maxPmPenalty, '', '', 0, '' FROM effect_partners_copy;
DROP TABLE effect_partners_copy;

-- +goose Down
CREATE TABLE effect_partners_copy (
  effectId INTEGER NOT NULL,
  position INTEGER NOT NULL,
  type TEXT NOT NULL,
  tier TEXT NOT NULL,
  sizeSteps INTEGER NOT NULL,
  maxPmPenalty INTEGER NOT NULL
);
INSERT INTO effect_partners_copy (effectId, position, type, tier, sizeSteps, maxPmPenalty)
SELECT effectId, position, type, tier, sizeSteps, maxPmPenalty FROM effect_partners WHERE raises = '';
DROP TABLE effect_partners;
CREATE TABLE effect_partners (
  effectId INTEGER NOT NULL REFERENCES active_effects(id) ON DELETE CASCADE,
  position INTEGER NOT NULL,
  type TEXT NOT NULL,
  tier TEXT NOT NULL,
  sizeSteps INTEGER NOT NULL,
  maxPmPenalty INTEGER NOT NULL,
  PRIMARY KEY (effectId, position)
);
INSERT INTO effect_partners (effectId, position, type, tier, sizeSteps, maxPmPenalty)
SELECT effectId, position, type, tier, sizeSteps, maxPmPenalty FROM effect_partners_copy;
DROP TABLE effect_partners_copy;
