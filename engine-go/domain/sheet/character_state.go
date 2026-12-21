package sheet

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// O DECISOR DECIDE SOBRE A FICHA REFEITA DA LINHA DO TEMPO, e não sobre as tabelas: as tabelas são a projeção, e
// existem para a leitura desenhar a ficha. A ficha refeita parte do último fato que traz a ficha inteira — a gênese,
// o nascimento, a cópia ou o RETRATO — e aplica os que vieram depois, pelo mesmo `rowChangesOf` que grava as tabelas.
//
// Por que não ler as tabelas, que dão o mesmo resultado e custam um tempo constante: a decisão que lê a projeção
// decide sobre uma cópia, e uma gravação por fora dela (ou um defeito no projetor) passaria a mandar no fato
// seguinte. Lendo a linha do tempo, o que vale é o que o diário diz.

// CharacterPortrait é a ficha inteira, gravada no MEIO da linha do tempo para refazer a ficha não ter de ler desde o
// começo. Não muda nada nas tabelas: ela é a ficha que os fatos anteriores já deixaram.
type CharacterPortrait struct {
	Rows []db.Row `json:"rows"`
}

func (CharacterPortrait) FactKind() string { return "character-portrait" }

// wholeSheetFactKinds são os fatos que trazem a ficha inteira: refazer a ficha começa no último deles.
var wholeSheetFactKinds = []string{
	CharacterGenesis{}.FactKind(), CharacterBorn{}.FactKind(), CharacterCopied{}.FactKind(),
	CharacterPortrait{}.FactKind(), CharacterMigrated{}.FactKind(),
}

// sheetRecorder é o registro da linha do tempo da ficha (`journal.Recorder`): o que é só da ficha — como ela
// começa, como se lê, se aplica e se projeta um fato dela — e o resto é o mesmo da campanha. Todo decisor de um
// gesto age sobre a ficha que o primeiro refez (`sheetRecorder.Load`), que o registro mantém em dia a cada fato
// gravado; quem garante que ela é a atual é a transação, que põe um gesto atrás do outro, e a gravação confere a
// posição que ela viu (ADR 0015) para o dia em que a decisão sair da transação.
var sheetRecorder = journal.Recorder[*CharacterState]{
	What:       "a ficha",
	StartedBy:  "o nascimento, a cópia ou a gênese do boot",
	Timeline:   journal.CharacterTimeline,
	StartKinds: wholeSheetFactKinds,
	New:        func() *CharacterState { return &CharacterState{} },
	Decode:     DecodeCharacterFact,
	Apply:      ApplyCharacterFact,
	Project:    projectCharacterFact,
	Portrait:   func(s *CharacterState) journal.Fact { return s.portrait() },
}

// projectCharacterFact grava nas tabelas da ficha o fato que muda linhas, pela transação do gesto. O fato de ficha
// inteira não se projeta: as tabelas já são ele.
func projectCharacterFact(ctx context.Context, tx sqlcgen.DBTX, characterID int64, fact journal.Fact,
	recordedAt string,
) error {
	changed, projects := fact.(characterFact)
	if !projects {
		return nil
	}
	return db.SheetRows.Write(ctx, tx, rowChangesOf(changed, characterID, recordedAt)...)
}

// portrait é a ficha refeita como retrato, na forma canônica em que o estado a guarda (`db.RowState.Snapshot`).
func (s *CharacterState) portrait() CharacterPortrait {
	return CharacterPortrait{Rows: s.Snapshot()}
}

// rowsOf lê as linhas de `table` na ficha refeita (`db.RowsOf`), dizendo de qual ficha na recusa.
func rowsOf[Row any](s *CharacterState, table string) ([]Row, error) {
	rows, err := db.RowsOf[Row](&s.RowState, table)
	if err != nil {
		return nil, fmt.Errorf("na ficha refeita %d: %w", s.ID, err)
	}
	return rows, nil
}

// WildShapes é a forma selvagem em que o druida está: nenhuma linha fora da forma.
func (s *CharacterState) WildShapes() ([]sqlcgen.CharacterWildShape, error) {
	return rowsOf[sqlcgen.CharacterWildShape](s, "character_wild_shape")
}

// Spells é o grimório: as magias que o personagem conhece.
func (s *CharacterState) Spells() ([]sqlcgen.CharacterSpell, error) {
	return rowsOf[sqlcgen.CharacterSpell](s, "character_spells")
}

// Expertises são as perícias da ficha, as do livro e as inventadas.
func (s *CharacterState) Expertises() ([]sqlcgen.CharacterExpertise, error) {
	return rowsOf[sqlcgen.CharacterExpertise](s, "character_expertises")
}

// GrantedPowers são os poderes concedidos da ficha, na ordem em que foram concedidos (a do id): a chave em texto
// poria o 10 antes do 9.
func (s *CharacterState) GrantedPowers() ([]sqlcgen.CharacterGrantedPower, error) {
	powers, err := rowsOf[sqlcgen.CharacterGrantedPower](s, "character_granted_powers")
	slices.SortFunc(powers, func(a, b sqlcgen.CharacterGrantedPower) int { return cmp.Compare(a.ID, b.ID) })
	return powers, err
}

