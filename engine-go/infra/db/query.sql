-- Comments here are ASCII-ONLY on purpose: sqlc measures the query with byte
-- offsets and rune-counted comments, so one accented letter above a query
-- silently truncates the generated SQL by one character (ALE-120 lost the
-- "ULL" of an `IS NULL`, which still compiled).
--
-- Queries compiled by sqlc into db/sqlcgen. One camelCase column set means the
-- generated json tags already match the wire contract (catalogSpellId).
-- Grouped by domain; grows per Fase B slice.

-- users / auth (B.2)

-- The account that ENTERS: the deleted one keeps its row (and its email taken),
-- and stops here. The admin screen and the restore read every account.
-- name: ActiveUserByEmail :one
SELECT u.* FROM users u
WHERE u.email = ? AND NOT EXISTS (SELECT 1 FROM deleted_accounts d WHERE d.userId = u.id) LIMIT 1;

-- name: ActiveUserByID :one
SELECT u.* FROM users u
WHERE u.id = ? AND NOT EXISTS (SELECT 1 FROM deleted_accounts d WHERE d.userId = u.id) LIMIT 1;

-- The row existing is the mark; marking twice changes nothing.
-- name: MarkAccountDeleted :execrows
INSERT INTO deleted_accounts (userId, deletedBy, deletedAt) VALUES (?, ?, ?)
ON CONFLICT (userId) DO NOTHING;

-- name: RestoreAccount :execrows
DELETE FROM deleted_accounts WHERE userId = ?;

-- name: DeskPresetsOf :many
SELECT * FROM desk_presets WHERE userId = ? ORDER BY id;

-- No row comes back when the account already uses the name.
-- name: InsertDeskPreset :one
INSERT INTO desk_presets (userId, name, layout) VALUES (?, ?, ?)
ON CONFLICT (userId, name) DO NOTHING
RETURNING id;

-- name: UpsertDeskPreset :one
INSERT INTO desk_presets (userId, name, layout) VALUES (?, ?, ?)
ON CONFLICT (userId, name) DO UPDATE SET layout = excluded.layout
RETURNING id;

-- name: DeleteDeskPresetOf :execrows
DELETE FROM desk_presets WHERE id = ? AND userId = ?;

-- name: CreateUser :one
INSERT INTO users (email, name, passwordHash, createdAt, updatedAt)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- characters read model (B.3)

-- name: ListCharactersByOwner :many
-- Os rascunhos: a copia de campanha (sourceCharacterId preenchido) vem pela ListCampaignCopiesOfOwner,
-- como uma linha do cartao do rascunho dela (ALE-33, ALE-607).
SELECT * FROM characters
WHERE ownerId = ? AND sourceCharacterId IS NULL
ORDER BY updatedAt DESC;

-- name: GetCharacter :one
SELECT * FROM characters WHERE id = ? LIMIT 1;

-- name: GetCharacterOwner :one
SELECT ownerId FROM characters WHERE id = ? LIMIT 1;

-- name: ListExpertisesByCharacter :many
SELECT id, name, attribute, trained, custom FROM character_expertises WHERE characterId = ? ORDER BY name ASC;

-- name: ListItemsByCharacter :many
SELECT id, catalogId, name, quantity, slots, equipped, improvements, material
FROM character_items WHERE characterId = ? ORDER BY id ASC;

-- name: ListActiveEffectsByCharacter :many
SELECT id, source, catalogId, scope, modifiers, createdAt
FROM active_effects WHERE characterId = ? ORDER BY id ASC;

-- name: ListActiveEffectsByCharacters :many
-- A fila da Mesa redesenha a cada tique do stream, e uma leitura por
-- combatente seria N consultas por quadro. Mesma forma do ListCharacterMaxes.
SELECT id, characterId, source, catalogId, scope, modifiers, createdAt
FROM active_effects WHERE characterId IN (sqlc.slice('ids')) ORDER BY id ASC;

-- name: ListSpellsByCharacter :many
SELECT id, catalogSpellId, prepared, learnedAt
FROM character_spells WHERE characterId = ? ORDER BY learnedAt ASC;

-- character mutations (B.3)

-- name: CreateItem :one
INSERT INTO character_items (characterId, catalogId, name, quantity, slots, equipped, improvements, material, createdAt)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, catalogId, name, quantity, slots, equipped, improvements, material;

-- name: GetItem :one
SELECT id, characterId, catalogId, name, quantity, slots, equipped, improvements, material
FROM character_items WHERE id = ? LIMIT 1;

-- name: CreateActiveEffect :one
INSERT INTO active_effects (characterId, catalogId, scope, modifiers, createdAt)
VALUES (?, ?, ?, ?, ?)
RETURNING id, catalogId, scope, modifiers, createdAt;

-- name: DamageOfCharacters :many
-- Ausencia de linha quer dizer INTACTO: so quem apanhou tem registro. Parte da ficha, e nao do dano, para a parcela
-- nao letal nao depender da linha do total.
SELECT c.id AS characterId, COALESCE(d.hpDamage, 0) AS hpDamage, COALESCE(d.mpSpent, 0) AS mpSpent,
  COALESCE(n.amount, 0) AS nonLethal
FROM characters c
LEFT JOIN character_damage d ON d.characterId = c.id
LEFT JOIN character_nonlethal_damage n ON n.characterId = c.id
WHERE c.id IN (sqlc.slice('ids'));

-- name: ListCharactersByIDs :many
SELECT * FROM characters WHERE id IN (sqlc.slice('ids'));

-- name: ListRacesByCharacters :many
-- The batch reads below feed the derived pools of a whole party at once, with
-- ListActiveEffectsByCharacters above: races, classes, items and effects are
-- what the vital context reads, because anything that moves Constitution moves
-- PV. See sheetsForPools.
SELECT id, characterId, race FROM character_races
WHERE characterId IN (sqlc.slice('ids')) ORDER BY id ASC;

