-- Comments here are ASCII-ONLY on purpose: sqlc measures the query with byte
-- offsets and rune-counted comments, so one accented letter above a query
-- silently truncates the generated SQL by one character (ALE-120 lost the
-- "ULL" of an `IS NULL`, which still compiled).
--
-- Queries compiled by sqlc into db/sqlcgen. One camelCase column set means the
-- generated json tags already match the wire contract (catalogSpellId).
-- Grouped by domain; grows per Fase B slice.

-- users / auth (B.2)

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = ? LIMIT 1;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = ? LIMIT 1;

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

-- name: IsCampaignGmForCharacter :one
SELECT EXISTS (
  SELECT 1 FROM campaign_members m
  JOIN campaigns c ON c.id = m.campaignId
  WHERE m.characterId = ? AND c.ownerId = ?
) AS isGm;

-- name: ListRacesByCharacter :many
SELECT race FROM character_races WHERE characterId = ? ORDER BY id ASC;

-- name: ListClassesByCharacter :many
SELECT CAST(ref AS TEXT) AS className, COUNT(*) AS level FROM character_level_choices
WHERE characterId = ? AND kind = 'class'
GROUP BY ref ORDER BY MIN(COALESCE(level, 1000000)), MIN(id);

-- name: ListExpertisesByCharacter :many
SELECT name, attribute, trained, custom FROM character_expertises WHERE characterId = ? ORDER BY name ASC;

-- name: ListItemsByCharacter :many
SELECT id, catalogId, name, quantity, slots, equipped, improvements, material
FROM character_items WHERE characterId = ? ORDER BY id ASC;

-- name: ListActiveEffectsByCharacter :many
SELECT id, source, catalogId, scope, modifiers, createdAt
FROM active_effects WHERE characterId = ? ORDER BY id ASC;

-- name: ListActiveEffectsByCharacters :many
-- A fila da Mesa redesenha a cada tique do stream, e uma leitura por
-- combatente seria N consultas por quadro. Mesma forma do ListCharacterMaxes.
SELECT id, characterId, catalogId, scope, modifiers, createdAt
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

-- name: DeleteItem :exec
DELETE FROM character_items WHERE id = ?;

-- name: SetItemQuantity :exec
UPDATE character_items SET quantity = sqlc.arg('quantity') WHERE id = sqlc.arg('id');

-- name: CreateActiveEffect :one
INSERT INTO active_effects (characterId, catalogId, scope, modifiers, createdAt)
VALUES (?, ?, ?, ?, ?)
RETURNING id, catalogId, scope, modifiers, createdAt;

-- name: GetCharacterDamage :one
-- Ausencia de linha quer dizer INTACTO: so quem apanhou tem registro (00014).
SELECT hpDamage, mpSpent FROM character_damage WHERE characterId = ?;

-- name: ListCharacterDamage :many
SELECT characterId, hpDamage, mpSpent FROM character_damage WHERE characterId IN (sqlc.slice('ids'));

-- name: SaveCharacterDamage :exec
INSERT INTO character_damage (characterId, hpDamage, mpSpent) VALUES (?, ?, ?)
ON CONFLICT (characterId) DO UPDATE SET hpDamage = excluded.hpDamage, mpSpent = excluded.mpSpent;

-- name: ClearCharacterDamage :exec
DELETE FROM character_damage WHERE characterId = ?;

-- name: ListCharactersByIDs :many
SELECT * FROM characters WHERE id IN (sqlc.slice('ids'));

-- name: ListRacesByCharacters :many
-- The batch reads below feed the derived pools of a whole party at once, with
-- ListActiveEffectsByCharacters above: races, classes, items and effects are
-- what the vital context reads, because anything that moves Constitution moves
-- PV. See partialSheetsForPools.
SELECT characterId, race FROM character_races
WHERE characterId IN (sqlc.slice('ids')) ORDER BY id ASC;

-- name: ListClassesByCharacters :many
SELECT characterId, CAST(ref AS TEXT) AS className, COUNT(*) AS level FROM character_level_choices
WHERE characterId IN (sqlc.slice('ids')) AND kind = 'class'
GROUP BY characterId, ref ORDER BY characterId, MIN(COALESCE(level, 1000000)), MIN(id);

-- name: ListItemsByCharacters :many
SELECT characterId, id, catalogId, name, quantity, slots, equipped, improvements, material
FROM character_items WHERE characterId IN (sqlc.slice('ids')) ORDER BY id ASC;

