-- O parceiro que um personagem passou a outro (p260). A linha mora na ficha de quem passou, e a de quem recebe a le daqui.
-- `allyId` nao aponta para `characters`: apagada a ficha do aliado, uma cascata tiraria a linha daqui e o fato
-- continuaria na linha do tempo de quem passou. O parceiro volta quando for chamado, ou no fim da cena.
-- +goose Up
CREATE TABLE character_partner_loans (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  characterId INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  partner TEXT NOT NULL,
  effectId INTEGER REFERENCES active_effects(id) ON DELETE CASCADE,
  position INTEGER NOT NULL,
  allyId INTEGER NOT NULL,
  allyName TEXT NOT NULL,
  lenderName TEXT NOT NULL,
  scope TEXT NOT NULL,
  lent TEXT NOT NULL
);
CREATE INDEX idx_character_partner_loans_character ON character_partner_loans(characterId);
CREATE INDEX idx_character_partner_loans_ally ON character_partner_loans(allyId);

-- +goose Down
DROP TABLE character_partner_loans;
