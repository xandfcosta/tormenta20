-- OS PARCEIROS QUE A MAGIA TROUXE (Aliado Animal, Montaria Arcana): a linha em vigor guarda um
-- por conjuracao, e o tipo e o que se escolheu ao conjurar. `position` nao se reaproveita
-- enquanto a linha vive, porque a chave da montaria (`character_riding.partner`) a leva.
--
-- TABELA filha e nao coluna em `active_effects`: uma magia traz mais de um, e a linha sai com o
-- efeito (cascata). Ela nasce vazia: ate aqui a magia so cobrava o PM.
-- +goose Up
CREATE TABLE effect_partners (
  effectId INTEGER NOT NULL REFERENCES active_effects(id) ON DELETE CASCADE,
  position INTEGER NOT NULL,
  type TEXT NOT NULL,
  tier TEXT NOT NULL,
  sizeSteps INTEGER NOT NULL,
  maxPmPenalty INTEGER NOT NULL,
  PRIMARY KEY (effectId, position)
);

-- +goose Down
DROP TABLE effect_partners;
