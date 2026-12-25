-- O MORTO-VIVO do Servo Morto-Vivo (p206): esqueleto ou zumbi, carnical, sombra ou mumia. O patamar nao basta para
-- dize-lo, porque o carnical e a sombra sao os dois veteranos. O servo que so obedece tem o `type` vazio.
--
-- A tabela e REFEITA pela copia, pelo mesmo motivo da 00053. As linhas de hoje ficam como estao, com a natureza vazia.
-- +goose Up
CREATE TABLE effect_partners_copy (
  effectId INTEGER NOT NULL,
  position INTEGER NOT NULL,
  type TEXT NOT NULL,
  tier TEXT NOT NULL,
  sizeSteps INTEGER NOT NULL,
  maxPmPenalty INTEGER NOT NULL,
  secondType TEXT NOT NULL,
  element TEXT NOT NULL,
  withAlly BOOLEAN NOT NULL,
  raises TEXT NOT NULL
);
INSERT INTO effect_partners_copy (effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, element, withAlly, raises)
SELECT effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, element, withAlly, raises FROM effect_partners;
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
  nature TEXT NOT NULL,
  PRIMARY KEY (effectId, position)
);
INSERT INTO effect_partners (effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, element, withAlly, raises, nature)
SELECT effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, element, withAlly, raises, '' FROM effect_partners_copy;
DROP TABLE effect_partners_copy;

-- +goose Down
CREATE TABLE effect_partners_copy (
  effectId INTEGER NOT NULL,
  position INTEGER NOT NULL,
  type TEXT NOT NULL,
  tier TEXT NOT NULL,
  sizeSteps INTEGER NOT NULL,
  maxPmPenalty INTEGER NOT NULL,
  secondType TEXT NOT NULL,
  element TEXT NOT NULL,
  withAlly BOOLEAN NOT NULL,
  raises TEXT NOT NULL
);
INSERT INTO effect_partners_copy (effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, element, withAlly, raises)
SELECT effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, element, withAlly, raises FROM effect_partners WHERE nature = '';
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
SELECT effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, element, withAlly, raises FROM effect_partners_copy;
DROP TABLE effect_partners_copy;