-- name: UpsertActiveEffect :one
INSERT INTO active_effects (characterId, source, catalogId, scope, modifiers, createdAt)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (characterId, catalogId, scope) DO UPDATE SET modifiers = excluded.modifiers, source = excluded.source
RETURNING id, catalogId, scope, modifiers, createdAt;

-- name: UpdateActiveEffect :exec
-- The one row a spell leaves on a sheet takes the duration of the latest gesture,
-- and the modifiers it brings (see writeSpellEffect).
UPDATE active_effects SET scope = sqlc.arg('scope'), modifiers = sqlc.arg('modifiers')
WHERE id = sqlc.arg('id');

-- name: SaveEffectCastAugments :exec
-- The augments chosen when casting the spell whose row this is (see the 00038 migration);
-- the row marks the cast of this sheet, and casting again replaces them.
INSERT INTO effect_cast_augments (effectId, augments) VALUES (?, ?)
ON CONFLICT (effectId) DO UPDATE SET augments = excluded.augments;

-- name: ListEffectCastAugmentsByCharacter :many
SELECT c.effectId, c.augments FROM effect_cast_augments c
JOIN active_effects e ON e.id = c.effectId
WHERE e.characterId = ? ORDER BY c.effectId ASC;

-- name: SetEffectCharges :exec
-- The charges a spell in effect still has (see the 00039 migration): casting sets them,
-- and each one spent writes what is left.
INSERT INTO effect_charges (effectId, remaining) VALUES (?, ?)
ON CONFLICT (effectId) DO UPDATE SET remaining = excluded.remaining;

-- name: ListEffectChargesByCharacter :many
SELECT c.effectId, c.remaining FROM effect_charges c
JOIN active_effects e ON e.id = c.effectId
WHERE e.characterId = ? ORDER BY c.effectId ASC;

-- name: ListEffectIdsByCatalog :many
SELECT id FROM active_effects WHERE characterId = ? AND catalogId = ?;

-- name: DeleteEffectsByCatalog :exec
DELETE FROM active_effects WHERE characterId = ? AND catalogId = ?;

-- name: DeleteEffectsByScope :exec
DELETE FROM active_effects WHERE characterId = ? AND scope = ?;

-- name: DeleteSceneAndDayEffects :exec
DELETE FROM active_effects WHERE characterId = ? AND scope IN ('scene', 'day');

-- name: ListEquippedItems :many
SELECT id, equipped FROM character_items WHERE characterId = ? AND equipped IS NOT NULL;

-- name: CreateSpell :one
INSERT INTO character_spells (characterId, catalogSpellId, prepared, learnedAt)
VALUES (?, ?, ?, ?)
RETURNING id, characterId, catalogSpellId, prepared, learnedAt;

-- name: SetSpellPreparedByCatalog :one
UPDATE character_spells SET prepared = sqlc.arg('prepared')
WHERE characterId = sqlc.arg('characterId') AND catalogSpellId = sqlc.arg('catalogSpellId')
RETURNING id, characterId, catalogSpellId, prepared, learnedAt;

-- name: DeleteSpell :execrows
DELETE FROM character_spells WHERE characterId = ? AND catalogSpellId = ?;

-- The book CONDITIONS of a sheet (p394-395), one row each. Not to be confused
-- with character_conditionals, the PLAYER opt-in (C6 in GLOSSARY.md). The only
-- writer is sheet.ChangeConditions, which marks and unmarks one row at a time.

-- name: ListCharacterActiveConditions :many
SELECT conditionId FROM character_active_conditions
WHERE characterId = ? ORDER BY conditionId;

-- name: AddCharacterActiveCondition :exec
INSERT INTO character_active_conditions (characterId, conditionId)
VALUES (?, ?) ON CONFLICT DO NOTHING;

-- name: RemoveCharacterActiveCondition :exec
DELETE FROM character_active_conditions WHERE characterId = ? AND conditionId = ?;

-- name: ListActiveConditionsByCharacters :many
-- The batch read of the conditions: the downed word on the table queue reads
-- every sheet in it at once. The batch pools do not read it, because no
-- condition moves an attribute, the PV or the PM.
SELECT characterId, conditionId FROM character_active_conditions
WHERE characterId IN (sqlc.slice('ids')) ORDER BY characterId, conditionId;

-- name: GetExpertiseMeta :one
SELECT id, custom FROM character_expertises WHERE characterId = ? AND name = ? LIMIT 1;