-- name: ListItemsByCharacters :many
SELECT characterId, id, catalogId, name, quantity, slots, equipped, improvements, material, createdAt
FROM character_items WHERE characterId IN (sqlc.slice('ids')) ORDER BY id ASC;

-- name: UpsertActiveEffect :one
INSERT INTO active_effects (characterId, source, catalogId, scope, modifiers, createdAt)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (characterId, catalogId, scope) DO UPDATE SET modifiers = excluded.modifiers, source = excluded.source
RETURNING id, catalogId, scope, modifiers, createdAt;

-- name: SaveEffectCastAugments :exec
-- The augments chosen when casting the spell whose row this is (see the 00038 migration);
-- the row marks the cast of this sheet, and casting again replaces them.
INSERT INTO effect_cast_augments (effectId, augments) VALUES (?, ?)
ON CONFLICT (effectId) DO UPDATE SET augments = excluded.augments;

-- name: ListEffectCastAugmentsByCharacter :many
SELECT c.effectId, c.augments FROM effect_cast_augments c
JOIN active_effects e ON e.id = c.effectId
WHERE e.characterId = ? ORDER BY c.effectId ASC;

-- name: ListEffectCastCatalystsByCharacter :many
SELECT c.effectId, c.catalogId FROM effect_cast_catalysts c
JOIN active_effects e ON e.id = c.effectId
WHERE e.characterId = ? ORDER BY c.effectId ASC;

-- name: ListEffectChargesByCharacter :many
SELECT c.effectId, c.remaining FROM effect_charges c
JOIN active_effects e ON e.id = c.effectId
WHERE e.characterId = ? ORDER BY c.effectId ASC;

-- name: ListEffectPartnersByCharacter :many
SELECT p.effectId, p.position, p.type, p.tier, p.sizeSteps, p.maxPmPenalty, p.secondType, p.variety, p.withAlly, p.raises
FROM effect_partners p
JOIN active_effects e ON e.id = p.effectId
WHERE e.characterId = ? ORDER BY p.effectId ASC, p.position ASC;

-- name: CreateSpell :one
INSERT INTO character_spells (characterId, catalogSpellId, prepared, learnedAt)
VALUES (?, ?, ?, ?)
RETURNING id, characterId, catalogSpellId, prepared, learnedAt;

-- name: ListCharacterActiveConditions :many
SELECT conditionId FROM character_active_conditions
WHERE characterId = ? ORDER BY conditionId;

-- name: ListActiveConditionsByCharacters :many
-- The batch read of the conditions: the downed word on the table queue reads
-- every sheet in it at once. The batch pools do not read it, because no
-- condition moves an attribute, the PV or the PM.
SELECT characterId, conditionId FROM character_active_conditions
WHERE characterId IN (sqlc.slice('ids')) ORDER BY characterId, conditionId;

-- name: CreateExpertise :one
INSERT INTO character_expertises (characterId, name, attribute, trained, custom)
VALUES (?, ?, ?, ?, ?)
RETURNING name, attribute, trained, custom;

-- name: TouchCharacter :exec
-- Stamps updatedAt and nothing else, because updatedAt IS the sheet version:
-- the embedded sheet and the table stream both serve it as such, and a damage
-- write that does not bump it leaves the player's sheet showing yesterday's PV.
-- It used to ride along on the vital columns' UPDATE; those columns left in
-- 00015 and the stamp had to stay (ALE-355).
UPDATE characters SET updatedAt = sqlc.arg('updatedAt') WHERE id = sqlc.arg('id');

-- name: SetProficiencies :exec
UPDATE characters SET proficiencies = sqlc.arg('proficiencies'), updatedAt = sqlc.arg('updatedAt')
WHERE id = sqlc.arg('id');

-- name: CreateCharacter :one
INSERT INTO characters (
  ownerId, name, origin, god, tibar, level,
  strength, dexterity, constitution, intelligence, wisdom, charisma, size, displacement,
  proficiencies, raceAttributeChoices, secondaryRaceChoices, originChoices,
  classChoices, createdAt, updatedAt
) VALUES (
  sqlc.arg('ownerId'), sqlc.arg('name'), sqlc.arg('origin'), sqlc.arg('god'),
  sqlc.arg('tibar'), sqlc.arg('level'),
  sqlc.arg('strength'), sqlc.arg('dexterity'), sqlc.arg('constitution'),
  sqlc.arg('intelligence'), sqlc.arg('wisdom'), sqlc.arg('charisma'), sqlc.arg('size'),
  sqlc.arg('displacement'), sqlc.arg('proficiencies'), sqlc.arg('raceAttributeChoices'),
  sqlc.arg('secondaryRaceChoices'), sqlc.arg('originChoices'),
  sqlc.arg('classChoices'), sqlc.arg('createdAt'), sqlc.arg('updatedAt')
)
RETURNING id;

-- name: CreateRace :exec
INSERT INTO character_races (characterId, race) VALUES (?, ?);

-- The GRANTED POWERS of the devotee (p127, p132-136), by catalog id, in the
-- order they were chosen. The only writer is sheet.SaveGrantedPowers, which
-- clears and rewrites the set.

-- name: ListCharacterGrantedPowers :many
SELECT powerId FROM character_granted_powers WHERE characterId = ? ORDER BY id;

-- name: AddCharacterGrantedPower :exec
INSERT OR IGNORE INTO character_granted_powers (characterId, powerId) VALUES (?, ?);

-- name: ListGrantedPowersByCharacters :many
-- The batch read: the party pools need them, because a granted power can move
-- the PM (Bencao do Mana).
SELECT id, characterId, powerId FROM character_granted_powers
WHERE characterId IN (sqlc.slice('ids')) ORDER BY characterId, id;

