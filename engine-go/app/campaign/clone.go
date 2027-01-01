package campaign

import (
	"context"
	"fmt"

	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// copiedItemPairs liga cada item da cópia ao original, pela posição na mochila. A cópia
// tem ids novos, e o catálogo não distingue duas espadas iguais; o `ORDER BY id` do
// passo dos itens é o que preserva a posição. Pede os ids da cópia e do original.
const copiedItemPairs = `(
	SELECT copied.id AS copiedId, original.id AS originalId
	FROM (SELECT id, ROW_NUMBER() OVER (ORDER BY id) AS place FROM character_items WHERE characterId = ?) copied
	JOIN (SELECT id, ROW_NUMBER() OVER (ORDER BY id) AS place FROM character_items WHERE characterId = ?) original
		ON original.place = copied.place
)`

// cloneCharacterTx é o clone SEM dono da transação, para quem precisa que a
// cópia e o que vem depois dela caiam ou vivam juntos.
//
// Existe por causa da ALE-156: a entrada na mesa clonava numa transação e
// inseria o membro em outra, então um `CreateMember` que falhasse deixava a
// cópia órfã — e a cópia órfã é pior que nada, porque a deduplicação passa a
// responder "já está na mesa" e o herói fica impedido de entrar PARA SEMPRE,
// sem membro nenhum para remover.
func cloneCharacterTx(ctx context.Context, tx sqlcgen.DBTX, sourceID, campaignID int64) (int64, error) {
	now := dbvalue.NowISO()

	res, err := tx.ExecContext(ctx, `
INSERT INTO characters (
  ownerId, name, origin, god, tibar, level,
  strength, dexterity, constitution, intelligence, wisdom, charisma,
  size, displacement, proficiencies, raceAbilityChoices, raceAttributeChoices,
  secondaryRaceChoices, originChoices, classChoices,
  sourceCharacterId, campaignId, createdAt, updatedAt)
SELECT
  ownerId, name, origin, god, tibar, level,
  strength, dexterity, constitution, intelligence, wisdom, charisma,
  size, displacement, proficiencies, raceAbilityChoices, raceAttributeChoices,
  secondaryRaceChoices, originChoices, classChoices,
  ?, ?, ?, ?
FROM characters WHERE id = ?`, sourceID, campaignID, now, now, sourceID)
	if err != nil {
		return 0, fmt.Errorf("clonar a ficha do molde %d: %w", sourceID, err)
	}
	destID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	for _, step := range cloneSteps(destID, sourceID, now) {
		if _, err := tx.ExecContext(ctx, step.sql, step.args...); err != nil {
			return 0, fmt.Errorf("clonar %s do molde %d: %w", step.what, sourceID, err)
		}
	}

	return destID, nil
}

// cloneStep é um `INSERT…SELECT` de uma tabela filha, sob o id novo.
type cloneStep struct {
	what string
	sql  string
	args []any
}

// cloneSteps são as tabelas filhas que a cópia leva, uma por `INSERT…SELECT` sob o id
// novo. O `TestEveryCharacterTableIsClonedOrSaysWhyNot` as confere contra o schema: uma
// tabela nova que pende da ficha ou do item tem de entrar aqui, ou dizer lá por que não —
// e é lá que mora por que o estado de jogo (dano, efeitos, posturas) não vem.
//
// As que têm carimbo próprio — itens, magias — levam um `now` fresco: a cópia nasce
// agora, e herdar o carimbo do molde faria a mesa dizer que o item entrou na mochila
// antes de o herói existir nela.
func cloneSteps(destID, sourceID int64, now string) []cloneStep {
	return []cloneStep{
		{"races", `INSERT INTO character_races (characterId, race)
			SELECT ?, race FROM character_races WHERE characterId = ?`, []any{destID, sourceID}},
		{"granted powers", `INSERT INTO character_granted_powers (characterId, powerId)
			SELECT ?, powerId FROM character_granted_powers WHERE characterId = ? ORDER BY id`, []any{destID, sourceID}},
		{"expertises", `INSERT INTO character_expertises (characterId, name, attribute, trained, custom)
			SELECT ?, name, attribute, trained, custom FROM character_expertises WHERE characterId = ?`, []any{destID, sourceID}},
		{"items", `INSERT INTO character_items (characterId, catalogId, name, quantity, slots, equipped, improvements, material, createdAt)
			SELECT ?, catalogId, name, quantity, slots, equipped, improvements, material, ? FROM character_items WHERE characterId = ? ORDER BY id`, []any{destID, now, sourceID}},
		// O encanto e a marca de categoria maior moram em tabelas filhas do ITEM. Ver
		// `copiedItemPairs`.
		{"item enchants", `INSERT INTO character_item_enchants (itemId, enchantId)
			SELECT pair.copiedId, enchant.enchantId FROM ` + copiedItemPairs + ` pair
			JOIN character_item_enchants enchant ON enchant.itemId = pair.originalId`, []any{destID, sourceID}},
		{"item enchant choices", `INSERT INTO character_item_enchant_choices (itemId, enchantId, choice)
			SELECT pair.copiedId, chosen.enchantId, chosen.choice FROM ` + copiedItemPairs + ` pair
			JOIN character_item_enchant_choices chosen ON chosen.itemId = pair.originalId`, []any{destID, sourceID}},
		{"oversized weapons", `INSERT INTO character_oversized_weapons (itemId)
			SELECT pair.copiedId FROM ` + copiedItemPairs + ` pair
			JOIN character_oversized_weapons mark ON mark.itemId = pair.originalId`, []any{destID, sourceID}},
		// AS DECISÕES DO JOGADOR SOBRE O ITEM: a escola do tomo hermético, a magia do
		// Harmonizado e a marca de feita por mim, que o Ferreiro e o Cano Raiado leem (p69).
		{"item choices", `INSERT INTO character_item_choices (itemId, choice)
			SELECT pair.copiedId, chosen.choice FROM ` + copiedItemPairs + ` pair
			JOIN character_item_choices chosen ON chosen.itemId = pair.originalId`, []any{destID, sourceID}},
		{"item improvement choices", `INSERT INTO character_item_improvement_choices (itemId, improvementId, choice)
			SELECT pair.copiedId, chosen.improvementId, chosen.choice FROM ` + copiedItemPairs + ` pair
			JOIN character_item_improvement_choices chosen ON chosen.itemId = pair.originalId`, []any{destID, sourceID}},
		{"items made by owner", `INSERT INTO character_item_made_by_owner (itemId)
			SELECT pair.copiedId FROM ` + copiedItemPairs + ` pair
			JOIN character_item_made_by_owner mark ON mark.itemId = pair.originalId`, []any{destID, sourceID}},
		{"weapon doses", `INSERT INTO character_item_doses (itemId, catalogId)
			SELECT pair.copiedId, dose.catalogId FROM ` + copiedItemPairs + ` pair
			JOIN character_item_doses dose ON dose.itemId = pair.originalId ORDER BY dose.id`, []any{destID, sourceID}},
		{"spells", `INSERT INTO character_spells (characterId, catalogSpellId, prepared, learnedAt)
			SELECT ?, catalogSpellId, prepared, ? FROM character_spells WHERE characterId = ?`, []any{destID, now, sourceID}},
		// O HISTÓRICO POR NÍVEL vem junto: é daqui que saem os poderes da ficha, e a cópia
		// tem de poder trocar a escolha de um nível como o original.
		{"level choices", `INSERT INTO character_level_choices (characterId, level, kind, ref, pick, estimated)
			SELECT ?, level, kind, ref, pick, estimated FROM character_level_choices WHERE characterId = ? ORDER BY id`,
			[]any{destID, sourceID}},
		{"picture", `INSERT INTO character_pictures (characterId, pictureId)
			SELECT ?, pictureId FROM character_pictures WHERE characterId = ?`, []any{destID, sourceID}},
		{"piece picture", `INSERT INTO character_piece_pictures (characterId, pictureId, height)
			SELECT ?, pictureId, height FROM character_piece_pictures WHERE characterId = ?`, []any{destID, sourceID}},
		// O treinamento vem com as escolhas: a do poder treinado já é uma delas, e sem ele ficaria órfã.
		{"training", `INSERT INTO character_training (characterId, className, hitPoints, manaPoints, expertises, ability)
			SELECT ?, className, hitPoints, manaPoints, expertises, ability FROM character_training WHERE characterId = ?`,
			[]any{destID, sourceID}},
		{"training to choose", `INSERT INTO character_training_to_choose (characterId, benefits)
			SELECT ?, benefits FROM character_training_to_choose WHERE characterId = ?`,
			[]any{destID, sourceID}},
	}
}
