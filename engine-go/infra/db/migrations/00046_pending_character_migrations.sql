-- A MARCA da migracao de dados da ficha (ver "migracao da ficha" no
-- GLOSSARY.md). A migracao que muda linhas da ficha depois do diario termina
-- marcando cada ficha que tocou, e o boot grava a ficha inteira como ela ficou
-- e apaga a marca. Sem a marca, o decisor, que le a ficha refeita da linha do
-- tempo, nao veria o que a migracao mudou nas tabelas.
--
-- Para marcar todas: INSERT OR IGNORE INTO pending_character_migrations
-- (characterId) SELECT id FROM characters;
-- +goose Up
CREATE TABLE pending_character_migrations (
  characterId INTEGER PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE pending_character_migrations;