-- name: CreateExpertise :one
INSERT INTO character_expertises (characterId, name, attribute, trained, custom)
VALUES (?, ?, ?, ?, ?)
RETURNING name, attribute, trained, custom;

-- name: UpdateExpertise :one
UPDATE character_expertises
SET attribute = COALESCE(sqlc.narg('attribute'), attribute),
    trained = COALESCE(sqlc.narg('trained'), trained)
WHERE characterId = sqlc.arg('characterId') AND name = sqlc.arg('name')
RETURNING name, attribute, trained, custom;

-- name: DeleteExpertiseByID :exec
DELETE FROM character_expertises WHERE id = ?;

-- name: UpdateEffectModifiers :exec
UPDATE active_effects SET modifiers = sqlc.arg('modifiers') WHERE id = sqlc.arg('id');

-- name: DeleteEffectByID :exec
DELETE FROM active_effects WHERE id = ?;

-- name: TouchCharacter :exec
-- Stamps updatedAt and nothing else, because updatedAt IS the sheet version:
-- the embedded sheet and the table stream both serve it as such, and a damage
-- write that does not bump it leaves the player's sheet showing yesterday's PV.
-- It used to ride along on the vital columns' UPDATE; those columns left in
-- 00015 and the stamp had to stay (ALE-355).
UPDATE characters SET updatedAt = sqlc.arg('updatedAt') WHERE id = sqlc.arg('id');

-- name: SetCharacterLevel :exec
UPDATE characters SET level = sqlc.arg('level'), updatedAt = sqlc.arg('updatedAt')
WHERE id = sqlc.arg('id');

-- name: SetCharacterAttributes :exec
-- The six base attributes, written together: point-buy (book p17) is one
-- spread and not six numbers, so a partial write would be a spread nobody chose.
UPDATE characters
SET strength = sqlc.arg('strength'), dexterity = sqlc.arg('dexterity'),
    constitution = sqlc.arg('constitution'), intelligence = sqlc.arg('intelligence'),
    wisdom = sqlc.arg('wisdom'), charisma = sqlc.arg('charisma'),
    updatedAt = sqlc.arg('updatedAt')
WHERE id = sqlc.arg('id');

-- name: SetCharacterTibar :exec
UPDATE characters SET tibar = sqlc.arg('tibar'), updatedAt = sqlc.arg('updatedAt')
WHERE id = sqlc.arg('id');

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

-- name: ClearCharacterGrantedPowers :exec
DELETE FROM character_granted_powers WHERE characterId = ?;

-- name: ListGrantedPowersByCharacters :many
-- The batch read: the party pools need them, because a granted power can move
-- the PM (Bencao do Mana).
SELECT characterId, powerId FROM character_granted_powers
WHERE characterId IN (sqlc.slice('ids')) ORDER BY characterId, id;

-- name: SetCharacterChoices :exec
UPDATE characters SET
  originChoices        = COALESCE(sqlc.narg('originChoices'), originChoices),
  classChoices         = COALESCE(sqlc.narg('classChoices'), classChoices),
  raceAbilityChoices   = COALESCE(sqlc.narg('raceAbilityChoices'), raceAbilityChoices),
  raceAttributeChoices = COALESCE(sqlc.narg('raceAttributeChoices'), raceAttributeChoices),
  secondaryRaceChoices = COALESCE(sqlc.narg('secondaryRaceChoices'), secondaryRaceChoices),
  god                  = COALESCE(sqlc.narg('god'), god),
  updatedAt            = sqlc.arg('updatedAt')
WHERE id = sqlc.arg('id');

-- name: ListLevelChoicesByCharacter :many
SELECT * FROM character_level_choices WHERE characterId = ? ORDER BY id ASC;

-- name: ListLevelChoicesByCharacters :many
SELECT * FROM character_level_choices WHERE characterId IN (sqlc.slice('ids')) ORDER BY id ASC;

-- name: CreateLevelChoice :exec
INSERT INTO character_level_choices (characterId, level, kind, ref, pick, estimated)
VALUES (?, ?, ?, ?, ?, ?);

-- name: SetLevelChoiceLevel :exec
UPDATE character_level_choices SET level = ? WHERE id = ?;

-- name: DeleteLevelChoice :exec
DELETE FROM character_level_choices WHERE id = ?;

-- name: ListCharacterIDs :many
SELECT id FROM characters ORDER BY id ASC;

-- name: AddClassLevel :exec
INSERT INTO character_level_choices (characterId, kind, ref) VALUES (?, 'class', ?);

