-- As CONDICOES do livro na ficha (p394-395) saem da coluna JSON
-- characters.activeConditions e passam a ter tabela propria, uma linha por
-- condicao. O nome nao e character_conditions de proposito: ficaria a uma letra
-- de character_conditionals, o opt-in do JOGADOR (C6 no GLOSSARY.md).
--
-- A copia le o array de cada ficha com json_each. O DISTINCT protege a chave
-- primaria de um array antigo que repetisse um id.
-- +goose Up
CREATE TABLE character_active_conditions (
  characterId INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  conditionId TEXT    NOT NULL,
  PRIMARY KEY (characterId, conditionId)
);

INSERT INTO character_active_conditions (characterId, conditionId)
SELECT DISTINCT c.id, j.value FROM characters c, json_each(c.activeConditions) j;

ALTER TABLE characters DROP COLUMN activeconditions;

-- +goose Down
ALTER TABLE characters ADD COLUMN activeConditions TEXT NOT NULL DEFAULT '[]';

UPDATE characters SET activeConditions = COALESCE(
  (SELECT json_group_array(conditionId) FROM character_active_conditions WHERE characterId = characters.id),
  '[]');

DROP TABLE character_active_conditions;