-- name: ListLevelChoicesByCharacter :many
SELECT * FROM character_level_choices WHERE characterId = ? ORDER BY id ASC;

-- name: ListLevelChoicesByCharacters :many
SELECT * FROM character_level_choices WHERE characterId IN (sqlc.slice('ids')) ORDER BY id ASC;

-- name: ListCharacterIDsWithoutTimeline :many
SELECT id FROM characters
WHERE id NOT IN (SELECT characterId FROM facts WHERE characterId IS NOT NULL)
ORDER BY id ASC;

-- name: ListCampaignIDsWithoutTimeline :many
SELECT id FROM campaigns
WHERE id NOT IN (SELECT campaignId FROM facts WHERE campaignId IS NOT NULL)
ORDER BY id ASC;

-- name: ListSessionIDsWithoutTimeline :many
SELECT id FROM sessions
WHERE id NOT IN (SELECT sessionId FROM facts WHERE timeline = 'session/' || sessions.id AND sessionId IS NOT NULL)
ORDER BY id ASC;

-- name: ListSessionIDs :many
SELECT id FROM sessions ORDER BY id ASC;

-- name: ListPendingCharacterMigrations :many
SELECT characterId FROM pending_character_migrations ORDER BY characterId ASC;

-- name: DeletePendingCharacterMigration :exec
DELETE FROM pending_character_migrations WHERE characterId = ?;

-- name: ListCharacterIDs :many
SELECT id FROM characters ORDER BY id ASC;

-- name: AddClassLevel :exec
INSERT INTO character_level_choices (characterId, kind, ref) VALUES (?, 'class', ?);

-- name: GetActiveEffect :one
SELECT id, characterId, catalogId, scope, modifiers, createdAt
FROM active_effects WHERE id = ? LIMIT 1;

-- campaigns / users (B.4)

-- name: ListCampaignsForUser :many
SELECT * FROM campaigns c
WHERE c.ownerId = sqlc.arg('userId')
   OR c.id IN (
     SELECT m.campaignId FROM campaign_members m
     JOIN characters ch ON ch.id = m.characterId WHERE ch.ownerId = sqlc.arg('userId')
   )
ORDER BY c.updatedAt DESC;

-- name: GetCampaign :one
SELECT * FROM campaigns WHERE id = ? LIMIT 1;

-- O assento do admin pela campanha refeita: os personagens sentados vem dela, e
-- esta consulta so diz se algum deles e da pessoa.
-- name: OwnsAnyCharacter :one
SELECT EXISTS (
  SELECT 1 FROM characters WHERE ownerId = @owner_id AND id IN (sqlc.slice('character_ids'))
) AS owns;

-- name: IsCampaignMember :one
SELECT EXISTS (
  SELECT 1 FROM campaign_members m JOIN characters ch ON ch.id = m.characterId
  WHERE m.campaignId = ? AND ch.ownerId = ?
) AS isMember;

-- name: CreateCampaign :one
INSERT INTO campaigns (ownerId, name, description, createdAt, updatedAt)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: DeleteCampaign :exec
DELETE FROM campaigns WHERE id = ?;

-- name: SetInviteToken :one
UPDATE campaigns SET inviteToken = sqlc.arg('inviteToken'), updatedAt = sqlc.arg('updatedAt')
WHERE id = sqlc.arg('id')
RETURNING id, inviteToken;

-- name: GetCampaignByToken :one
SELECT id, name FROM campaigns WHERE inviteToken = ? LIMIT 1;

-- name: CallerCharacterInCampaign :one
SELECT ch.id, ch.name, ch.level, COALESCE(cp.pictureId, '') AS picture FROM campaign_members m
JOIN characters ch ON ch.id = m.characterId
LEFT JOIN character_pictures cp ON cp.characterId = ch.id
WHERE m.campaignId = ? AND ch.ownerId = ? LIMIT 1;

-- name: ListUsersByIDs :many
SELECT id, email, name, createdAt FROM users WHERE id IN (sqlc.slice('ids')) ORDER BY createdAt DESC;

-- campaign members (B.4)

-- name: ListMembers :many
-- O ownerId do PERSONAGEM entra na ALE-287, e ele substitui a coluna `role`.
-- Quem mestra e o DONO da campanha, e essa e a mesma verdade que o `roleIn`
-- usa para autorizar -- ver a razao no `one_view.go`.
-- O nome do JOGADOR entra na ALE-526: a linha do grupo diz de quem e o heroi.
SELECT m.id, m.campaignId, m.characterId, m.addedAt,
       ch.ownerId AS charOwnerId,
       ch.name AS charName, ch.level AS charLevel,
       COALESCE(u.name, '') AS playerName, COALESCE(cp.pictureId, '') AS picture
FROM campaign_members m JOIN characters ch ON ch.id = m.characterId
LEFT JOIN users u ON u.id = ch.ownerId
LEFT JOIN character_pictures cp ON cp.characterId = ch.id
WHERE m.campaignId = ? ORDER BY m.addedAt ASC;

-- name: HasPlayerPc :one
-- UMA pessoa, UM personagem por mesa (ALE-156).
-- O `m.role = 'player'` saiu com a coluna na ALE-287 e nao muda nada: ela era
-- sempre 'player', entao a clausula nunca excluiu uma linha sequer.
SELECT EXISTS (
  SELECT 1 FROM campaign_members m JOIN characters ch ON ch.id = m.characterId
  WHERE m.campaignId = ? AND ch.ownerId = ?
) AS hasPc;

-- name: IsCharacterMember :one
SELECT EXISTS (SELECT 1 FROM campaign_members WHERE campaignId = ? AND characterId = ?) AS isMember;