-- name: DeleteLastClassLevel :exec
DELETE FROM character_level_choices WHERE id = (
  SELECT last.id FROM character_level_choices last
  WHERE last.characterId = ? AND last.kind = 'class' AND last.ref = ?
  ORDER BY COALESCE(last.level, 1000000) DESC, last.id DESC LIMIT 1
);

-- name: GetActiveEffectMeta :one
SELECT id, characterId FROM active_effects WHERE id = ? LIMIT 1;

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
SELECT ch.id, ch.name, ch.level FROM campaign_members m
JOIN characters ch ON ch.id = m.characterId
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
       COALESCE(u.name, '') AS playerName
FROM campaign_members m JOIN characters ch ON ch.id = m.characterId
LEFT JOIN users u ON u.id = ch.ownerId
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

-- name: DeleteMember :exec
DELETE FROM campaign_members WHERE id = ?;

-- name: GetMemberOwners :one
SELECT m.id, m.campaignId, c.ownerId AS campaignOwner, ch.ownerId AS characterOwner
FROM campaign_members m JOIN campaigns c ON c.id = m.campaignId JOIN characters ch ON ch.id = m.characterId
WHERE m.id = ? LIMIT 1;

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

-- name: ListLiveSessionStates :many
-- A fila de cada sessao NAO ENCERRADA, para achar onde uma ficha esta jogando: a mesa se le do banco, e
-- nao de uma copia em memoria (decisao do dono). A planejada entra: o mestre monta a fila e roda a cena
-- nela antes de "comecar", e a copia em memoria que esta consulta substitui a contava.
SELECT id, runtimeState FROM sessions WHERE status != 'ended';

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

-- O upsert NAO toca `openSeq`: gravar o tabuleiro e dizer que ele mudou, nunca
-- que ele nasceu de novo. Sem o `excluded` de fora, a ordem das abas mudaria a
-- cada peca que anda.
-- name: SaveOpenBoard :exec
INSERT INTO open_boards (sessionId, boardId, state, openSeq, updatedAt) VALUES (?, ?, ?, ?, ?)
ON CONFLICT(sessionId, boardId) DO UPDATE SET state = excluded.state, updatedAt = excluded.updatedAt;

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

-- name: RecordAccountInviteUse :exec
INSERT INTO account_invite_uses (linkId, userId, usedAt) VALUES (?, ?, ?);

-- name: ListAllCampaigns :many
SELECT * FROM campaigns ORDER BY updatedAt DESC;

-- administration screen (ALE-120)

-- name: ListUsersWithCounts :many
SELECT u.id, u.email, u.name, u.createdAt,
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

-- Deleting an account moves its mesas to the caller first, so the chronicle
-- survives the player leaving the table.
-- name: TransferCampaigns :execrows
UPDATE campaigns SET ownerId = sqlc.arg('newOwnerId'), updatedAt = sqlc.arg('updatedAt')
WHERE ownerId = sqlc.arg('oldOwnerId');

-- name: DeleteUser :exec
DELETE FROM users WHERE id = ?;

-- name: TableCounts :one
SELECT
  (SELECT COUNT(*) FROM users) AS users,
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

-- name: UpdateCampaignCreature :one
UPDATE campaign_creatures SET name = ?, block = ?, updatedAt = ?
WHERE id = ?
RETURNING *;

-- name: DeleteCampaignCreature :exec
DELETE FROM campaign_creatures WHERE id = ?;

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
-- name: SaveCampaignPlace :one
INSERT INTO campaign_places (campaignId, name, state, createdAt, updatedAt)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateCampaignPlace :one
UPDATE campaign_places SET state = ?, updatedAt = ?
WHERE id = ?
RETURNING *;

-- name: FindCampaignPlaceByName :one
SELECT * FROM campaign_places WHERE campaignId = ? AND name = ? LIMIT 1;

-- name: DeleteCampaignPlace :exec
DELETE FROM campaign_places WHERE id = ?;

-- regras opcionais da campanha (ALE-221)

-- name: ListIgnoredRulesForCampaign :many
SELECT rule FROM campaign_ignored_rules WHERE campaignId = ? ORDER BY rule;

-- name: ClearIgnoredRulesForCampaign :exec
DELETE FROM campaign_ignored_rules WHERE campaignId = ?;

-- name: IgnoreRuleInCampaign :exec
INSERT INTO campaign_ignored_rules (campaignId, rule, updatedAt) VALUES (?, ?, ?)
ON CONFLICT(campaignId, rule) DO UPDATE SET updatedAt = excluded.updatedAt;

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

