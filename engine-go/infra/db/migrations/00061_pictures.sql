-- As imagens enviadas, e a imagem de cada personagem. O id e o SHA-256 dos bytes: a mesma imagem enviada duas vezes e uma
-- linha so, e o endereco dela pode ficar em cache para sempre. Os bytes moram no banco para o backup do banco os levar.
-- A referencia e adiada porque o fato da ficha se grava antes dos bytes, na mesma transacao.
-- +goose Up
CREATE TABLE pictures (
  id        TEXT PRIMARY KEY,
  mediaType TEXT NOT NULL,
  content   BLOB NOT NULL
);

CREATE TABLE character_pictures (
  characterId INTEGER PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
  pictureId   TEXT NOT NULL REFERENCES pictures(id) DEFERRABLE INITIALLY DEFERRED
);

-- +goose Down
DROP TABLE character_pictures;
DROP TABLE pictures;
