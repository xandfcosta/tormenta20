-- A ESPERA DA FICHA: cada linha gravada numa tabela da ficha (ver IsSheetTable
-- em infra/db) e copiada para ca por um gatilho, com o antes e o depois, e a
-- transacao do gesto a transforma no fato do heroi antes do commit, esvaziando
-- a espera (ver "O diario" em docs/infra.md).
--
-- Gatilho, e nao o gancho de escrita da conexao: o SQLite grava uma transacao
-- por vez, entao o que esta na espera e sempre da transacao corrente, e a
-- transacao le a espera pelo proprio caderno de consultas, sem saber qual
-- conexao usou.
--
-- `characterId` sem chave estrangeira: a linha de um heroi apagado ainda passa
-- pela espera, e a transacao a descarta. Ele vem vazio quando o item ou o
-- efeito de que a linha pende ja saiu na cascata; quem o acha e a transacao.
--
-- Os gatilhos levam TODA coluna da tabela; a coluna nova pede refaze-los numa
-- migracao nova, e o TestEverySheetTableHasItsTriggers traz o SQL pronto.
-- +goose Up
CREATE TABLE sheet_rows (
  seq         INTEGER PRIMARY KEY AUTOINCREMENT,
  tbl         TEXT    NOT NULL,
  op          TEXT    NOT NULL,
  characterId INTEGER,
  keyJson     TEXT    NOT NULL,
  oldKeyJson  TEXT,
  rowJson     TEXT,
  oldJson     TEXT
);