-- name: IsGmAtLiveTableForCharacter :one
-- ALE-223: the caller OWNS a campaign that this character belongs to AND that
-- campaign has a session running. GM of campaign A with a live session in
-- campaign B does not count -- the two joins are on the same membership row.
SELECT EXISTS (
  SELECT 1 FROM campaign_members m
  JOIN campaigns c ON c.id = m.campaignId
  JOIN sessions s ON s.campaignId = m.campaignId
  WHERE m.characterId = sqlc.arg('characterId')
    AND c.ownerId = sqlc.arg('ownerId')
    AND s.status = 'active'
) AS gmAtLiveTable;

-- Estado de mesa da ficha (ALE-222). Saiu do localStorage: o servidor e dono.
-- CUIDADO: conditionals (o opt-in do JOGADOR) nao e conditions (as do LIVRO,
-- que vivem em character_active_conditions). Ver C6 no GLOSSARY.md.

-- name: ListCharacterConditionals :many
SELECT conditionalId FROM character_conditionals
WHERE characterId = ? ORDER BY conditionalId;

-- name: AddCharacterConditional :exec
INSERT INTO character_conditionals (characterId, conditionalId)
VALUES (?, ?) ON CONFLICT DO NOTHING;

-- name: RemoveCharacterConditional :exec
DELETE FROM character_conditionals WHERE characterId = ? AND conditionalId = ?;

-- name: ClearCharacterConditionals :exec
DELETE FROM character_conditionals WHERE characterId = ?;

-- name: ListCharacterPowerUses :many
SELECT powerId, scope, used FROM character_power_uses
WHERE characterId = ? ORDER BY powerId, scope;

-- O upsert SOMA em vez de escrever o total: quem chama diz "gastei mais um",
-- nunca "agora sao tres". Mandar o total deixaria dois cliques rapidos gravarem
-- o mesmo numero e perderem um uso.
-- name: BumpCharacterPowerUse :exec
INSERT INTO character_power_uses (characterId, powerId, scope, used)
VALUES (?, ?, ?, 1)
ON CONFLICT (characterId, powerId, scope)
DO UPDATE SET used = used + 1;

-- name: ClearCharacterPowerUsesByScope :exec
DELETE FROM character_power_uses WHERE characterId = ? AND scope = ?;

-- name: ClearCharacterPowerUses :exec
DELETE FROM character_power_uses WHERE characterId = ?;

-- name: ListCharacterStances :many
SELECT flag, steps, pmPaid FROM character_stances
WHERE characterId = ? ORDER BY flag;

-- name: UpsertCharacterStance :exec
INSERT INTO character_stances (characterId, flag, steps, pmPaid)
VALUES (?, ?, ?, ?)
ON CONFLICT (characterId, flag)
DO UPDATE SET steps = excluded.steps, pmPaid = excluded.pmPaid;

-- name: RemoveCharacterStance :exec
DELETE FROM character_stances WHERE characterId = ? AND flag = ?;

-- name: ClearCharacterStances :exec
DELETE FROM character_stances WHERE characterId = ?;

-- name: GetCharacterWildShape :many
-- :many e nao :one para a ausencia ser lista vazia, e nao erro: fora da forma e o caso comum.
SELECT form, tier, damageType, movement, pmPaid FROM character_wild_shape WHERE characterId = ?;

-- name: SaveCharacterWildShape :exec
INSERT INTO character_wild_shape (characterId, form, tier, damageType, movement, pmPaid)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (characterId)
DO UPDATE SET form = excluded.form, tier = excluded.tier, damageType = excluded.damageType,
  movement = excluded.movement, pmPaid = excluded.pmPaid;

-- name: ClearCharacterWildShape :exec
DELETE FROM character_wild_shape WHERE characterId = ?;

-- name: GetCharacterWildShapePrimal :many
-- :many pela razao da forma: sem Forma Primal nao ha linha, e isso e o caso comum.
SELECT secondForm, weaponFrom, sizeFrom FROM character_wild_shape_primal WHERE characterId = ?;

-- name: SaveCharacterWildShapePrimal :exec
INSERT INTO character_wild_shape_primal (characterId, secondForm, weaponFrom, sizeFrom)
VALUES (?, ?, ?, ?)
ON CONFLICT (characterId)
DO UPDATE SET secondForm = excluded.secondForm, weaponFrom = excluded.weaponFrom, sizeFrom = excluded.sizeFrom;

-- name: ClearCharacterWildShapePrimal :exec
DELETE FROM character_wild_shape_primal WHERE characterId = ?;

