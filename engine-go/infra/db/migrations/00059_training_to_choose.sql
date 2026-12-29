-- Os beneficios que vieram do treino para o nivel anterior e esperam a escolha (p277, na mesa em que o treino nao acaba ao
-- subir). Tabela, e nao coluna: sem beneficio a escolher nao ha linha.
-- +goose Up
CREATE TABLE character_training_to_choose (
  characterId INTEGER PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
  benefits INTEGER NOT NULL
);

-- +goose Down
DROP TABLE character_training_to_choose;
