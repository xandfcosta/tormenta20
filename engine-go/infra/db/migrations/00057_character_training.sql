-- O treinamento (p277): o que o personagem ja recebeu do proximo nivel, uma linha por personagem. O nivel nao mora aqui:
-- e sempre o seguinte ao da ficha, e subir apaga a linha.
-- +goose Up
CREATE TABLE character_training (
  characterId INTEGER PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
  className TEXT NOT NULL,
  hitPoints BOOLEAN NOT NULL DEFAULT FALSE,
  manaPoints BOOLEAN NOT NULL DEFAULT FALSE,
  expertises BOOLEAN NOT NULL DEFAULT FALSE,
  ability TEXT NOT NULL DEFAULT ''
);

-- +goose Down
DROP TABLE character_training;
