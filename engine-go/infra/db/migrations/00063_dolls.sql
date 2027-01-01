-- O BONECO: a imagem que aparece na peca em pe, sem borda. A altura e a posicao na faixa do tamanho, de 0 a 1.
-- A imagem da peca do personagem e so dele, e sem altura ela tem borda. A da conta do mestre ja existe, e a linha em
-- account_dolls e o que a poe em pe: sem linha, ela tem borda.
-- +goose Up
CREATE TABLE character_piece_pictures (
  characterId INTEGER PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
  pictureId   TEXT NOT NULL REFERENCES pictures(id) DEFERRABLE INITIALLY DEFERRED,
  height      REAL
);

CREATE TABLE account_dolls (
  userId    INTEGER NOT NULL,
  pictureId TEXT NOT NULL,
  height    REAL NOT NULL,
  PRIMARY KEY (userId, pictureId),
  FOREIGN KEY (userId, pictureId) REFERENCES account_pictures(userId, pictureId) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE account_dolls;
DROP TABLE character_piece_pictures;