-- name: GetCharacterMount :many
-- :many pela razao da forma selvagem: a pe nao ha linha, e isso e o caso comum.
SELECT partner FROM character_riding WHERE characterId = ?;

-- name: SaveCharacterMount :exec
-- presenceEffectId e o efeito que sustenta a montaria chamada, ou NULL na que
-- esta sempre la: apagar o efeito apaga o montado, em cascata.
INSERT INTO character_riding (characterId, partner, presenceEffectId) VALUES (?, ?, ?)
ON CONFLICT (characterId) DO UPDATE SET partner = excluded.partner, presenceEffectId = excluded.presenceEffectId;

-- name: ClearCharacterMount :exec
DELETE FROM character_riding WHERE characterId = ?;

-- name: ListCampaignItemPatches :many
-- A emenda de catalogo de UMA campanha: o mundo dela.
--
-- Por campanha e nao por personagem: o mundo e resolvido UMA vez e vale para
-- toda ficha jogada nele. O MOLDE do elenco tem `characters.campaignId` nulo,
-- entao ele nao chega aqui e ve o livro puro.
SELECT itemId, adds FROM campaign_items WHERE campaignId = ? ORDER BY itemId;

-- name: ListCampaignGrants :many
-- O que a mesa concede, na ordem em que ela gravou.
--
-- `characterId` nulo e a campanha inteira; preenchido e aquela ficha. A ordem e
-- por id porque ela vira a ordem das fontes na decomposicao, e o oraculo compara
-- byte a byte.
SELECT id, characterId, label, modifiers
FROM campaign_grants WHERE campaignId = ? ORDER BY id;

-- name: ListCampaignSilences :many
-- Os termos que esta mesa nao aplica. Ver a migracao 00018.
SELECT characterId, term FROM campaign_silences WHERE campaignId = ? ORDER BY term;

-- name: ListEnabledCampaignRules :many
-- As regras da mesa que valem agora, na ordem em que o mestre as criou.
SELECT id, characterId, name, conditions, effect
FROM campaign_rules WHERE campaignId = ? AND enabled = 1 ORDER BY id;

-- name: ListCampaignRules :many
-- Todas as regras da mesa, ligadas ou nao: e o que a aba do mestre desenha.
SELECT id, characterId, name, enabled, conditions, effect
FROM campaign_rules WHERE campaignId = ? ORDER BY id;

-- name: InsertCampaignRule :exec
INSERT INTO campaign_rules (id, campaignId, characterId, name, enabled, conditions, effect, updatedAt)
VALUES (?, ?, ?, ?, 0, ?, ?, ?);

-- name: RewriteCampaignRule :execrows
-- Pela campanha tambem: o id veio do cliente, e o de outra mesa nao pode ser alcancado.
UPDATE campaign_rules SET characterId = ?, name = ?, conditions = ?, effect = ?, updatedAt = ?
WHERE id = ? AND campaignId = ?;

-- name: FlipCampaignRule :execrows
UPDATE campaign_rules SET enabled = 1 - enabled, updatedAt = ? WHERE id = ? AND campaignId = ?;

-- name: DropCampaignRule :execrows
DELETE FROM campaign_rules WHERE id = ? AND campaignId = ?;

-- name: EnchantsOfItem :many
SELECT enchantId FROM character_item_enchants WHERE itemId = ? ORDER BY enchantId;

-- name: EnchantsOfCharacter :many
-- Em LOTE e nao uma por item: a ficha monta todos os itens de uma vez, e uma
-- consulta por arma seria N+1 numa mochila que a tela desenha inteira.
-- A escolha do encanto (o tipo da Anticriatura) vem junto, nula no encanto que
-- nao pede escolha.
SELECT e.itemId, e.enchantId, c.choice
FROM character_item_enchants e
JOIN character_items i ON i.id = e.itemId
LEFT JOIN character_item_enchant_choices c ON c.itemId = e.itemId AND c.enchantId = e.enchantId
WHERE i.characterId = ?
ORDER BY e.itemId, e.enchantId;

-- name: ClearItemEnchants :exec
DELETE FROM character_item_enchants WHERE itemId = ?;

-- name: AddItemEnchant :exec
INSERT INTO character_item_enchants (itemId, enchantId) VALUES (?, ?);

-- name: AddItemEnchantChoice :exec
INSERT INTO character_item_enchant_choices (itemId, enchantId, choice) VALUES (?, ?, ?);

