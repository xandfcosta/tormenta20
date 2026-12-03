-- A MONTARIA em que o personagem esta (p261).
--
-- Uma linha por personagem, e so enquanto ele esta montado: desmontar apaga a
-- linha. TABELA e nao coluna em `characters` pela armadilha do guia: o sqlc nao
-- enxerga `ALTER TABLE ADD COLUMN` de um arquivo de migracao novo. E estado de
-- MESA, como a Forma Selvagem: o rascunho nao o guarda.
--
-- `partner` e a chave do parceiro no motor (`engine.Partner.Key`): o poder que
-- o da e a especie. Se a ficha perder o parceiro, a linha fica e o motor a
-- ignora, porque nenhum parceiro tem mais aquela chave.
-- +goose Up
CREATE TABLE character_mount (
  characterId INTEGER PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
  partner     TEXT    NOT NULL
);

-- +goose Down
DROP TABLE character_mount;