-- name: CreateMember :one
INSERT INTO campaign_members (campaignId, characterId, addedAt) VALUES (?, ?, ?) RETURNING *;

-- sessions (B.4)

-- name: ListSessions :many
SELECT * FROM sessions WHERE campaignId = ? ORDER BY sessionNumber ASC;

-- name: GetSession :one
SELECT * FROM sessions WHERE id = ? LIMIT 1;

-- name: CreateSession :one
INSERT INTO sessions (campaignId, sessionNumber, title, notes, createdAt, updatedAt)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: CreateNextSession :one
-- A proxima sessao da campanha, numerada no MESMO comando que a insere: ler o
-- numero e inserir em dois passos deixaria dois cliques gerarem o mesmo (ALE-526).
INSERT INTO sessions (campaignId, sessionNumber, title, createdAt, updatedAt)
SELECT sqlc.arg('campaignId'), COALESCE(MAX(sessionNumber), 0) + 1, sqlc.narg('title'), sqlc.arg('now'), sqlc.arg('now')
FROM sessions WHERE campaignId = sqlc.arg('campaignId')
RETURNING *;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE id = ?;

-- name: StartSessionFresh :one
UPDATE sessions SET status = 'active', startedAt = sqlc.arg('startedAt'), updatedAt = sqlc.arg('updatedAt')
WHERE id = sqlc.arg('id') RETURNING *;

-- name: ReopenSession :one
UPDATE sessions SET status = 'active', endedAt = NULL, updatedAt = sqlc.arg('updatedAt')
WHERE id = sqlc.arg('id') RETURNING *;

-- name: EndSession :one
UPDATE sessions SET status = 'ended', endedAt = sqlc.arg('endedAt'), updatedAt = sqlc.arg('updatedAt')
WHERE id = sqlc.arg('id') RETURNING *;

-- name: HasLiveSessionForCharacter :one
-- ALE-216: the character is at a table with a session RUNNING. 'active' is the
-- only live status; 'planned' and 'ended' are not a table in progress.
SELECT EXISTS (
  SELECT 1 FROM campaign_members m
  JOIN sessions s ON s.campaignId = m.campaignId
  WHERE m.characterId = ? AND s.status = 'active'
) AS atLiveTable;

-- name: FirstLiveSessionForUser :one
-- ALE-231: the Hub's "Continuar sessao" answered in ONE query.
-- The SPA had no endpoint for this, so it fanned out one sessions request per
-- campaign and picked the first live one client-side (see the deleted
-- createActiveSession). Campaign order is the SAME as ListCampaignsForUser --
-- most recently touched first -- because that is the order the Hub walked, and
-- changing it would change which session "Continuar" resumes.
-- ALE-525: the Hub card names the campaign and the session number too.
SELECT s.id AS sessionId, s.campaignId AS campaignId, c.name AS campaignName, s.sessionNumber AS sessionNumber
FROM sessions s
JOIN campaigns c ON c.id = s.campaignId
WHERE s.status = 'active'
  AND (c.ownerId = sqlc.arg('userId')
       OR c.id IN (
         SELECT m.campaignId FROM campaign_members m
         JOIN characters ch ON ch.id = m.characterId
         WHERE ch.ownerId = sqlc.arg('userId')
       ))
ORDER BY c.updatedAt DESC
LIMIT 1;

-- name: LiveSessionsForUser :many
-- ALE-234: which of my campaigns have a session RUNNING, all in one query.
-- The SPA asked this with one request PER CAMPAIGN, twice over: once in the Hub
-- (createActiveSession) and once in the campaign scene
-- (createActiveSessionByCampaign). Two identical fan-outs in two screens is the
-- sign that the hole was in the API, not in the screens.
-- ALE-526: the list card says WHICH session is live. SQLite takes the bare
-- sessionNumber from the same row MIN picked.
-- O CAST e para o sqlc, que tipa agregado como interface{}: o grupo sempre tem
-- uma linha, entao o MIN nunca e NULL.
SELECT s.campaignId AS campaignId, CAST(MIN(s.id) AS INTEGER) AS sessionId, s.sessionNumber AS sessionNumber
FROM sessions s
JOIN campaigns c ON c.id = s.campaignId
WHERE s.status = 'active'
  AND (c.ownerId = sqlc.arg('userId')
       OR c.id IN (
         SELECT m.campaignId FROM campaign_members m
         JOIN characters ch ON ch.id = m.characterId
         WHERE ch.ownerId = sqlc.arg('userId')
       ))
GROUP BY s.campaignId;

-- name: ResetSessionTracker :exec
UPDATE sessions SET runtimeState = sqlc.arg('runtimeState'), updatedAt = sqlc.arg('updatedAt')
WHERE id = sqlc.arg('id');

-- board (ALE-124, varios abertos na ALE-205)

-- A ORDEM e a de ABERTURA, que e a ordem das abas na tela. Ver o comentario do
-- `openSeq` na migracao 00010: contador e nao carimbo de tempo, porque carimbo
-- empata.
-- name: ListOpenBoards :many
SELECT boardId, state, openSeq FROM open_boards WHERE sessionId = ? ORDER BY openSeq;

-- name: ListOpenBoardIDs :many
-- So os ids, na ordem das abas: escolher a aba e saber qual e a padrao nao precisa ler e desempacotar
-- cada tabuleiro inteiro, e o tabuleiro se le do banco a cada pergunta.
SELECT boardId FROM open_boards WHERE sessionId = ? ORDER BY openSeq;

-- Gravar NAO toca `openSeq`: e dizer que o tabuleiro mudou, nunca que ele nasceu de novo. Com ele aqui, a
-- ordem das abas mudaria a cada peca que anda. A aba nasce pelo `OpenBoardAtTheEnd`.
-- name: SaveOpenBoard :exec
UPDATE open_boards SET state = ?, updatedAt = ? WHERE sessionId = ? AND boardId = ?;

