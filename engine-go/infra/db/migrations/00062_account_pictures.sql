-- As imagens que o mestre guarda na CONTA dele, com nome: valem em todas as campanhas dele, e os outros mestres nao as
-- veem. O mapa de fundo de um tabuleiro cita uma delas pelo id, dentro do JSON do tabuleiro.
-- +goose Up
CREATE TABLE account_pictures (
  userId    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  pictureId TEXT NOT NULL REFERENCES pictures(id),
  name      TEXT NOT NULL,
  PRIMARY KEY (userId, pictureId)
);

-- +goose Down
DROP TABLE account_pictures;
