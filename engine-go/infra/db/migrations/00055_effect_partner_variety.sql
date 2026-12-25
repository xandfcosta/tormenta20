-- A VARIEDADE DO PARCEIRO (ver GLOSSARY): o elemento do elemental e o morto-vivo do servo eram duas colunas da mesma
-- ideia, e nenhuma linha usa as duas. Elas viram `variety`.
--
-- O nome muda tambem nos fatos gravados, para a historia se refazer com ele: a lista de parceiros do efeito aplicado, e a
-- linha de `effect_partners` dentro do fato de ficha inteira. As fichas tocadas ficam marcadas, e o boot grava a ficha
-- como ficou: a regra de toda migracao de dados da ficha.
--
-- A tabela e REFEITA pela copia, pelo mesmo motivo da 00053.
-- +goose Up
CREATE TABLE effect_partners_copy (
  effectId INTEGER NOT NULL,
  position INTEGER NOT NULL,
  type TEXT NOT NULL,
  tier TEXT NOT NULL,
  sizeSteps INTEGER NOT NULL,
  maxPmPenalty INTEGER NOT NULL,
  secondType TEXT NOT NULL,
  variety TEXT NOT NULL,
  withAlly BOOLEAN NOT NULL,
  raises TEXT NOT NULL
);
INSERT INTO effect_partners_copy (effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, variety, withAlly, raises)
SELECT effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, element || nature, withAlly, raises FROM effect_partners;
DROP TABLE effect_partners;
CREATE TABLE effect_partners (
  effectId INTEGER NOT NULL REFERENCES active_effects(id) ON DELETE CASCADE,
  position INTEGER NOT NULL,
  type TEXT NOT NULL,
  tier TEXT NOT NULL,
  sizeSteps INTEGER NOT NULL,
  maxPmPenalty INTEGER NOT NULL,
  secondType TEXT NOT NULL,
  variety TEXT NOT NULL,
  withAlly BOOLEAN NOT NULL,
  raises TEXT NOT NULL,
  PRIMARY KEY (effectId, position)
);
INSERT INTO effect_partners (effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, variety, withAlly, raises)
SELECT effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, variety, withAlly, raises FROM effect_partners_copy;
DROP TABLE effect_partners_copy;

UPDATE facts SET payload = json_set(payload, '$.partners', (
  SELECT json_group_array(json(renamed)) FROM (
    SELECT CASE WHEN json_type(p.value, '$.element') IS NULL AND json_type(p.value, '$.nature') IS NULL THEN p.value
      ELSE json_set(json_remove(p.value, '$.element', '$.nature'), '$.variety',
        coalesce(json_extract(p.value, '$.element'), '') || coalesce(json_extract(p.value, '$.nature'), ''))
      END AS renamed
    FROM json_each(payload, '$.partners') AS p ORDER BY p.key)))
WHERE kind = 'effect-applied' AND json_type(payload, '$.partners') = 'array';

UPDATE facts SET payload = json_set(payload, '$.rows', (
  SELECT json_group_array(json(renamed)) FROM (
    SELECT CASE WHEN json_extract(r.value, '$.table') = 'effect_partners'
      THEN json_set(json_remove(r.value, '$.row.element', '$.row.nature'), '$.row.variety',
        coalesce(json_extract(r.value, '$.row.element'), '') || coalesce(json_extract(r.value, '$.row.nature'), ''))
      ELSE r.value END AS renamed
    FROM json_each(payload, '$.rows') AS r ORDER BY r.key)))
WHERE characterId IS NOT NULL AND json_type(payload, '$.rows') = 'array'
  AND instr(payload, '"effect_partners"') > 0;

INSERT OR IGNORE INTO pending_character_migrations (characterId)
SELECT e.characterId FROM active_effects e JOIN effect_partners p ON p.effectId = e.id WHERE p.variety <> '';

-- +goose Down
-- So as tabelas voltam: os fatos ficam com o nome novo, e quem volta esta migracao volta tambem o backup do banco.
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
  raises TEXT NOT NULL,
  nature TEXT NOT NULL
);
INSERT INTO effect_partners_copy (effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, element, withAlly, raises, nature)
SELECT effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, CASE WHEN variety IN ('zumbi', 'carnical', 'sombra', 'mumia') THEN '' ELSE variety END, withAlly, raises,
  CASE WHEN variety IN ('zumbi', 'carnical', 'sombra', 'mumia') THEN variety ELSE '' END FROM effect_partners;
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
SELECT effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, element, withAlly, raises, nature FROM effect_partners_copy;
DROP TABLE effect_partners_copy;