-- name: OpenBoardAtTheEnd :one
-- A aba nova, no fim da ordem. O numero dela e o teto se decidem na propria gravacao: duas abas abertas ao
-- mesmo tempo nao dividem o numero nem passam do teto. Nenhuma linha de volta e o teto alcancado.
INSERT INTO open_boards (sessionId, boardId, state, openSeq, updatedAt)
SELECT sqlc.arg(sessionId), sqlc.arg(boardId), sqlc.arg(state),
  (SELECT COALESCE(MAX(b.openSeq), 0) + 1 FROM open_boards b WHERE b.sessionId = sqlc.arg(sessionId)),
  sqlc.arg(updatedAt)
WHERE (SELECT COUNT(*) FROM open_boards c WHERE c.sessionId = sqlc.arg(sessionId)) < sqlc.arg(ceiling)
RETURNING openSeq;

-- name: ListAllOpenBoards :many
-- As abas abertas de todas as sessoes, para a subida conferir a linha do tempo de cada uma.
SELECT sessionId, boardId, state, openSeq FROM open_boards ORDER BY sessionId, openSeq;

-- name: DeleteOpenBoard :exec
DELETE FROM open_boards WHERE sessionId = ? AND boardId = ?;

-- O RASCUNHO DE LUGAR precisa saber se a cena esta aberta em ALGUMA mesa da
-- campanha (ALE-292), e nao so na sessao ativa: uma sessao encerrada guarda os
-- tabuleiros dela, e reabri-la os traz de volta -- fechar um deles depois chama
-- o `Archive`, que sobrescreve o lugar de mesmo nome e apaga o rascunho.
--
-- Uma consulta e nao um laco pelas sessoes: um acervo de campanha longa tem
-- dezenas delas, e perguntar sessao por sessao seria dezenas de idas ao disco
-- para desenhar uma lista.
-- name: ListOpenBoardsOfCampaign :many
SELECT b.sessionId, b.boardId, b.state
FROM open_boards b
JOIN sessions s ON s.id = b.sessionId
WHERE s.campaignId = ?;

-- name: ListLiveOpenBoards :many
-- Os tabuleiros abertos das sessoes NAO ENCERRADAS, para achar onde uma ficha tem peca: o tabuleiro se
-- le do banco, e nao de uma copia em memoria (decisao do dono).
SELECT b.sessionId, b.boardId, b.state
FROM open_boards b
JOIN sessions s ON s.id = b.sessionId
WHERE s.status != 'ended';

-- name: ListCampaignsForCharacter :many
SELECT m.id, m.campaignId, m.characterId, m.addedAt,
       c.name AS campaignName, c.description AS campaignDescription, c.updatedAt AS campaignUpdatedAt
FROM campaign_members m
JOIN campaigns c ON c.id = m.campaignId
WHERE m.characterId = ?
ORDER BY m.addedAt ASC;

-- account invites (ALE-120)

-- name: CreateAccountInvite :one
INSERT INTO account_invite_links (token, createdBy, createdAt, expiresAt)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: GetAccountInvite :one
SELECT * FROM account_invite_links WHERE token = ? LIMIT 1;

-- O uso so se grava pelo convite que ainda abre conta: quem decide se o link revogado ou vencido no meio do
-- cadastro passa e o INSERT, e nao uma releitura dentro da transacao. Zero linhas e a recusa.
-- name: RecordAccountInviteUse :execrows
INSERT INTO account_invite_uses (linkId, userId, usedAt)
SELECT l.id, @user_id, @used_at FROM account_invite_links AS l
WHERE l.id = @link_id AND l.revokedAt IS NULL AND l.expiresAt > @used_at;

-- name: ListAllCampaigns :many
SELECT * FROM campaigns ORDER BY updatedAt DESC;

-- administration screen (ALE-120)

-- name: ListUsersWithCounts :many
SELECT u.id, u.email, u.name, u.createdAt,
  COALESCE((SELECT d.deletedAt FROM deleted_accounts d WHERE d.userId = u.id), '') AS deletedAt,
  (SELECT COUNT(*) FROM campaigns c WHERE c.ownerId = u.id) AS campaigns,
  (SELECT COUNT(*) FROM characters ch WHERE ch.ownerId = u.id) AS characters
FROM users u ORDER BY u.createdAt;

-- Only what is still open: a spent invite stays as the record of who came in by it.
-- name: RevokeAccountInvite :execrows
UPDATE account_invite_links SET revokedAt = sqlc.arg('now')
WHERE id = sqlc.arg('id') AND revokedAt IS NULL;

-- name: RevokeOpenAccountInvites :exec
UPDATE account_invite_links SET revokedAt = sqlc.arg('now') WHERE revokedAt IS NULL;

-- name: ListOpenAccountInvites :many
SELECT l.id, l.token, l.expiresAt,
  (SELECT COUNT(*) FROM account_invite_uses u WHERE u.linkId = l.id) AS accounts
FROM account_invite_links l
WHERE l.revokedAt IS NULL AND l.expiresAt > sqlc.arg('now')
ORDER BY l.createdAt DESC, l.id DESC;

-- The campaigns an account masters: deleting it hands each one over to the
-- admin who deleted it, one fact per campaign.
-- name: ListCampaignIDsOwnedBy :many
SELECT id FROM campaigns WHERE ownerId = ? ORDER BY id;

-- name: TableCounts :one
SELECT
  (SELECT COUNT(*) FROM users u
   WHERE NOT EXISTS (SELECT 1 FROM deleted_accounts d WHERE d.userId = u.id)) AS users,
  (SELECT COUNT(*) FROM campaigns) AS campaigns,
  (SELECT COUNT(*) FROM characters) AS characters;