-- name: EnchantsOfCharacters :many
-- O irmao em lote do `EnchantsOfCharacter`, para o caminho que monta N fichas.
SELECT i.characterId, e.itemId, e.enchantId, c.choice
FROM character_item_enchants e
JOIN character_items i ON i.id = e.itemId
LEFT JOIN character_item_enchant_choices c ON c.itemId = e.itemId AND c.enchantId = e.enchantId
WHERE i.characterId IN (sqlc.slice('ids'))
ORDER BY e.itemId, e.enchantId;

-- name: ItemChoicesOfCharacter :many
-- A escolha que o item pede a quem o tem (a escola do tomo hermetico), em lote
-- por ficha, pela mesma razao dos encantos.
SELECT c.itemId, c.choice
FROM character_item_choices c
JOIN character_items i ON i.id = c.itemId
WHERE i.characterId = ?;

-- name: ItemChoicesOfCharacters :many
-- O irmao em lote do `ItemChoicesOfCharacter`, para o caminho que monta N fichas.
SELECT i.characterId, c.itemId, c.choice
FROM character_item_choices c
JOIN character_items i ON i.id = c.itemId
WHERE i.characterId IN (sqlc.slice('ids'));

-- name: SetItemChoice :exec
-- Trocar e regravar: a escolha do item e uma so.
INSERT INTO character_item_choices (itemId, choice) VALUES (?, ?)
ON CONFLICT(itemId) DO UPDATE SET choice = excluded.choice;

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

-- name: MarkItemMadeByOwner :exec
INSERT INTO character_item_made_by_owner (itemId) VALUES (?)
ON CONFLICT(itemId) DO NOTHING;

-- name: UnmarkItemMadeByOwner :exec
DELETE FROM character_item_made_by_owner WHERE itemId = ?;

-- name: ImprovementChoicesOfCharacter :many
-- A escolha que a melhoria pede (a magia do Harmonizado), em lote por ficha,
-- pela mesma razao dos encantos.
SELECT c.itemId, c.improvementId, c.choice
FROM character_item_improvement_choices c
JOIN character_items i ON i.id = c.itemId
WHERE i.characterId = ?;

-- name: ImprovementChoicesOfCharacters :many
-- O irmao em lote do `ImprovementChoicesOfCharacter`, para o caminho que monta N fichas.
SELECT i.characterId, c.itemId, c.improvementId, c.choice
FROM character_item_improvement_choices c
JOIN character_items i ON i.id = c.itemId
WHERE i.characterId IN (sqlc.slice('ids'));

-- name: ImprovementChoicesOfItem :many
SELECT improvementId FROM character_item_improvement_choices WHERE itemId = ?;

-- name: SetImprovementChoice :exec
-- Trocar e regravar: a melhoria pede uma escolha so.
INSERT INTO character_item_improvement_choices (itemId, improvementId, choice) VALUES (?, ?, ?)
ON CONFLICT(itemId, improvementId) DO UPDATE SET choice = excluded.choice;

-- name: DropImprovementChoice :exec
DELETE FROM character_item_improvement_choices WHERE itemId = ? AND improvementId = ?;

-- name: GetNonLethalDamage :one
-- Ausencia de linha quer dizer ZERO, como no `character_damage`: so quem levou
-- dano nao letal ganha registro.
SELECT amount FROM character_nonlethal_damage WHERE characterId = ?;

-- name: ListNonLethalDamage :many
SELECT characterId, amount FROM character_nonlethal_damage WHERE characterId IN (sqlc.slice('ids'));

-- name: SaveNonLethalDamage :exec
INSERT INTO character_nonlethal_damage (characterId, amount) VALUES (?, ?)
ON CONFLICT (characterId) DO UPDATE SET amount = excluded.amount;

-- name: ClearNonLethalDamage :exec
DELETE FROM character_nonlethal_damage WHERE characterId = ?;

-- name: CampaignTallies :many
-- ALE-526: the list card counts the heroes and the sessions of every campaign
-- in ONE query, instead of two per card.
SELECT c.id AS campaignId,
  (SELECT COUNT(*) FROM campaign_members m WHERE m.campaignId = c.id) AS heroes,
  (SELECT COUNT(*) FROM sessions s WHERE s.campaignId = c.id) AS sessions
FROM campaigns c;

-- name: OversizedWeaponsOfCharacter :many
SELECT o.itemId
FROM character_oversized_weapons o
JOIN character_items i ON i.id = o.itemId
WHERE i.characterId = ?;

