-- As imagens que o mestre guarda na CONTA dele, com nome: valem em todas as campanhas dele, e os outros mestres nao as
-- veem. O mapa de fundo de um tabuleiro cita uma delas pelo id, dentro do JSON do tabuleiro.
-- As versoes sao a mesma imagem em larguras menores, para o zoom. Quem as faz e um trabalho do servidor, depois do envio: a
-- versioned_pictures tem as que ele ja olhou, inclusive a pequena demais para ter versao.
-- +goose Up
CREATE TABLE account_pictures (
  userId    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  pictureId TEXT NOT NULL REFERENCES pictures(id),
  name      TEXT NOT NULL,
  PRIMARY KEY (userId, pictureId)
);

CREATE TABLE versioned_pictures (
  pictureId TEXT PRIMARY KEY REFERENCES pictures(id) ON DELETE CASCADE
);

CREATE TABLE picture_versions (
  pictureId TEXT NOT NULL REFERENCES pictures(id) ON DELETE CASCADE,
  width     INTEGER NOT NULL,
  content   BLOB NOT NULL,
  PRIMARY KEY (pictureId, width)
);

-- +goose Down
DROP TABLE picture_versions;
DROP TABLE versioned_pictures;
DROP TABLE account_pictures;
