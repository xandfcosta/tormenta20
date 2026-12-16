package sheet

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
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

// portraitEvery é de quantos em quantos fatos a ficha ganha um retrato: o decisor refaz a ficha lendo no máximo
// isso de fatos depois do último. Medido na ficha mais pesada da semente, cada fato custa ~30 µs a refazer.
const portraitEvery = 50

// CharacterPortrait é a ficha inteira, gravada no MEIO da linha do tempo para refazer a ficha não ter de ler desde o
// começo. Não muda nada nas tabelas: ela é a ficha que os fatos anteriores já deixaram.
type CharacterPortrait struct {
	Rows []db.CharacterRow `json:"rows"`
}

func (CharacterPortrait) FactKind() string { return "character-portrait" }

// wholeSheetFactKinds são os fatos que trazem a ficha inteira: refazer a ficha começa no último deles.
var wholeSheetFactKinds = []string{
	CharacterGenesis{}.FactKind(), CharacterBorn{}.FactKind(), CharacterCopied{}.FactKind(),
	CharacterPortrait{}.FactKind(),
}

// loadCharacterState refaz a ficha do personagem a partir do último fato que a traz inteira, lendo pela transação
// do gesto. O estado vale para UM `record`: depois dele, a linha do tempo andou e o estado ficou para trás.
func loadCharacterState(ctx context.Context, q *sqlcgen.Queries, characterID int64) (CharacterState, error) {
	recorded, err := journal.TimelineFromLastStart(ctx, q, journal.CharacterTimeline(characterID), wholeSheetFactKinds...)
	if err != nil {
		return CharacterState{}, err
	}
	if len(recorded) == 0 {
		return CharacterState{}, fmt.Errorf("a ficha %d não tem linha do tempo para o decisor refazer; ela começa no "+
			"nascimento, na cópia ou na gênese do boot", characterID)
	}
	state := CharacterState{}
	for _, fact := range recorded {
		decoded, err := DecodeCharacterFact(fact.Kind, fact.Payload)
		if err != nil {
			return CharacterState{}, fmt.Errorf("refazer a ficha %d: %w", characterID, err)
		}
		if err := ApplyCharacterFact(&state, decoded, fact.RecordedAt); err != nil {
			return CharacterState{}, fmt.Errorf("refazer a ficha %d no fato %d (%s): %w", characterID, fact.Position,
				fact.Kind, err)
		}
		state.Position = fact.Position
	}
	return state, nil
}

// record grava os fatos que o decisor tirou deste estado. A linha do tempo tem de estar onde o estado parou: se
// outro fato entrou no meio, a decisão foi tomada sobre uma ficha que já não existe, e o gesto recusa.
func (s CharacterState) record(ctx context.Context, q *sqlcgen.Queries, facts ...characterFact) error {
	head, err := journal.FactsIn(ctx, q, journal.CharacterTimeline(s.ID))
	if err != nil {
		return err
	}
	if head != s.Position {
		return fmt.Errorf("a ficha %d foi refeita até o fato %d, e a linha do tempo já está no %d: o fato %s foi "+
			"decidido sobre uma ficha que mudou depois", s.ID, s.Position, head, facts[0].FactKind())
	}
	return recordCharacterFacts(ctx, q, s.ID, facts...)
}

// portrait é a ficha refeita como retrato: as linhas na forma canônica em que o estado as guarda, em ordem de
// tabela e de chave, para o mesmo estado dar sempre o mesmo retrato.
func (s CharacterState) portrait() CharacterPortrait {
	var rows []db.CharacterRow
	for _, table := range slices.Sorted(maps.Keys(s.Rows)) {
		for _, key := range slices.Sorted(maps.Keys(s.Rows[table])) {
			rows = append(rows, db.CharacterRow{
				Table: table, Key: json.RawMessage(key), Row: json.RawMessage(s.Rows[table][key]),
			})
		}
	}
	return CharacterPortrait{Rows: rows}
}

// rowsOf lê as linhas de `table` na ficha refeita no tipo que o sqlc gera para ela, em ordem de chave. A coluna do
// banco (`characterId`) casa com a etiqueta do sqlc (`characterid`) porque o `encoding/json` aceita a grafia sem
// distinguir maiúscula.
func rowsOf[Row any](s CharacterState, table string) ([]Row, error) {
	keys := slices.Sorted(maps.Keys(s.Rows[table]))
	rows := make([]Row, 0, len(keys))
	for _, key := range keys {
		var row Row
		if err := json.Unmarshal([]byte(s.Rows[table][key]), &row); err != nil {
			return nil, fmt.Errorf("ler a linha %s de %s na ficha refeita %d: %w", key, table, s.ID, err)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// WildShapes é a forma selvagem em que o druida está: nenhuma linha fora da forma.
func (s CharacterState) WildShapes() ([]sqlcgen.CharacterWildShape, error) {
	return rowsOf[sqlcgen.CharacterWildShape](s, "character_wild_shape")
}

// Spells é o grimório: as magias que o personagem conhece.
func (s CharacterState) Spells() ([]sqlcgen.CharacterSpell, error) {
	return rowsOf[sqlcgen.CharacterSpell](s, "character_spells")
}

// Expertises são as perícias da ficha, as do livro e as inventadas.
func (s CharacterState) Expertises() ([]sqlcgen.CharacterExpertise, error) {
	return rowsOf[sqlcgen.CharacterExpertise](s, "character_expertises")
}

// GrantedPowers são os poderes concedidos da ficha, na ordem em que foram concedidos (a do id): a chave em texto
// poria o 10 antes do 9.
func (s CharacterState) GrantedPowers() ([]sqlcgen.CharacterGrantedPower, error) {
	powers, err := rowsOf[sqlcgen.CharacterGrantedPower](s, "character_granted_powers")
	slices.SortFunc(powers, func(a, b sqlcgen.CharacterGrantedPower) int { return cmp.Compare(a.ID, b.ID) })
	return powers, err
}