-- +goose StatementBegin
CREATE TRIGGER active_effects_journal_delete AFTER DELETE ON active_effects BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('active_effects', 'delete', OLD.characterId, json_object('id', OLD.id), json_object('id', OLD.id), NULL, json_object('id', OLD.id, 'characterId', OLD.characterId, 'source', OLD.source, 'catalogId', OLD.catalogId, 'scope', OLD.scope, 'modifiers', OLD.modifiers, 'createdAt', OLD.createdAt));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER active_effects_journal_insert AFTER INSERT ON active_effects BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('active_effects', 'insert', NEW.characterId, json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'characterId', NEW.characterId, 'source', NEW.source, 'catalogId', NEW.catalogId, 'scope', NEW.scope, 'modifiers', NEW.modifiers, 'createdAt', NEW.createdAt), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER active_effects_journal_update AFTER UPDATE ON active_effects BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('active_effects', 'update', NEW.characterId, json_object('id', NEW.id), json_object('id', OLD.id), json_object('id', NEW.id, 'characterId', NEW.characterId, 'source', NEW.source, 'catalogId', NEW.catalogId, 'scope', NEW.scope, 'modifiers', NEW.modifiers, 'createdAt', NEW.createdAt), json_object('id', OLD.id, 'characterId', OLD.characterId, 'source', OLD.source, 'catalogId', OLD.catalogId, 'scope', OLD.scope, 'modifiers', OLD.modifiers, 'createdAt', OLD.createdAt));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_active_conditions_journal_delete AFTER DELETE ON character_active_conditions BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_active_conditions', 'delete', OLD.characterId, json_object('characterId', OLD.characterId, 'conditionId', OLD.conditionId), json_object('characterId', OLD.characterId, 'conditionId', OLD.conditionId), NULL, json_object('characterId', OLD.characterId, 'conditionId', OLD.conditionId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_active_conditions_journal_insert AFTER INSERT ON character_active_conditions BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_active_conditions', 'insert', NEW.characterId, json_object('characterId', NEW.characterId, 'conditionId', NEW.conditionId), NULL, json_object('characterId', NEW.characterId, 'conditionId', NEW.conditionId), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_active_conditions_journal_update AFTER UPDATE ON character_active_conditions BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_active_conditions', 'update', NEW.characterId, json_object('characterId', NEW.characterId, 'conditionId', NEW.conditionId), json_object('characterId', OLD.characterId, 'conditionId', OLD.conditionId), json_object('characterId', NEW.characterId, 'conditionId', NEW.conditionId), json_object('characterId', OLD.characterId, 'conditionId', OLD.conditionId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_conditionals_journal_delete AFTER DELETE ON character_conditionals BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_conditionals', 'delete', OLD.characterId, json_object('characterId', OLD.characterId, 'conditionalId', OLD.conditionalId), json_object('characterId', OLD.characterId, 'conditionalId', OLD.conditionalId), NULL, json_object('characterId', OLD.characterId, 'conditionalId', OLD.conditionalId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_conditionals_journal_insert AFTER INSERT ON character_conditionals BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_conditionals', 'insert', NEW.characterId, json_object('characterId', NEW.characterId, 'conditionalId', NEW.conditionalId), NULL, json_object('characterId', NEW.characterId, 'conditionalId', NEW.conditionalId), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_conditionals_journal_update AFTER UPDATE ON character_conditionals BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_conditionals', 'update', NEW.characterId, json_object('characterId', NEW.characterId, 'conditionalId', NEW.conditionalId), json_object('characterId', OLD.characterId, 'conditionalId', OLD.conditionalId), json_object('characterId', NEW.characterId, 'conditionalId', NEW.conditionalId), json_object('characterId', OLD.characterId, 'conditionalId', OLD.conditionalId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_damage_journal_delete AFTER DELETE ON character_damage BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_damage', 'delete', OLD.characterId, json_object('characterId', OLD.characterId), json_object('characterId', OLD.characterId), NULL, json_object('characterId', OLD.characterId, 'hpDamage', OLD.hpDamage, 'mpSpent', OLD.mpSpent));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_damage_journal_insert AFTER INSERT ON character_damage BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_damage', 'insert', NEW.characterId, json_object('characterId', NEW.characterId), NULL, json_object('characterId', NEW.characterId, 'hpDamage', NEW.hpDamage, 'mpSpent', NEW.mpSpent), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_damage_journal_update AFTER UPDATE ON character_damage BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_damage', 'update', NEW.characterId, json_object('characterId', NEW.characterId), json_object('characterId', OLD.characterId), json_object('characterId', NEW.characterId, 'hpDamage', NEW.hpDamage, 'mpSpent', NEW.mpSpent), json_object('characterId', OLD.characterId, 'hpDamage', OLD.hpDamage, 'mpSpent', OLD.mpSpent));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_expertises_journal_delete AFTER DELETE ON character_expertises BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_expertises', 'delete', OLD.characterId, json_object('id', OLD.id), json_object('id', OLD.id), NULL, json_object('id', OLD.id, 'characterId', OLD.characterId, 'name', OLD.name, 'attribute', OLD.attribute, 'trained', OLD.trained, 'custom', OLD.custom));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_expertises_journal_insert AFTER INSERT ON character_expertises BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_expertises', 'insert', NEW.characterId, json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'characterId', NEW.characterId, 'name', NEW.name, 'attribute', NEW.attribute, 'trained', NEW.trained, 'custom', NEW.custom), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_expertises_journal_update AFTER UPDATE ON character_expertises BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_expertises', 'update', NEW.characterId, json_object('id', NEW.id), json_object('id', OLD.id), json_object('id', NEW.id, 'characterId', NEW.characterId, 'name', NEW.name, 'attribute', NEW.attribute, 'trained', NEW.trained, 'custom', NEW.custom), json_object('id', OLD.id, 'characterId', OLD.characterId, 'name', OLD.name, 'attribute', OLD.attribute, 'trained', OLD.trained, 'custom', OLD.custom));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_granted_powers_journal_delete AFTER DELETE ON character_granted_powers BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_granted_powers', 'delete', OLD.characterId, json_object('id', OLD.id), json_object('id', OLD.id), NULL, json_object('id', OLD.id, 'characterId', OLD.characterId, 'powerId', OLD.powerId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_granted_powers_journal_insert AFTER INSERT ON character_granted_powers BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_granted_powers', 'insert', NEW.characterId, json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'characterId', NEW.characterId, 'powerId', NEW.powerId), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_granted_powers_journal_update AFTER UPDATE ON character_granted_powers BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_granted_powers', 'update', NEW.characterId, json_object('id', NEW.id), json_object('id', OLD.id), json_object('id', NEW.id, 'characterId', NEW.characterId, 'powerId', NEW.powerId), json_object('id', OLD.id, 'characterId', OLD.characterId, 'powerId', OLD.powerId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_choices_journal_delete AFTER DELETE ON character_item_choices BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_choices', 'delete', (SELECT characterId FROM character_items WHERE id = OLD.itemId), json_object('itemId', OLD.itemId), json_object('itemId', OLD.itemId), NULL, json_object('itemId', OLD.itemId, 'choice', OLD.choice));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_choices_journal_insert AFTER INSERT ON character_item_choices BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_choices', 'insert', (SELECT characterId FROM character_items WHERE id = NEW.itemId), json_object('itemId', NEW.itemId), NULL, json_object('itemId', NEW.itemId, 'choice', NEW.choice), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_choices_journal_update AFTER UPDATE ON character_item_choices BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_choices', 'update', (SELECT characterId FROM character_items WHERE id = NEW.itemId), json_object('itemId', NEW.itemId), json_object('itemId', OLD.itemId), json_object('itemId', NEW.itemId, 'choice', NEW.choice), json_object('itemId', OLD.itemId, 'choice', OLD.choice));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_doses_journal_delete AFTER DELETE ON character_item_doses BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_doses', 'delete', (SELECT characterId FROM character_items WHERE id = OLD.itemId), json_object('id', OLD.id), json_object('id', OLD.id), NULL, json_object('id', OLD.id, 'itemId', OLD.itemId, 'catalogId', OLD.catalogId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_doses_journal_insert AFTER INSERT ON character_item_doses BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_doses', 'insert', (SELECT characterId FROM character_items WHERE id = NEW.itemId), json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'itemId', NEW.itemId, 'catalogId', NEW.catalogId), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_doses_journal_update AFTER UPDATE ON character_item_doses BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_doses', 'update', (SELECT characterId FROM character_items WHERE id = NEW.itemId), json_object('id', NEW.id), json_object('id', OLD.id), json_object('id', NEW.id, 'itemId', NEW.itemId, 'catalogId', NEW.catalogId), json_object('id', OLD.id, 'itemId', OLD.itemId, 'catalogId', OLD.catalogId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_enchant_choices_journal_delete AFTER DELETE ON character_item_enchant_choices BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_enchant_choices', 'delete', (SELECT characterId FROM character_items WHERE id = OLD.itemId), json_object('itemId', OLD.itemId, 'enchantId', OLD.enchantId), json_object('itemId', OLD.itemId, 'enchantId', OLD.enchantId), NULL, json_object('itemId', OLD.itemId, 'enchantId', OLD.enchantId, 'choice', OLD.choice));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_enchant_choices_journal_insert AFTER INSERT ON character_item_enchant_choices BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_enchant_choices', 'insert', (SELECT characterId FROM character_items WHERE id = NEW.itemId), json_object('itemId', NEW.itemId, 'enchantId', NEW.enchantId), NULL, json_object('itemId', NEW.itemId, 'enchantId', NEW.enchantId, 'choice', NEW.choice), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_enchant_choices_journal_update AFTER UPDATE ON character_item_enchant_choices BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_enchant_choices', 'update', (SELECT characterId FROM character_items WHERE id = NEW.itemId), json_object('itemId', NEW.itemId, 'enchantId', NEW.enchantId), json_object('itemId', OLD.itemId, 'enchantId', OLD.enchantId), json_object('itemId', NEW.itemId, 'enchantId', NEW.enchantId, 'choice', NEW.choice), json_object('itemId', OLD.itemId, 'enchantId', OLD.enchantId, 'choice', OLD.choice));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_enchants_journal_delete AFTER DELETE ON character_item_enchants BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_enchants', 'delete', (SELECT characterId FROM character_items WHERE id = OLD.itemId), json_object('itemId', OLD.itemId, 'enchantId', OLD.enchantId), json_object('itemId', OLD.itemId, 'enchantId', OLD.enchantId), NULL, json_object('itemId', OLD.itemId, 'enchantId', OLD.enchantId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_enchants_journal_insert AFTER INSERT ON character_item_enchants BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_enchants', 'insert', (SELECT characterId FROM character_items WHERE id = NEW.itemId), json_object('itemId', NEW.itemId, 'enchantId', NEW.enchantId), NULL, json_object('itemId', NEW.itemId, 'enchantId', NEW.enchantId), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_enchants_journal_update AFTER UPDATE ON character_item_enchants BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_enchants', 'update', (SELECT characterId FROM character_items WHERE id = NEW.itemId), json_object('itemId', NEW.itemId, 'enchantId', NEW.enchantId), json_object('itemId', OLD.itemId, 'enchantId', OLD.enchantId), json_object('itemId', NEW.itemId, 'enchantId', NEW.enchantId), json_object('itemId', OLD.itemId, 'enchantId', OLD.enchantId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_improvement_choices_journal_delete AFTER DELETE ON character_item_improvement_choices BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_improvement_choices', 'delete', (SELECT characterId FROM character_items WHERE id = OLD.itemId), json_object('itemId', OLD.itemId, 'improvementId', OLD.improvementId), json_object('itemId', OLD.itemId, 'improvementId', OLD.improvementId), NULL, json_object('itemId', OLD.itemId, 'improvementId', OLD.improvementId, 'choice', OLD.choice));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_improvement_choices_journal_insert AFTER INSERT ON character_item_improvement_choices BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_improvement_choices', 'insert', (SELECT characterId FROM character_items WHERE id = NEW.itemId), json_object('itemId', NEW.itemId, 'improvementId', NEW.improvementId), NULL, json_object('itemId', NEW.itemId, 'improvementId', NEW.improvementId, 'choice', NEW.choice), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_improvement_choices_journal_update AFTER UPDATE ON character_item_improvement_choices BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_improvement_choices', 'update', (SELECT characterId FROM character_items WHERE id = NEW.itemId), json_object('itemId', NEW.itemId, 'improvementId', NEW.improvementId), json_object('itemId', OLD.itemId, 'improvementId', OLD.improvementId), json_object('itemId', NEW.itemId, 'improvementId', NEW.improvementId, 'choice', NEW.choice), json_object('itemId', OLD.itemId, 'improvementId', OLD.improvementId, 'choice', OLD.choice));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_made_by_owner_journal_delete AFTER DELETE ON character_item_made_by_owner BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_made_by_owner', 'delete', (SELECT characterId FROM character_items WHERE id = OLD.itemId), json_object('itemId', OLD.itemId), json_object('itemId', OLD.itemId), NULL, json_object('itemId', OLD.itemId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_made_by_owner_journal_insert AFTER INSERT ON character_item_made_by_owner BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_made_by_owner', 'insert', (SELECT characterId FROM character_items WHERE id = NEW.itemId), json_object('itemId', NEW.itemId), NULL, json_object('itemId', NEW.itemId), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_item_made_by_owner_journal_update AFTER UPDATE ON character_item_made_by_owner BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_item_made_by_owner', 'update', (SELECT characterId FROM character_items WHERE id = NEW.itemId), json_object('itemId', NEW.itemId), json_object('itemId', OLD.itemId), json_object('itemId', NEW.itemId), json_object('itemId', OLD.itemId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_items_journal_delete AFTER DELETE ON character_items BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_items', 'delete', OLD.characterId, json_object('id', OLD.id), json_object('id', OLD.id), NULL, json_object('id', OLD.id, 'characterId', OLD.characterId, 'catalogId', OLD.catalogId, 'name', OLD.name, 'quantity', OLD.quantity, 'slots', OLD.slots, 'equipped', OLD.equipped, 'improvements', OLD.improvements, 'material', OLD.material, 'createdAt', OLD.createdAt));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_items_journal_insert AFTER INSERT ON character_items BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_items', 'insert', NEW.characterId, json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'characterId', NEW.characterId, 'catalogId', NEW.catalogId, 'name', NEW.name, 'quantity', NEW.quantity, 'slots', NEW.slots, 'equipped', NEW.equipped, 'improvements', NEW.improvements, 'material', NEW.material, 'createdAt', NEW.createdAt), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_items_journal_update AFTER UPDATE ON character_items BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_items', 'update', NEW.characterId, json_object('id', NEW.id), json_object('id', OLD.id), json_object('id', NEW.id, 'characterId', NEW.characterId, 'catalogId', NEW.catalogId, 'name', NEW.name, 'quantity', NEW.quantity, 'slots', NEW.slots, 'equipped', NEW.equipped, 'improvements', NEW.improvements, 'material', NEW.material, 'createdAt', NEW.createdAt), json_object('id', OLD.id, 'characterId', OLD.characterId, 'catalogId', OLD.catalogId, 'name', OLD.name, 'quantity', OLD.quantity, 'slots', OLD.slots, 'equipped', OLD.equipped, 'improvements', OLD.improvements, 'material', OLD.material, 'createdAt', OLD.createdAt));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_level_choices_journal_delete AFTER DELETE ON character_level_choices BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_level_choices', 'delete', OLD.characterId, json_object('id', OLD.id), json_object('id', OLD.id), NULL, json_object('id', OLD.id, 'characterId', OLD.characterId, 'level', OLD.level, 'kind', OLD.kind, 'ref', OLD.ref, 'pick', OLD.pick, 'estimated', OLD.estimated));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_level_choices_journal_insert AFTER INSERT ON character_level_choices BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_level_choices', 'insert', NEW.characterId, json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'characterId', NEW.characterId, 'level', NEW.level, 'kind', NEW.kind, 'ref', NEW.ref, 'pick', NEW.pick, 'estimated', NEW.estimated), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_level_choices_journal_update AFTER UPDATE ON character_level_choices BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_level_choices', 'update', NEW.characterId, json_object('id', NEW.id), json_object('id', OLD.id), json_object('id', NEW.id, 'characterId', NEW.characterId, 'level', NEW.level, 'kind', NEW.kind, 'ref', NEW.ref, 'pick', NEW.pick, 'estimated', NEW.estimated), json_object('id', OLD.id, 'characterId', OLD.characterId, 'level', OLD.level, 'kind', OLD.kind, 'ref', OLD.ref, 'pick', OLD.pick, 'estimated', OLD.estimated));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_nonlethal_damage_journal_delete AFTER DELETE ON character_nonlethal_damage BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_nonlethal_damage', 'delete', OLD.characterId, json_object('characterId', OLD.characterId), json_object('characterId', OLD.characterId), NULL, json_object('characterId', OLD.characterId, 'amount', OLD.amount));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_nonlethal_damage_journal_insert AFTER INSERT ON character_nonlethal_damage BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_nonlethal_damage', 'insert', NEW.characterId, json_object('characterId', NEW.characterId), NULL, json_object('characterId', NEW.characterId, 'amount', NEW.amount), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_nonlethal_damage_journal_update AFTER UPDATE ON character_nonlethal_damage BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_nonlethal_damage', 'update', NEW.characterId, json_object('characterId', NEW.characterId), json_object('characterId', OLD.characterId), json_object('characterId', NEW.characterId, 'amount', NEW.amount), json_object('characterId', OLD.characterId, 'amount', OLD.amount));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_oversized_weapons_journal_delete AFTER DELETE ON character_oversized_weapons BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_oversized_weapons', 'delete', (SELECT characterId FROM character_items WHERE id = OLD.itemId), json_object('itemId', OLD.itemId), json_object('itemId', OLD.itemId), NULL, json_object('itemId', OLD.itemId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_oversized_weapons_journal_insert AFTER INSERT ON character_oversized_weapons BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_oversized_weapons', 'insert', (SELECT characterId FROM character_items WHERE id = NEW.itemId), json_object('itemId', NEW.itemId), NULL, json_object('itemId', NEW.itemId), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_oversized_weapons_journal_update AFTER UPDATE ON character_oversized_weapons BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_oversized_weapons', 'update', (SELECT characterId FROM character_items WHERE id = NEW.itemId), json_object('itemId', NEW.itemId), json_object('itemId', OLD.itemId), json_object('itemId', NEW.itemId), json_object('itemId', OLD.itemId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_power_uses_journal_delete AFTER DELETE ON character_power_uses BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_power_uses', 'delete', OLD.characterId, json_object('characterId', OLD.characterId, 'powerId', OLD.powerId, 'scope', OLD.scope), json_object('characterId', OLD.characterId, 'powerId', OLD.powerId, 'scope', OLD.scope), NULL, json_object('characterId', OLD.characterId, 'powerId', OLD.powerId, 'scope', OLD.scope, 'used', OLD.used));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_power_uses_journal_insert AFTER INSERT ON character_power_uses BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_power_uses', 'insert', NEW.characterId, json_object('characterId', NEW.characterId, 'powerId', NEW.powerId, 'scope', NEW.scope), NULL, json_object('characterId', NEW.characterId, 'powerId', NEW.powerId, 'scope', NEW.scope, 'used', NEW.used), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_power_uses_journal_update AFTER UPDATE ON character_power_uses BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_power_uses', 'update', NEW.characterId, json_object('characterId', NEW.characterId, 'powerId', NEW.powerId, 'scope', NEW.scope), json_object('characterId', OLD.characterId, 'powerId', OLD.powerId, 'scope', OLD.scope), json_object('characterId', NEW.characterId, 'powerId', NEW.powerId, 'scope', NEW.scope, 'used', NEW.used), json_object('characterId', OLD.characterId, 'powerId', OLD.powerId, 'scope', OLD.scope, 'used', OLD.used));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_races_journal_delete AFTER DELETE ON character_races BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_races', 'delete', OLD.characterId, json_object('id', OLD.id), json_object('id', OLD.id), NULL, json_object('id', OLD.id, 'characterId', OLD.characterId, 'race', OLD.race));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_races_journal_insert AFTER INSERT ON character_races BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_races', 'insert', NEW.characterId, json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'characterId', NEW.characterId, 'race', NEW.race), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_races_journal_update AFTER UPDATE ON character_races BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_races', 'update', NEW.characterId, json_object('id', NEW.id), json_object('id', OLD.id), json_object('id', NEW.id, 'characterId', NEW.characterId, 'race', NEW.race), json_object('id', OLD.id, 'characterId', OLD.characterId, 'race', OLD.race));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_riding_journal_delete AFTER DELETE ON character_riding BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_riding', 'delete', OLD.characterId, json_object('characterId', OLD.characterId), json_object('characterId', OLD.characterId), NULL, json_object('characterId', OLD.characterId, 'partner', OLD.partner, 'presenceEffectId', OLD.presenceEffectId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_riding_journal_insert AFTER INSERT ON character_riding BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_riding', 'insert', NEW.characterId, json_object('characterId', NEW.characterId), NULL, json_object('characterId', NEW.characterId, 'partner', NEW.partner, 'presenceEffectId', NEW.presenceEffectId), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_riding_journal_update AFTER UPDATE ON character_riding BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_riding', 'update', NEW.characterId, json_object('characterId', NEW.characterId), json_object('characterId', OLD.characterId), json_object('characterId', NEW.characterId, 'partner', NEW.partner, 'presenceEffectId', NEW.presenceEffectId), json_object('characterId', OLD.characterId, 'partner', OLD.partner, 'presenceEffectId', OLD.presenceEffectId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_spells_journal_delete AFTER DELETE ON character_spells BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_spells', 'delete', OLD.characterId, json_object('id', OLD.id), json_object('id', OLD.id), NULL, json_object('id', OLD.id, 'characterId', OLD.characterId, 'catalogSpellId', OLD.catalogSpellId, 'prepared', OLD.prepared, 'learnedAt', OLD.learnedAt));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_spells_journal_insert AFTER INSERT ON character_spells BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_spells', 'insert', NEW.characterId, json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'characterId', NEW.characterId, 'catalogSpellId', NEW.catalogSpellId, 'prepared', NEW.prepared, 'learnedAt', NEW.learnedAt), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_spells_journal_update AFTER UPDATE ON character_spells BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_spells', 'update', NEW.characterId, json_object('id', NEW.id), json_object('id', OLD.id), json_object('id', NEW.id, 'characterId', NEW.characterId, 'catalogSpellId', NEW.catalogSpellId, 'prepared', NEW.prepared, 'learnedAt', NEW.learnedAt), json_object('id', OLD.id, 'characterId', OLD.characterId, 'catalogSpellId', OLD.catalogSpellId, 'prepared', OLD.prepared, 'learnedAt', OLD.learnedAt));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_stances_journal_delete AFTER DELETE ON character_stances BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_stances', 'delete', OLD.characterId, json_object('characterId', OLD.characterId, 'flag', OLD.flag), json_object('characterId', OLD.characterId, 'flag', OLD.flag), NULL, json_object('characterId', OLD.characterId, 'flag', OLD.flag, 'steps', OLD.steps, 'pmPaid', OLD.pmPaid));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_stances_journal_insert AFTER INSERT ON character_stances BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_stances', 'insert', NEW.characterId, json_object('characterId', NEW.characterId, 'flag', NEW.flag), NULL, json_object('characterId', NEW.characterId, 'flag', NEW.flag, 'steps', NEW.steps, 'pmPaid', NEW.pmPaid), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_stances_journal_update AFTER UPDATE ON character_stances BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_stances', 'update', NEW.characterId, json_object('characterId', NEW.characterId, 'flag', NEW.flag), json_object('characterId', OLD.characterId, 'flag', OLD.flag), json_object('characterId', NEW.characterId, 'flag', NEW.flag, 'steps', NEW.steps, 'pmPaid', NEW.pmPaid), json_object('characterId', OLD.characterId, 'flag', OLD.flag, 'steps', OLD.steps, 'pmPaid', OLD.pmPaid));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_wild_shape_journal_delete AFTER DELETE ON character_wild_shape BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_wild_shape', 'delete', OLD.characterId, json_object('characterId', OLD.characterId), json_object('characterId', OLD.characterId), NULL, json_object('characterId', OLD.characterId, 'form', OLD.form, 'tier', OLD.tier, 'damageType', OLD.damageType, 'movement', OLD.movement, 'pmPaid', OLD.pmPaid));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_wild_shape_journal_insert AFTER INSERT ON character_wild_shape BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_wild_shape', 'insert', NEW.characterId, json_object('characterId', NEW.characterId), NULL, json_object('characterId', NEW.characterId, 'form', NEW.form, 'tier', NEW.tier, 'damageType', NEW.damageType, 'movement', NEW.movement, 'pmPaid', NEW.pmPaid), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_wild_shape_journal_update AFTER UPDATE ON character_wild_shape BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_wild_shape', 'update', NEW.characterId, json_object('characterId', NEW.characterId), json_object('characterId', OLD.characterId), json_object('characterId', NEW.characterId, 'form', NEW.form, 'tier', NEW.tier, 'damageType', NEW.damageType, 'movement', NEW.movement, 'pmPaid', NEW.pmPaid), json_object('characterId', OLD.characterId, 'form', OLD.form, 'tier', OLD.tier, 'damageType', OLD.damageType, 'movement', OLD.movement, 'pmPaid', OLD.pmPaid));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_wild_shape_primal_journal_delete AFTER DELETE ON character_wild_shape_primal BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_wild_shape_primal', 'delete', OLD.characterId, json_object('characterId', OLD.characterId), json_object('characterId', OLD.characterId), NULL, json_object('characterId', OLD.characterId, 'secondForm', OLD.secondForm, 'weaponFrom', OLD.weaponFrom, 'sizeFrom', OLD.sizeFrom));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_wild_shape_primal_journal_insert AFTER INSERT ON character_wild_shape_primal BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_wild_shape_primal', 'insert', NEW.characterId, json_object('characterId', NEW.characterId), NULL, json_object('characterId', NEW.characterId, 'secondForm', NEW.secondForm, 'weaponFrom', NEW.weaponFrom, 'sizeFrom', NEW.sizeFrom), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER character_wild_shape_primal_journal_update AFTER UPDATE ON character_wild_shape_primal BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('character_wild_shape_primal', 'update', NEW.characterId, json_object('characterId', NEW.characterId), json_object('characterId', OLD.characterId), json_object('characterId', NEW.characterId, 'secondForm', NEW.secondForm, 'weaponFrom', NEW.weaponFrom, 'sizeFrom', NEW.sizeFrom), json_object('characterId', OLD.characterId, 'secondForm', OLD.secondForm, 'weaponFrom', OLD.weaponFrom, 'sizeFrom', OLD.sizeFrom));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER characters_journal_delete AFTER DELETE ON characters BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('characters', 'delete', OLD.id, json_object('id', OLD.id), json_object('id', OLD.id), NULL, json_object('id', OLD.id, 'ownerId', OLD.ownerId, 'name', OLD.name, 'origin', OLD.origin, 'god', OLD.god, 'tibar', OLD.tibar, 'level', OLD.level, 'strength', OLD.strength, 'dexterity', OLD.dexterity, 'constitution', OLD.constitution, 'intelligence', OLD.intelligence, 'wisdom', OLD.wisdom, 'charisma', OLD.charisma, 'size', OLD.size, 'displacement', OLD.displacement, 'proficiencies', OLD.proficiencies, 'raceAbilityChoices', OLD.raceAbilityChoices, 'raceAttributeChoices', OLD.raceAttributeChoices, 'secondaryRaceChoices', OLD.secondaryRaceChoices, 'originChoices', OLD.originChoices, 'classChoices', OLD.classChoices, 'createdAt', OLD.createdAt, 'updatedAt', OLD.updatedAt, 'sourceCharacterId', OLD.sourceCharacterId, 'campaignId', OLD.campaignId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER characters_journal_insert AFTER INSERT ON characters BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('characters', 'insert', NEW.id, json_object('id', NEW.id), NULL, json_object('id', NEW.id, 'ownerId', NEW.ownerId, 'name', NEW.name, 'origin', NEW.origin, 'god', NEW.god, 'tibar', NEW.tibar, 'level', NEW.level, 'strength', NEW.strength, 'dexterity', NEW.dexterity, 'constitution', NEW.constitution, 'intelligence', NEW.intelligence, 'wisdom', NEW.wisdom, 'charisma', NEW.charisma, 'size', NEW.size, 'displacement', NEW.displacement, 'proficiencies', NEW.proficiencies, 'raceAbilityChoices', NEW.raceAbilityChoices, 'raceAttributeChoices', NEW.raceAttributeChoices, 'secondaryRaceChoices', NEW.secondaryRaceChoices, 'originChoices', NEW.originChoices, 'classChoices', NEW.classChoices, 'createdAt', NEW.createdAt, 'updatedAt', NEW.updatedAt, 'sourceCharacterId', NEW.sourceCharacterId, 'campaignId', NEW.campaignId), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER characters_journal_update AFTER UPDATE ON characters BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('characters', 'update', NEW.id, json_object('id', NEW.id), json_object('id', OLD.id), json_object('id', NEW.id, 'ownerId', NEW.ownerId, 'name', NEW.name, 'origin', NEW.origin, 'god', NEW.god, 'tibar', NEW.tibar, 'level', NEW.level, 'strength', NEW.strength, 'dexterity', NEW.dexterity, 'constitution', NEW.constitution, 'intelligence', NEW.intelligence, 'wisdom', NEW.wisdom, 'charisma', NEW.charisma, 'size', NEW.size, 'displacement', NEW.displacement, 'proficiencies', NEW.proficiencies, 'raceAbilityChoices', NEW.raceAbilityChoices, 'raceAttributeChoices', NEW.raceAttributeChoices, 'secondaryRaceChoices', NEW.secondaryRaceChoices, 'originChoices', NEW.originChoices, 'classChoices', NEW.classChoices, 'createdAt', NEW.createdAt, 'updatedAt', NEW.updatedAt, 'sourceCharacterId', NEW.sourceCharacterId, 'campaignId', NEW.campaignId), json_object('id', OLD.id, 'ownerId', OLD.ownerId, 'name', OLD.name, 'origin', OLD.origin, 'god', OLD.god, 'tibar', OLD.tibar, 'level', OLD.level, 'strength', OLD.strength, 'dexterity', OLD.dexterity, 'constitution', OLD.constitution, 'intelligence', OLD.intelligence, 'wisdom', OLD.wisdom, 'charisma', OLD.charisma, 'size', OLD.size, 'displacement', OLD.displacement, 'proficiencies', OLD.proficiencies, 'raceAbilityChoices', OLD.raceAbilityChoices, 'raceAttributeChoices', OLD.raceAttributeChoices, 'secondaryRaceChoices', OLD.secondaryRaceChoices, 'originChoices', OLD.originChoices, 'classChoices', OLD.classChoices, 'createdAt', OLD.createdAt, 'updatedAt', OLD.updatedAt, 'sourceCharacterId', OLD.sourceCharacterId, 'campaignId', OLD.campaignId));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER effect_cast_augments_journal_delete AFTER DELETE ON effect_cast_augments BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('effect_cast_augments', 'delete', (SELECT characterId FROM active_effects WHERE id = OLD.effectId), json_object('effectId', OLD.effectId), json_object('effectId', OLD.effectId), NULL, json_object('effectId', OLD.effectId, 'augments', OLD.augments));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER effect_cast_augments_journal_insert AFTER INSERT ON effect_cast_augments BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('effect_cast_augments', 'insert', (SELECT characterId FROM active_effects WHERE id = NEW.effectId), json_object('effectId', NEW.effectId), NULL, json_object('effectId', NEW.effectId, 'augments', NEW.augments), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER effect_cast_augments_journal_update AFTER UPDATE ON effect_cast_augments BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('effect_cast_augments', 'update', (SELECT characterId FROM active_effects WHERE id = NEW.effectId), json_object('effectId', NEW.effectId), json_object('effectId', OLD.effectId), json_object('effectId', NEW.effectId, 'augments', NEW.augments), json_object('effectId', OLD.effectId, 'augments', OLD.augments));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER effect_charges_journal_delete AFTER DELETE ON effect_charges BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('effect_charges', 'delete', (SELECT characterId FROM active_effects WHERE id = OLD.effectId), json_object('effectId', OLD.effectId), json_object('effectId', OLD.effectId), NULL, json_object('effectId', OLD.effectId, 'remaining', OLD.remaining));
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER effect_charges_journal_insert AFTER INSERT ON effect_charges BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('effect_charges', 'insert', (SELECT characterId FROM active_effects WHERE id = NEW.effectId), json_object('effectId', NEW.effectId), NULL, json_object('effectId', NEW.effectId, 'remaining', NEW.remaining), NULL);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER effect_charges_journal_update AFTER UPDATE ON effect_charges BEGIN
  INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) VALUES ('effect_charges', 'update', (SELECT characterId FROM active_effects WHERE id = NEW.effectId), json_object('effectId', NEW.effectId), json_object('effectId', OLD.effectId), json_object('effectId', NEW.effectId, 'remaining', NEW.remaining), json_object('effectId', OLD.effectId, 'remaining', OLD.remaining));
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER active_effects_journal_delete;
DROP TRIGGER active_effects_journal_insert;
DROP TRIGGER active_effects_journal_update;
DROP TRIGGER character_active_conditions_journal_delete;
DROP TRIGGER character_active_conditions_journal_insert;
DROP TRIGGER character_active_conditions_journal_update;
DROP TRIGGER character_conditionals_journal_delete;
DROP TRIGGER character_conditionals_journal_insert;
DROP TRIGGER character_conditionals_journal_update;
DROP TRIGGER character_damage_journal_delete;
DROP TRIGGER character_damage_journal_insert;
DROP TRIGGER character_damage_journal_update;
DROP TRIGGER character_expertises_journal_delete;
DROP TRIGGER character_expertises_journal_insert;
DROP TRIGGER character_expertises_journal_update;
DROP TRIGGER character_granted_powers_journal_delete;
DROP TRIGGER character_granted_powers_journal_insert;
DROP TRIGGER character_granted_powers_journal_update;
DROP TRIGGER character_item_choices_journal_delete;
DROP TRIGGER character_item_choices_journal_insert;
DROP TRIGGER character_item_choices_journal_update;
DROP TRIGGER character_item_doses_journal_delete;
DROP TRIGGER character_item_doses_journal_insert;
DROP TRIGGER character_item_doses_journal_update;
DROP TRIGGER character_item_enchant_choices_journal_delete;
DROP TRIGGER character_item_enchant_choices_journal_insert;
DROP TRIGGER character_item_enchant_choices_journal_update;
DROP TRIGGER character_item_enchants_journal_delete;
DROP TRIGGER character_item_enchants_journal_insert;
DROP TRIGGER character_item_enchants_journal_update;
DROP TRIGGER character_item_improvement_choices_journal_delete;
DROP TRIGGER character_item_improvement_choices_journal_insert;
DROP TRIGGER character_item_improvement_choices_journal_update;
DROP TRIGGER character_item_made_by_owner_journal_delete;
DROP TRIGGER character_item_made_by_owner_journal_insert;
DROP TRIGGER character_item_made_by_owner_journal_update;
DROP TRIGGER character_items_journal_delete;
DROP TRIGGER character_items_journal_insert;
DROP TRIGGER character_items_journal_update;
DROP TRIGGER character_level_choices_journal_delete;
DROP TRIGGER character_level_choices_journal_insert;
DROP TRIGGER character_level_choices_journal_update;
DROP TRIGGER character_nonlethal_damage_journal_delete;
DROP TRIGGER character_nonlethal_damage_journal_insert;
DROP TRIGGER character_nonlethal_damage_journal_update;
DROP TRIGGER character_oversized_weapons_journal_delete;
DROP TRIGGER character_oversized_weapons_journal_insert;
DROP TRIGGER character_oversized_weapons_journal_update;
DROP TRIGGER character_power_uses_journal_delete;
DROP TRIGGER character_power_uses_journal_insert;
DROP TRIGGER character_power_uses_journal_update;
DROP TRIGGER character_races_journal_delete;
DROP TRIGGER character_races_journal_insert;
DROP TRIGGER character_races_journal_update;
DROP TRIGGER character_riding_journal_delete;
DROP TRIGGER character_riding_journal_insert;
DROP TRIGGER character_riding_journal_update;
DROP TRIGGER character_spells_journal_delete;
DROP TRIGGER character_spells_journal_insert;
DROP TRIGGER character_spells_journal_update;
DROP TRIGGER character_stances_journal_delete;
DROP TRIGGER character_stances_journal_insert;
DROP TRIGGER character_stances_journal_update;
DROP TRIGGER character_wild_shape_journal_delete;
DROP TRIGGER character_wild_shape_journal_insert;
DROP TRIGGER character_wild_shape_journal_update;
DROP TRIGGER character_wild_shape_primal_journal_delete;
DROP TRIGGER character_wild_shape_primal_journal_insert;
DROP TRIGGER character_wild_shape_primal_journal_update;
DROP TRIGGER characters_journal_delete;
DROP TRIGGER characters_journal_insert;
DROP TRIGGER characters_journal_update;
DROP TRIGGER effect_cast_augments_journal_delete;
DROP TRIGGER effect_cast_augments_journal_insert;
DROP TRIGGER effect_cast_augments_journal_update;
DROP TRIGGER effect_charges_journal_delete;
DROP TRIGGER effect_charges_journal_insert;
DROP TRIGGER effect_charges_journal_update;
DROP TABLE sheet_rows;
