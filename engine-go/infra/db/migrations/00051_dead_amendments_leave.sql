-- A EMENDA DE VERBETE, A CONCESSAO E O SILENCIO SAEM: nasceram no motor sem tela nem comando, e nada no app
-- gravava nelas. A regra da mesa, com editor, e a emenda que o mestre escreve; a 00031 ja levou o medalhao de
-- prata para ela. Os fatos antigos da campanha que carregam linhas destas tabelas continuam lendo: o estado
-- refeito guarda linha de qualquer tabela, e ninguem pergunta por estas.
-- +goose Up
DROP TABLE campaign_items;
DROP TABLE campaign_grants;
DROP TABLE campaign_silences;

-- +goose Down
CREATE TABLE campaign_items (
  campaignId INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
  itemId     TEXT NOT NULL,
  adds       TEXT NOT NULL,
  updatedAt  TEXT NOT NULL,
  PRIMARY KEY (campaignId, itemId)
);

CREATE TABLE campaign_grants (
  id          TEXT PRIMARY KEY,
  campaignId  INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
  characterId INTEGER REFERENCES characters(id) ON DELETE CASCADE,
  label       TEXT NOT NULL,
  modifiers   TEXT NOT NULL,
  updatedAt   TEXT NOT NULL
);

CREATE INDEX campaign_grants_by_campaign ON campaign_grants(campaignId);

CREATE TABLE campaign_silences (
  campaignId  INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
  characterId INTEGER REFERENCES characters(id) ON DELETE CASCADE,
  term        TEXT NOT NULL,
  updatedAt   TEXT NOT NULL
);

CREATE INDEX campaign_silences_by_campaign ON campaign_silences(campaignId);
