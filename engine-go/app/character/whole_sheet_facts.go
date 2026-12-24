package character

import (
	"encoding/json"
	"fmt"

	"t20engine/domain/sheet"
	"t20engine/infra/db"
	"t20engine/infra/journal"
)

// OS FATOS QUE TRAZEM A FICHA INTEIRA: a gênese, o nascimento, a cópia, a migração e o retrato. Eles guardam as linhas
// como as tabelas as tinham, e por isso moram aqui, e não com os fatos do domínio (`sheet`), que não conhecem tabela.
// Refazer a ficha começa no último deles.
//
// O payload deles é contrato: a linha do tempo gravada ontem se refaz com o código de hoje.

// CharacterGenesis é a ficha do personagem como estava quando a linha do tempo dele começou: todas as linhas das
// tabelas da ficha. É a da ficha que nasceu antes do diário, gravada no primeiro fato dela.
type CharacterGenesis struct {
	Rows []db.Row `json:"rows"`
}

func (CharacterGenesis) FactKind() string { return "character-genesis" }

// CharacterBorn é a ficha que acabou de nascer, inteira, lida de volta no gesto que a criou. No replay, é gênese.
type CharacterBorn struct {
	Rows []db.Row `json:"rows"`
}

func (CharacterBorn) FactKind() string { return "character-born" }

// CharacterCopied é a ficha copiada ao entrar na campanha, inteira, lida de volta no gesto que a copiou. A linha de
// `characters` diz de qual ela veio (`sourceCharacterId`). No replay, é gênese.
type CharacterCopied struct {
	Rows []db.Row `json:"rows"`
}

func (CharacterCopied) FactKind() string { return "character-copied" }

// CharacterMigrated é a ficha inteira como uma migração de dados a deixou, lida das tabelas e gravada no meio da
// linha do tempo (ver GLOSSARY, **migração da ficha**). Não muda nada nas tabelas: ela é o que as tabelas já têm.
type CharacterMigrated struct {
	Rows []db.Row `json:"rows"`
}

func (CharacterMigrated) FactKind() string { return "character-migrated" }

// CharacterPortrait é a ficha inteira, gravada no MEIO da linha do tempo para refazer a ficha não ter de ler desde o
// começo. Não muda nada nas tabelas: ela é a ficha que os fatos anteriores já deixaram.
type CharacterPortrait struct {
	Rows []db.Row `json:"rows"`
}

func (CharacterPortrait) FactKind() string { return "character-portrait" }

// WholeSheetFactKinds são os `kind` dos fatos que trazem a ficha inteira.
var WholeSheetFactKinds = []string{
	CharacterGenesis{}.FactKind(), CharacterBorn{}.FactKind(), CharacterCopied{}.FactKind(),
	CharacterPortrait{}.FactKind(), CharacterMigrated{}.FactKind(),
}

// wholeSheetIn são as linhas do fato que traz a ficha inteira, e `false` no que só a muda.
func wholeSheetIn(fact any) ([]db.Row, bool) {
	switch whole := fact.(type) {
	case CharacterGenesis:
		return whole.Rows, true
	case CharacterBorn:
		return whole.Rows, true
	case CharacterCopied:
		return whole.Rows, true
	case CharacterPortrait:
		return whole.Rows, true
	case CharacterMigrated:
		return whole.Rows, true
	}
	return nil, false
}

// RebuiltSheet é a ficha refeita da linha do tempo, com a posição dela que já tem (`journal.Seen`), que a gravação
// confere.
type RebuiltSheet struct {
	*sheet.CharacterState
	journal.Seen
}

// NewRebuiltSheet é a ficha antes do primeiro fato.
func NewRebuiltSheet() *RebuiltSheet { return &RebuiltSheet{CharacterState: &sheet.CharacterState{}} }

// wholeSheetDecoders lê o fato de ficha inteira pelo `kind`.
var wholeSheetDecoders = map[string]func(json.RawMessage) (any, error){
	CharacterGenesis{}.FactKind():  decodeWholeSheet[CharacterGenesis],
	CharacterBorn{}.FactKind():     decodeWholeSheet[CharacterBorn],
	CharacterCopied{}.FactKind():   decodeWholeSheet[CharacterCopied],
	CharacterPortrait{}.FactKind(): decodeWholeSheet[CharacterPortrait],
	CharacterMigrated{}.FactKind(): decodeWholeSheet[CharacterMigrated],
}

func decodeWholeSheet[F any](payload json.RawMessage) (any, error) {
	var fact F
	if err := json.Unmarshal(payload, &fact); err != nil {
		return nil, fmt.Errorf("ler o fato de ficha inteira %T: %w", fact, err)
	}
	return fact, nil
}

// DecodeSheetFact lê um fato da linha do tempo da ficha como o diário o guarda.
func DecodeSheetFact(kind string, payload json.RawMessage) (any, error) {
	if decode, whole := wholeSheetDecoders[kind]; whole {
		return decode(payload)
	}
	return sheet.DecodeCharacterFact(kind, payload)
}

// ApplySheetFact aplica à ficha refeita um fato gravado em `recordedAt`: o que traz a ficha inteira a troca, e o que a
// muda é do domínio (`sheet.ApplyCharacterFact`).
func ApplySheetFact(rebuilt *RebuiltSheet, fact any, recordedAt string) error {
	rows, whole := wholeSheetIn(fact)
	if !whole {
		return sheet.ApplyCharacterFact(rebuilt.CharacterState, fact, recordedAt)
	}
	state, err := sheetFromRows(rows)
	if err != nil {
		return fmt.Errorf("refazer a ficha do fato %T: %w", fact, err)
	}
	*rebuilt.CharacterState = *state
	return nil
}
