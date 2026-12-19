-- UMA COPIA DE CADA HEROI POR MESA, e quem garante e o banco: sentar a mesa confere
-- a copia antes da transacao, que so grava (ADR 0014), e o segundo pedido de um
-- clique duplo passaria pela conferencia junto com o primeiro. O indice faz a
-- segunda copia falhar no INSERT, e o `Seat` le a falha como "ja esta na mesa".
--
-- Parcial: o molde (sem campanha) e a ficha que nao veio de molde nao entram.
--
-- Comentario so em ASCII, pela razao do `query.sql`.
-- +goose Up
CREATE UNIQUE INDEX idx_characters_one_copy_per_campaign
  ON characters(campaignId, sourceCharacterId)
  WHERE campaignId IS NOT NULL AND sourceCharacterId IS NOT NULL;

-- +goose Down
DROP INDEX idx_characters_one_copy_per_campaign;
