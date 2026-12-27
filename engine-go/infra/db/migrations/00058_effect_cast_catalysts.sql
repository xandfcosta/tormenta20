-- O catalisador gasto na conjuracao que segue em vigor (p160): ele vale em cada rolagem da magia, e por isso a linha
-- do efeito o guarda, ao lado dos aprimoramentos da 00038. O item ja saiu da mochila: a coluna e o id do verbete.
-- +goose Up
CREATE TABLE effect_cast_catalysts (
  effectId INTEGER PRIMARY KEY REFERENCES active_effects(id) ON DELETE CASCADE,
  catalogId TEXT NOT NULL
);

-- +goose Down
DROP TABLE effect_cast_catalysts;