// LevelChoices são as escolhas de nível da ficha, na ordem do id, como a ficha as lê.
func (s *CharacterState) LevelChoices() ([]sqlcgen.CharacterLevelChoice, error) {
	choices, err := rowsOf[sqlcgen.CharacterLevelChoice](s, "character_level_choices")
	slices.SortFunc(choices, func(a, b sqlcgen.CharacterLevelChoice) int { return cmp.Compare(a.ID, b.ID) })
	return choices, err
}

// ActiveConditions são as condições do livro postas na ficha, pelo id do catálogo, em ordem dele (a da chave).
func (s *CharacterState) ActiveConditions() ([]string, error) {
	rows, err := rowsOf[sqlcgen.CharacterActiveCondition](s, "character_active_conditions")
	conditions := make([]string, len(rows))
	for i, row := range rows {
		conditions[i] = row.Conditionid
	}
	return conditions, err
}

// ConditionalsOn são os situacionais ligados na ficha, em ordem da chave deles.
func (s *CharacterState) ConditionalsOn() ([]string, error) {
	rows, err := rowsOf[sqlcgen.CharacterConditional](s, "character_conditionals")
	on := make([]string, len(rows))
	for i, row := range rows {
		on[i] = row.Conditionalid
	}
	return on, err
}

// PowerUses são as contas de uso dos poderes, por poder e duração (a ordem da chave).
func (s *CharacterState) PowerUses() ([]sqlcgen.CharacterPowerUse, error) {
	return rowsOf[sqlcgen.CharacterPowerUse](s, "character_power_uses")
}

// StandingStances são as posturas em pé, pelo ID, em ordem dele.
func (s *CharacterState) StandingStances() ([]string, error) {
	rows, err := rowsOf[sqlcgen.CharacterStance](s, "character_stances")
	ids := make([]string, len(rows))
	for i, row := range rows {
		ids[i] = row.Powerid
	}
	return ids, err
}

// ActiveEffects são os efeitos ativos da ficha, na ordem do id, na forma que as poças e os decisores dos efeitos
// leem.
func (s *CharacterState) ActiveEffects() ([]sqlcgen.ListActiveEffectsByCharacterRow, error) {
	effects, err := rowsOf[sqlcgen.ListActiveEffectsByCharacterRow](s, "active_effects")
	slices.SortFunc(effects, func(a, b sqlcgen.ListActiveEffectsByCharacterRow) int { return cmp.Compare(a.ID, b.ID) })
	return effects, err
}

// activeEffectsOf são os efeitos ativos da ficha refeita do personagem: as poças temporárias que o gasto e a
// perda drenam, e que o desfazer devolve.
func activeEffectsOf(
	ctx context.Context, q *sqlcgen.Queries, characterID int64,
) ([]sqlcgen.ListActiveEffectsByCharacterRow, error) {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return nil, err
	}
	return state.ActiveEffects()
}

// Riding é a montaria em que o personagem está: nenhuma linha a pé.
func (s *CharacterState) Riding() ([]sqlcgen.CharacterRiding, error) {
	return rowsOf[sqlcgen.CharacterRiding](s, "character_riding")
}

// item é a linha do item `itemID` na ficha refeita; o que não está nela recusa.
func (s *CharacterState) item(itemID int64) (sqlcgen.CharacterItem, error) {
	items, err := rowsOf[sqlcgen.CharacterItem](s, "character_items")
	if err != nil {
		return sqlcgen.CharacterItem{}, err
	}
	for _, item := range items {
		if item.ID == itemID {
			return item, nil
		}
	}
	return sqlcgen.CharacterItem{}, fmt.Errorf("o item %d não está na ficha refeita %d", itemID, s.ID)
}

// damage é o dano gravado; a linha ausente é um par de zeros, que é o que "intacto" quer dizer.
func (s *CharacterState) damage() (sqlcgen.CharacterDamage, error) {
	rows, err := rowsOf[sqlcgen.CharacterDamage](s, "character_damage")
	if err != nil || len(rows) == 0 {
		return sqlcgen.CharacterDamage{}, err
	}
	return rows[0], nil
}

// nonLethal é a parcela não letal do dano; a linha ausente é zero, como no dano.
func (s *CharacterState) nonLethal() (int64, error) {
	rows, err := rowsOf[sqlcgen.CharacterNonlethalDamage](s, "character_nonlethal_damage")
	if err != nil || len(rows) == 0 {
		return 0, err
	}
	return rows[0].Amount, nil
}

// character é a linha de `characters` da ficha refeita; a ficha refeita sem ela, ou com duas, recusa.
func (s *CharacterState) character() (sqlcgen.Character, error) {
	rows, err := rowsOf[sqlcgen.Character](s, "characters")
	if err != nil {
		return sqlcgen.Character{}, err
	}
	if len(rows) != 1 {
		return sqlcgen.Character{}, fmt.Errorf("a ficha refeita %d tem %d linhas em characters, e não uma", s.ID, len(rows))
	}
	return rows[0], nil
}