-- password reset (ALE-120)

-- name: CreatePasswordReset :one
INSERT INTO password_resets (token, userId, createdBy, createdAt, expiresAt)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: GetPasswordReset :one
SELECT * FROM password_resets WHERE token = ? LIMIT 1;

-- A trava de uso unico: quem decide quem ganhou e o UPDATE, e nao a leitura. (O
-- convite de conta nao e de uso unico: ele serve para varias contas ate vencer.)
-- name: SpendPasswordReset :execrows
UPDATE password_resets SET usedAt = ? WHERE id = ? AND usedAt IS NULL;

-- name: UpdateUserPassword :exec
UPDATE users SET passwordHash = ?, updatedAt = ? WHERE id = ?;

-- Creature blocks a GM authors for a campaign (ALE-137). Listed by name because
-- that is how the GM looks for one; the rest of the block is JSON.
-- name: ListCampaignCreatures :many
SELECT * FROM campaign_creatures WHERE campaignId = ? ORDER BY name;

-- name: GetCampaignCreature :one
SELECT * FROM campaign_creatures WHERE id = ? LIMIT 1;

-- name: CreateCampaignCreature :one
INSERT INTO campaign_creatures (campaignId, name, block, createdAt, updatedAt)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- Lugares da cronica (ALE-124, fatia 5): a cena montada que sobrevive ao fim do
-- tabuleiro. Listados por nome porque e por ele que o mestre procura a taverna;
-- o resto da cena e JSON, mesmo arranjo do bloco de criatura.
-- name: ListCampaignPlaces :many
SELECT * FROM campaign_places WHERE campaignId = ? ORDER BY name;

-- name: GetCampaignPlace :one
SELECT * FROM campaign_places WHERE id = ? LIMIT 1;

-- Arquivar sobrescreve o lugar de mesmo nome na mesma cronica: o mestre que
-- reabre a taverna, move duas pecas e encerra de novo espera UMA taverna, e nao
-- uma pilha de tavernas quase iguais.
-- regras opcionais da campanha (ALE-221)

-- name: ListIgnoredRulesForCampaign :many
SELECT rule FROM campaign_ignored_rules WHERE campaignId = ? ORDER BY rule;

-- A regra so esta desligada para a ficha se TODAS as campanhas dela a
-- desligaram. A mais estrita vence, e a ficha que nao pertence a campanha
-- nenhuma calcula com tudo em vigor -- que e o padrao do livro. Escolher "a
-- primeira campanha" seria arbitrario e mudaria com a ordem das linhas.
-- name: ListIgnoredRulesForCharacter :many
SELECT r.rule
FROM campaign_ignored_rules r
WHERE r.campaignId IN (SELECT m.campaignId FROM campaign_members m WHERE m.characterId = sqlc.arg('characterId'))
GROUP BY r.rule
HAVING COUNT(DISTINCT r.campaignId) = (SELECT COUNT(*) FROM campaign_members m2 WHERE m2.characterId = sqlc.arg('characterId'))
ORDER BY r.rule;

-- Estado de mesa da ficha (ALE-222). Saiu do localStorage: o servidor e dono.
-- CUIDADO: conditionals (o opt-in do JOGADOR) nao e conditions (as do LIVRO,
-- que vivem em character_active_conditions). Ver C6 no GLOSSARY.md.

-- name: ListCharacterConditionals :many
SELECT conditionalId FROM character_conditionals
WHERE characterId = ? ORDER BY conditionalId;

-- name: AddCharacterConditional :exec
INSERT INTO character_conditionals (characterId, conditionalId)
VALUES (?, ?) ON CONFLICT DO NOTHING;

-- name: ListCharacterPowerUses :many
SELECT powerId, scope, used FROM character_power_uses
WHERE characterId = ? ORDER BY powerId, scope;

-- O upsert SOMA em vez de escrever o total: quem chama diz "gastei mais um",
-- nunca "agora sao tres". Mandar o total deixaria dois cliques rapidos gravarem
-- o mesmo numero e perderem um uso.
-- name: ListCharacterStances :many
SELECT powerId, steps, pmPaid FROM character_stances
WHERE characterId = ? ORDER BY powerId;

-- name: GetCharacterWildShape :many
-- :many e nao :one para a ausencia ser lista vazia, e nao erro: fora da forma e o caso comum.
SELECT form, tier, damageType, movement, pmPaid FROM character_wild_shape WHERE characterId = ?;

-- name: GetCharacterWildShapePrimal :many
-- :many pela razao da forma: sem Forma Primal nao ha linha, e isso e o caso comum.
SELECT secondForm, weaponFrom, sizeFrom FROM character_wild_shape_primal WHERE characterId = ?;

-- name: ListPartnerLoansByCharacter :many
SELECT * FROM character_partner_loans WHERE characterId = ? ORDER BY id ASC;

-- name: ListPartnerLoansToAllies :many
SELECT * FROM character_partner_loans WHERE allyId IN (sqlc.slice('allyIds')) ORDER BY id ASC;

-- name: ListCompanionsOf :many
-- Os outros personagens das campanhas de que este e membro: a quem ele pode passar um parceiro.
SELECT DISTINCT ch.id, ch.name FROM campaign_members own
JOIN campaign_members other ON other.campaignId = own.campaignId AND other.characterId <> own.characterId
JOIN characters ch ON ch.id = other.characterId
WHERE own.characterId = ? ORDER BY ch.name ASC, ch.id ASC;

-- name: GetCharacterMount :many
-- :many pela razao da forma selvagem: a pe nao ha linha, e isso e o caso comum.
SELECT partner, presenceEffectId FROM character_riding WHERE characterId = ?;

