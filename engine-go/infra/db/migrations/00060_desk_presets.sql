-- Os presets da mesa do mestre, por CONTA: o arranjo dos modulos e das bordas e barras, com nome. O layout e o JSON que
-- a tela escreve e le (domain/account.DeskLayout). Guardar com o mesmo nome troca o arranjo.
-- +goose Up
CREATE TABLE desk_presets (
  id     INTEGER PRIMARY KEY AUTOINCREMENT,
  userId INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name   TEXT NOT NULL,
  layout TEXT NOT NULL,
  UNIQUE (userId, name)
);

-- +goose Down
DROP TABLE desk_presets;