-- name: OversizedWeaponsOfCharacters :many
SELECT o.itemId
FROM character_oversized_weapons o
JOIN character_items i ON i.id = o.itemId
WHERE i.characterId IN (sqlc.slice('ids'));

-- name: MarkOversizedWeapon :exec
INSERT INTO character_oversized_weapons (itemId) VALUES (?);

-- name: UnmarkOversizedWeapon :execrows
DELETE FROM character_oversized_weapons WHERE itemId = ?;

-- name: SetItemSlots :exec
UPDATE character_items SET slots = ? WHERE id = ?;

-- name: DosesOfCharacter :many
SELECT d.itemId, d.catalogId
FROM character_item_doses d
JOIN character_items i ON i.id = d.itemId
WHERE i.characterId = ?
ORDER BY d.id;

-- name: CountItemDoses :one
SELECT COUNT(*) FROM character_item_doses WHERE itemId = ?;

-- name: AddItemDose :exec
INSERT INTO character_item_doses (itemId, catalogId) VALUES (?, ?);

-- name: SpendItemDose :execrows
-- Duas doses iguais sao a mesma coisa: sai a mais antiga.
DELETE FROM character_item_doses WHERE id = (
  SELECT MIN(oldest.id) FROM character_item_doses oldest
  WHERE oldest.itemId = sqlc.arg('itemId') AND oldest.catalogId = sqlc.arg('catalogId')
);

-- name: ReturnItemDose :exec
-- A arma pode ter saido da ficha, ou perdido a melhoria, depois do golpe: entao nao ha
-- para onde a dose voltar, e cancelar o ataque continua valendo.
INSERT INTO character_item_doses (itemId, catalogId)
SELECT i.id, sqlc.arg('catalogId') FROM character_items i
WHERE i.id = sqlc.arg('itemId') AND instr(i.improvements, sqlc.arg('improvement')) > 0;

-- name: ClearItemDoses :exec
DELETE FROM character_item_doses WHERE itemId = ?;

-- name: SetItemOverlays :exec
UPDATE character_items SET improvements = ?, material = ? WHERE id = ?;

-- name: ListCampaignImprovements :many
-- As melhorias da mesa, na ordem em que nasceram: o id vem do relogio.
SELECT id, characterId, name, family, effect
FROM campaign_improvements WHERE campaignId = ? ORDER BY id;

-- name: InsertCampaignImprovement :exec
INSERT INTO campaign_improvements (id, campaignId, characterId, name, family, effect, updatedAt)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: RewriteCampaignImprovement :execrows
UPDATE campaign_improvements SET characterId = ?, name = ?, family = ?, effect = ?, updatedAt = ?
WHERE id = ? AND campaignId = ?;

-- name: DropCampaignImprovement :execrows
DELETE FROM campaign_improvements WHERE id = ? AND campaignId = ?;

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
INSERT INTO facts (timeline, position, kind, payload, actorId, recordedAt, sessionId, characterId, duringSessionId)
VALUES (sqlc.arg('timeline'), sqlc.arg('position'), sqlc.arg('kind'), sqlc.arg('payload'),
        sqlc.narg('actorId'), sqlc.arg('recordedAt'), sqlc.narg('sessionId'), sqlc.narg('characterId'),
        sqlc.narg('duringSessionId'));

-- A espera da ficha (ver a migracao 00046), na ordem em que foi gravada.
-- name: StagedSheetRows :many
SELECT seq, tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson FROM sheet_rows ORDER BY seq;

-- name: ClearStagedSheetRows :exec
DELETE FROM sheet_rows;

-- A sessao ativa da campanha do heroi, a mais recente: e nela que o gesto da
-- ficha aconteceu. Nenhuma, fora de sessao.
-- name: ActiveSessionOfCharacter :one
SELECT CAST(COALESCE((
  SELECT s.id FROM campaign_members m
  JOIN sessions s ON s.campaignId = m.campaignId
  WHERE m.characterId = ? AND s.status = 'active'
  ORDER BY s.startedAt DESC, s.id DESC LIMIT 1
), 0) AS INTEGER) AS sessionId;

-- name: CharacterExists :one
SELECT EXISTS (SELECT 1 FROM characters WHERE id = ?) AS present;

-- name: TimelineHead :one
SELECT CAST(COALESCE(MAX(position), 0) AS INTEGER) AS head FROM facts WHERE timeline = ?;

-- name: TimelineFacts :many
SELECT position, kind, payload, actorId, recordedAt FROM facts WHERE timeline = ? ORDER BY position;