-- name: ListTrainingsByCharacters :many
-- O treino soma no PV e no PM maximos: ele se le no lote dos pocos.
SELECT t.characterId, t.className, t.hitPoints, t.manaPoints, t.expertises, t.ability, COALESCE(c.benefits, 0) AS toChoose
FROM character_training t LEFT JOIN character_training_to_choose c ON c.characterId = t.characterId
WHERE t.characterId IN (sqlc.slice('ids'));

-- name: ListEnabledCampaignRules :many
-- As regras da mesa que valem agora, na ordem em que o mestre as criou.
SELECT id, characterId, name, conditions, effect
FROM campaign_rules WHERE campaignId = ? AND enabled = 1 ORDER BY id;

-- name: ListCampaignRules :many
-- Todas as regras da mesa, ligadas ou nao: e o que a aba do mestre desenha.
SELECT id, characterId, name, enabled, conditions, effect
FROM campaign_rules WHERE campaignId = ? ORDER BY id;

-- name: EnchantsOfItem :many
SELECT enchantId FROM character_item_enchants WHERE itemId = ? ORDER BY enchantId;

-- name: EnchantsOfCharacters :many
-- A escolha do encanto (o tipo da Anticriatura) vem junto, nula no encanto que
-- nao pede escolha.
SELECT i.characterId, e.itemId, e.enchantId, c.choice
FROM character_item_enchants e
JOIN character_items i ON i.id = e.itemId
LEFT JOIN character_item_enchant_choices c ON c.itemId = e.itemId AND c.enchantId = e.enchantId
WHERE i.characterId IN (sqlc.slice('ids'))
ORDER BY e.itemId, e.enchantId;

-- name: ItemChoicesOfCharacters :many
-- A escolha que o item pede a quem o tem (a escola do tomo hermetico).
SELECT i.characterId, c.itemId, c.choice
FROM character_item_choices c
JOIN character_items i ON i.id = c.itemId
WHERE i.characterId IN (sqlc.slice('ids'));

-- name: ItemsMadeByOwnerOfCharacter :many
-- Os itens com a marca "feita por mim" (o Ferreiro e o Cano Raiado, p69), por ficha.
SELECT m.itemId
FROM character_item_made_by_owner m
JOIN character_items i ON i.id = m.itemId
WHERE i.characterId = ?;

-- name: ItemsMadeByOwnerOfCharacters :many
-- O irmao em lote do `ItemsMadeByOwnerOfCharacter`, para o caminho que monta N fichas.
SELECT i.characterId, m.itemId
FROM character_item_made_by_owner m
JOIN character_items i ON i.id = m.itemId
WHERE i.characterId IN (sqlc.slice('ids'));

-- name: ImprovementChoicesOfCharacters :many
-- A escolha que a melhoria pede (a magia do Harmonizado).
SELECT i.characterId, c.itemId, c.improvementId, c.choice
FROM character_item_improvement_choices c
JOIN character_items i ON i.id = c.itemId
WHERE i.characterId IN (sqlc.slice('ids'));

-- name: ImprovementChoicesOfItem :many
SELECT improvementId FROM character_item_improvement_choices WHERE itemId = ?;

-- name: CampaignTallies :many
-- ALE-526: the list card counts the heroes and the sessions of every campaign
-- in ONE query, instead of two per card.
SELECT c.id AS campaignId,
  (SELECT COUNT(*) FROM campaign_members m WHERE m.campaignId = c.id) AS heroes,
  (SELECT COUNT(*) FROM sessions s WHERE s.campaignId = c.id) AS sessions
FROM campaigns c;

-- name: OversizedWeaponsOfCharacters :many
SELECT i.characterId, o.itemId
FROM character_oversized_weapons o
JOIN character_items i ON i.id = o.itemId
WHERE i.characterId IN (sqlc.slice('ids'));

-- name: DosesOfCharacter :many
SELECT d.id, d.itemId, d.catalogId
FROM character_item_doses d
JOIN character_items i ON i.id = d.itemId
WHERE i.characterId = ?
ORDER BY d.id;

-- name: DosesOfItem :many
-- As doses de uma arma com o id de cada uma, na ordem em que entraram: o golpe gasta a mais antiga.
SELECT id, catalogId FROM character_item_doses WHERE itemId = ? ORDER BY id;

-- name: ListCampaignImprovements :many
-- As melhorias da mesa, na ordem em que nasceram: o id vem do relogio.
SELECT id, characterId, name, family, effect
FROM campaign_improvements WHERE campaignId = ? ORDER BY id;

-- name: ListCampaignItemsWithImprovements :many
-- Os itens da mesa que levam alguma melhoria: quem conta o uso e quem tira a excluida.
SELECT ci.id, ci.improvements, ci.material
FROM character_items ci JOIN campaign_members m ON m.characterId = ci.characterId
WHERE m.campaignId = ? AND ci.improvements <> '[]';

-- name: ListCampaignCopiesOfOwner :many
-- As copias de campanha de quem esta olhando. Sem apelido de tabela, como a ListCharactersByOwner:
-- o sqlc nao enxerga as colunas que a 00002 acrescentou quando elas vem qualificadas.
SELECT * FROM characters
WHERE ownerId = ? AND sourceCharacterId IS NOT NULL
ORDER BY id;

-- facts: o diario (ver a migracao 00045)

-- name: AppendFact :exec
INSERT INTO facts (timeline, position, kind, payload, actorId, recordedAt, sessionId, characterId, campaignId)
VALUES (sqlc.arg('timeline'), sqlc.arg('position'), sqlc.arg('kind'), sqlc.arg('payload'),
        sqlc.narg('actorId'), sqlc.arg('recordedAt'), sqlc.narg('sessionId'), sqlc.narg('characterId'),
        sqlc.narg('campaignId'));

-- name: TimelineHead :one
SELECT CAST(COALESCE(MAX(position), 0) AS INTEGER) AS head FROM facts WHERE timeline = ?;

-- name: TimelineFacts :many
SELECT position, kind, payload, actorId, recordedAt FROM facts WHERE timeline = ? ORDER BY position;

-- name: TimelineFactsFromLastStart :many
-- From the last fact whose kind carries the whole state (the start or a
-- portrait), or from position 1 when none is there. The inner read walks the
-- unique (timeline, position) index backwards and stops at the first match.
SELECT t.position, t.kind, t.payload, t.actorId, t.recordedAt FROM facts t
WHERE t.timeline = sqlc.arg(timeline) AND t.position >= COALESCE((
  SELECT f.position FROM facts f
  WHERE f.timeline = sqlc.arg(timeline) AND f.kind IN (sqlc.slice(starts))
  ORDER BY f.position DESC LIMIT 1), 1)
ORDER BY t.position;

-- name: InsertPicture :exec
-- O id e o conteudo: a que ja existe e a mesma imagem.
INSERT INTO pictures (id, mediaType, content) VALUES (?, ?, ?) ON CONFLICT (id) DO NOTHING;

-- name: DeletePicturesNobodyShows :exec
-- A que esta numa ficha ou numa conta a chave estrangeira segura. O tabuleiro e o lugar citam o id dentro do JSON, e o de outro
-- mestre pode mostrar a mesma imagem. Quem ganhar outra tabela que mostre imagem a acrescenta aqui.
DELETE FROM pictures WHERE pictures.id NOT IN (
  SELECT pictureId FROM character_pictures UNION SELECT pictureId FROM character_piece_pictures UNION SELECT pictureId FROM account_pictures)
  AND NOT EXISTS (SELECT 1 FROM open_boards b WHERE instr(b.state, pictures.id) > 0)
  AND NOT EXISTS (SELECT 1 FROM campaign_places p WHERE instr(p.state, pictures.id) > 0);

-- name: ListOpenBoardsCiting :many
-- Os tabuleiros abertos, em qualquer sessao das campanhas do dono, que citam a imagem.
SELECT b.sessionId, b.boardId, CAST(json_extract(b.state, '$.place') AS TEXT) AS place, s.sessionNumber, c.name AS campaign
FROM open_boards b
JOIN sessions s ON s.id = b.sessionId
JOIN campaigns c ON c.id = s.campaignId
WHERE c.ownerId = sqlc.arg(ownerId) AND instr(b.state, sqlc.arg(pictureId)) > 0
ORDER BY b.sessionId, b.openSeq;

-- name: ListPlacesCiting :many
-- Os lugares guardados das campanhas do dono que citam a imagem.
SELECT p.campaignId, p.name, c.name AS campaign
FROM campaign_places p
JOIN campaigns c ON c.id = p.campaignId
WHERE c.ownerId = sqlc.arg(ownerId) AND instr(p.state, sqlc.arg(pictureId)) > 0
ORDER BY p.campaignId, p.name;

-- name: ForgetAccountPicture :exec
DELETE FROM account_pictures WHERE userId = ? AND pictureId = ?;

-- name: GetPicture :one
SELECT * FROM pictures WHERE id = ? LIMIT 1;

-- name: ListPicturesByCharacters :many
SELECT * FROM character_pictures WHERE characterId IN (sqlc.slice('ids'));

-- name: ListPiecePicturesByCharacters :many
SELECT * FROM character_piece_pictures WHERE characterId IN (sqlc.slice('ids'));

-- name: KeepAccountPicture :exec
-- A mesma imagem enviada de novo so troca de nome.
INSERT INTO account_pictures (userId, pictureId, name) VALUES (?, ?, ?)
ON CONFLICT (userId, pictureId) DO UPDATE SET name = excluded.name;

-- name: ListAccountPictures :many
-- A ultima enviada vem primeiro.
SELECT p.pictureId, p.name, d.height FROM account_pictures p
LEFT JOIN account_dolls d ON d.userId = p.userId AND d.pictureId = p.pictureId
WHERE p.userId = ? ORDER BY p.rowid DESC;

-- name: StandAccountPicture :exec
INSERT INTO account_dolls (userId, pictureId, height) VALUES (?, ?, ?)
ON CONFLICT (userId, pictureId) DO UPDATE SET height = excluded.height;

-- name: BorderAccountPicture :exec
DELETE FROM account_dolls WHERE userId = ? AND pictureId = ?;

-- name: ListDollsOfCampaign :many
-- Os bonecos da conta de quem mestra a campanha: as pecas dela citam as imagens dele.
SELECT d.pictureId, d.height FROM account_dolls d JOIN campaigns c ON c.ownerId = d.userId WHERE c.id = ?;

-- name: AccountKeepsPicture :one
SELECT EXISTS (SELECT 1 FROM account_pictures WHERE userId = ? AND pictureId = ?);

-- name: NextPictureWithoutVersions :one
-- So as das contas: a do personagem ja nasce pequena.
SELECT id, content FROM pictures
WHERE id IN (SELECT pictureId FROM account_pictures) AND id NOT IN (SELECT pictureId FROM versioned_pictures) LIMIT 1;

-- name: InsertPictureVersion :exec
INSERT INTO picture_versions (pictureId, width, content) VALUES (?, ?, ?) ON CONFLICT (pictureId, width) DO NOTHING;

-- name: MarkPictureVersionsMade :exec
INSERT INTO versioned_pictures (pictureId) VALUES (?) ON CONFLICT (pictureId) DO NOTHING;

-- name: GetPictureVersion :one
SELECT content FROM picture_versions WHERE pictureId = ? AND width = ? LIMIT 1;
