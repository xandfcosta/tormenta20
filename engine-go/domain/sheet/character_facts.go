package sheet

import (
	"encoding/json"
	"fmt"
	"maps"

	"t20engine/infra/db"
	"t20engine/infra/journal"
)

// OS FATOS DA FICHA dizem o que aconteceu no jogo — a condição marcada, a forma selvagem desfeita, o dano —, e as tabelas
// da ficha são a projeção deles (ver "O diário" em docs/infra.md). O gesto DECIDE o fato, com o resultado já
// resolvido, e a aplicação só atribui: refazer a linha do tempo não roda regra nenhuma, e mudar a regra amanhã não
// reescreve o passado.
//
// Cada fato diz UMA VEZ o que muda nas linhas (`rowChanges`), como dado, e as duas aplicações leem a mesma lista:
// a projeção nas tabelas (`db.WriteCharacterRows`) e a ficha refeita (`ApplyCharacterFact`). A versão da ficha,
// `characters.updatedAt`, pela qual a Mesa e a ficha aberta se relêem, é o carimbo do ENVELOPE do fato
// (`recordedAt`), e não um campo dele: refazer lê a hora do diário, e não pede a de hoje.

// characterFact é um fato da ficha depois da gênese: ele sabe o que muda nas linhas do personagem `id`.
type characterFact interface {
	journal.Fact
	rowChanges(id int64) []db.RowChange
}

// CharacterGenesis é a ficha do personagem como estava quando a linha do tempo dele começou: todas as linhas das
// tabelas da ficha. É a da ficha que nasceu antes do diário, gravada no primeiro fato dela.
type CharacterGenesis struct {
	Rows []db.CharacterRow `json:"rows"`
}

func (CharacterGenesis) FactKind() string { return "character-genesis" }

// CharacterBorn é a ficha que acabou de nascer, inteira, lida de volta no gesto que a criou. No replay, é gênese.
type CharacterBorn struct {
	Rows []db.CharacterRow `json:"rows"`
}

func (CharacterBorn) FactKind() string { return "character-born" }

// CharacterCopied é a ficha copiada ao entrar na campanha, inteira, lida de volta no gesto que a copiou. A linha de
// `characters` diz de qual ela veio (`sourceCharacterId`). No replay, é gênese.
type CharacterCopied struct {
	Rows []db.CharacterRow `json:"rows"`
}

func (CharacterCopied) FactKind() string { return "character-copied" }

// startingRows são as linhas do fato que começa a linha do tempo, e nada no fato que não a começa.
func startingRows(fact any) ([]db.CharacterRow, bool) {
	switch start := fact.(type) {
	case CharacterGenesis:
		return start.Rows, true
	case CharacterBorn:
		return start.Rows, true
	case CharacterCopied:
		return start.Rows, true
	case CharacterPortrait:
		return start.Rows, true
	case CharacterMigrated:
		return start.Rows, true
	}
	return nil, false
}

// ConditionMarked é uma condição do livro posta na ficha (p394-395).
type ConditionMarked struct {
	Condition string `json:"condition"`
}

func (ConditionMarked) FactKind() string { return "condition-marked" }

func (f ConditionMarked) rowChanges(id int64) []db.RowChange {
	return []db.RowChange{db.PutRow("character_active_conditions",
		map[string]any{"characterId": id, "conditionId": f.Condition}, "characterId", "conditionId")}
}

// ConditionCleared é uma condição tirada da ficha.
type ConditionCleared struct {
	Condition string `json:"condition"`
}

func (ConditionCleared) FactKind() string { return "condition-cleared" }

func (f ConditionCleared) rowChanges(id int64) []db.RowChange {
	return []db.RowChange{db.DeleteRow("character_active_conditions",
		map[string]any{"characterId": id, "conditionId": f.Condition})}
}

// DamageSet é o dano da ficha como ficou depois que o PV ou o PM mudou, pelo funil (`ApplyToLoadedPools`): o PV
// perdido, o PM gasto e quanto do dano é não letal (p236). Zero é ficha intacta, sem linha.
type DamageSet struct {
	HpDamage  int64 `json:"hpDamage"`
	MpSpent   int64 `json:"mpSpent"`
	NonLethal int64 `json:"nonLethal"`
}

func (DamageSet) FactKind() string { return "damage-set" }

func (f DamageSet) rowChanges(id int64) []db.RowChange {
	key := map[string]any{"characterId": id}
	damage := db.DeleteRow("character_damage", key)
	if f.HpDamage != 0 || f.MpSpent != 0 {
		damage = db.PutRow("character_damage",
			map[string]any{"characterId": id, "hpDamage": f.HpDamage, "mpSpent": f.MpSpent}, "characterId")
	}
	nonLethal := db.DeleteRow("character_nonlethal_damage", key)
	if f.NonLethal > 0 {
		nonLethal = db.PutRow("character_nonlethal_damage",
			map[string]any{"characterId": id, "amount": f.NonLethal}, "characterId")
	}
	return []db.RowChange{damage, nonLethal}
}

// TempPoolsDrained é o que uma perda fez com as poças temporárias, que pagam primeiro (p106): as que sobraram,
// com os modificadores como ficaram, e as que esvaziaram, que saem da ficha.
type TempPoolsDrained struct {
	Rewritten []RewrittenPool `json:"rewritten,omitempty"`
	Emptied   []int64         `json:"emptied,omitempty"`
}

// RewrittenPool é uma poça que sobrou de uma perda, com os modificadores como ficaram.
type RewrittenPool struct {
	EffectID  int64  `json:"effectId"`
	Modifiers string `json:"modifiers"`
}

func (TempPoolsDrained) FactKind() string { return "temp-pools-drained" }

func (f TempPoolsDrained) rowChanges(int64) []db.RowChange {
	var changes []db.RowChange
	for _, pool := range f.Rewritten {
		changes = append(changes, db.PatchRow("active_effects", map[string]any{"id": pool.EffectID},
			map[string]any{"modifiers": pool.Modifiers}))
	}
	for _, effectID := range f.Emptied {
		changes = append(changes, db.DeleteRow("active_effects", map[string]any{"id": effectID}))
	}
	return changes
}

// TempPoolRestored é a poça de uma perda desfeita, com a linha inteira como ficou: a que ainda existia, com o que
// voltou somado, ou a que esvaziara, de volta com o id e o createdAt que tinha.
type TempPoolRestored struct {
	Pool EffectRow `json:"pool"`
}

func (TempPoolRestored) FactKind() string { return "temp-pool-restored" }

func (f TempPoolRestored) rowChanges(id int64) []db.RowChange { return []db.RowChange{f.Pool.put(id)} }

// rowChangesOf é tudo o que o fato muda na ficha do personagem `id`: as linhas dele e a versão da ficha, com o
// carimbo do envelope. É a lista que as duas aplicações leem.
func rowChangesOf(fact characterFact, id int64, recordedAt string) []db.RowChange {
	return append(fact.rowChanges(id),
		db.PatchRow("characters", map[string]any{"id": id}, map[string]any{"updatedAt": recordedAt}))
}

// characterFactDecoders lê o fato gravado pelo `kind`. Todo `kind` da ficha mora aqui, e o ouro cobra um passo
// de cada um (`TestEveryCharacterFactKindIsInTheGoldenTimeline`).
var characterFactDecoders = map[string]func(json.RawMessage) (any, error){
	CharacterBorn{}.FactKind():          decodeInto[CharacterBorn],
	CharacterCopied{}.FactKind():        decodeInto[CharacterCopied],
	CharacterGenesis{}.FactKind():       decodeInto[CharacterGenesis],
	CharacterPortrait{}.FactKind():      decodeInto[CharacterPortrait],
	CharacterMigrated{}.FactKind():      decodeInto[CharacterMigrated],
	ConditionMarked{}.FactKind():        decodeInto[ConditionMarked],
	ConditionCleared{}.FactKind():       decodeInto[ConditionCleared],
	WildShapeReverted{}.FactKind():      decodeInto[WildShapeReverted],
	DamageSet{}.FactKind():              decodeInto[DamageSet],
	TempPoolsDrained{}.FactKind():       decodeInto[TempPoolsDrained],
	TempPoolRestored{}.FactKind():       decodeInto[TempPoolRestored],
	EffectApplied{}.FactKind():          decodeInto[EffectApplied],
	EffectChargesSet{}.FactKind():       decodeInto[EffectChargesSet],
	EffectsEnded{}.FactKind():           decodeInto[EffectsEnded],
	EffectsExpired{}.FactKind():         decodeInto[EffectsExpired],
	Mounted{}.FactKind():                decodeInto[Mounted],
	Dismounted{}.FactKind():             decodeInto[Dismounted],
	ConditionalTurnedOn{}.FactKind():    decodeInto[ConditionalTurnedOn],
	ConditionalTurnedOff{}.FactKind():   decodeInto[ConditionalTurnedOff],
	ConditionalsExpired{}.FactKind():    decodeInto[ConditionalsExpired],
	PowerUsed{}.FactKind():              decodeInto[PowerUsed],
	PowerUsesReset{}.FactKind():         decodeInto[PowerUsesReset],
	StanceEntered{}.FactKind():          decodeInto[StanceEntered],
	StanceLeft{}.FactKind():             decodeInto[StanceLeft],
	ItemAdded{}.FactKind():              decodeInto[ItemAdded],
	ItemQuantitySet{}.FactKind():        decodeInto[ItemQuantitySet],
	ItemEdited{}.FactKind():             decodeInto[ItemEdited],
	ItemEquipped{}.FactKind():           decodeInto[ItemEquipped],
	ItemImproved{}.FactKind():           decodeInto[ItemImproved],
	ItemEnchanted{}.FactKind():          decodeInto[ItemEnchanted],
	ItemResized{}.FactKind():            decodeInto[ItemResized],
	ItemChoiceSet{}.FactKind():          decodeInto[ItemChoiceSet],
	ImprovementChoiceSet{}.FactKind():   decodeInto[ImprovementChoiceSet],
	ItemMadeByOwner{}.FactKind():        decodeInto[ItemMadeByOwner],
	DoseLoaded{}.FactKind():             decodeInto[DoseLoaded],
	DoseSpent{}.FactKind():              decodeInto[DoseSpent],
	DoseReturned{}.FactKind():           decodeInto[DoseReturned],
	ItemRemoved{}.FactKind():            decodeInto[ItemRemoved],
	AttributesSet{}.FactKind():          decodeInto[AttributesSet],
	TibarSet{}.FactKind():               decodeInto[TibarSet],
	ProficienciesSet{}.FactKind():       decodeInto[ProficienciesSet],
	SheetChoicesSet{}.FactKind():        decodeInto[SheetChoicesSet],
	ClassEntered{}.FactKind():           decodeInto[ClassEntered],
	ClassLeft{}.FactKind():              decodeInto[ClassLeft],
	ClassLevelSet{}.FactKind():          decodeInto[ClassLevelSet],
	LevelLowered{}.FactKind():           decodeInto[LevelLowered],
	LevelChoiceSwapped{}.FactKind():     decodeInto[LevelChoiceSwapped],
	PowerChoicesSet{}.FactKind():        decodeInto[PowerChoicesSet],
	LevelChoicesPlaced{}.FactKind():     decodeInto[LevelChoicesPlaced],
	WildShapeTaken{}.FactKind():         decodeInto[WildShapeTaken],
	WildShapeLeft{}.FactKind():          decodeInto[WildShapeLeft],
	GrantedPowersSet{}.FactKind():       decodeInto[GrantedPowersSet],
	SpellLearned{}.FactKind():           decodeInto[SpellLearned],
	SpellForgotten{}.FactKind():         decodeInto[SpellForgotten],
	SpellMemorized{}.FactKind():         decodeInto[SpellMemorized],
	ExpertiseTrainingSet{}.FactKind():   decodeInto[ExpertiseTrainingSet],
	ExpertiseAttributeSet{}.FactKind():  decodeInto[ExpertiseAttributeSet],
	CustomExpertiseAdded{}.FactKind():   decodeInto[CustomExpertiseAdded],
	CustomExpertiseRemoved{}.FactKind(): decodeInto[CustomExpertiseRemoved],
	StancesDropped{}.FactKind():         decodeInto[StancesDropped],
}

func decodeInto[F any](payload json.RawMessage) (any, error) {
	var fact F
	err := json.Unmarshal(payload, &fact)
	return fact, err
}

// DecodeCharacterFact lê um fato da ficha como o diário o guarda.
func DecodeCharacterFact(kind string, payload json.RawMessage) (any, error) {
	decode, known := characterFactDecoders[kind]
	if !known {
		return nil, fmt.Errorf("o fato %q não é da ficha; os da ficha são os do characterFactDecoders", kind)
	}
	fact, err := decode(payload)
	if err != nil {
		return nil, fmt.Errorf("ler o fato %s (%s): %w", kind, payload, err)
	}
	return fact, nil
}

// CharacterState é a ficha refeita da linha do tempo: as linhas de cada tabela, pela chave. A chave e a linha
// estão na forma CANÔNICA do JSON (as colunas em ordem alfabética), para a ficha refeita e a lida do banco se
// compararem pelo conteúdo, e não pela ordem em que alguém escreveu as colunas. `Position` é o último fato que a
// ficha do gesto já tem (`loadCharacterState`, `follow`): é por ela que o retrato sabe quando sai. Quem refaz por
// outro caminho não precisa dela.
type CharacterState struct {
	ID       int64
	Position int64
	Rows     map[string]map[string]string
}

// ApplyCharacterFact aplica à ficha refeita um fato gravado em `recordedAt`, pelas mesmas mudanças de linha que a
// projeção grava nas tabelas (`rowChangesOf`).
func ApplyCharacterFact(state *CharacterState, fact any, recordedAt string) error {
	if rows, starts := startingRows(fact); starts {
		state.Rows = map[string]map[string]string{}
		for _, row := range rows {
			key, err := canonicalJSON(row.Key)
			if err != nil {
				return err
			}
			body, err := canonicalJSON(row.Row)
			if err != nil {
				return err
			}
			state.put(row.Table, key, body)
		}
		return state.idFromGenesis()
	}
	changed, ok := fact.(characterFact)
	if !ok {
		return fmt.Errorf("o fato %T não é da ficha", fact)
	}
	for _, change := range rowChangesOf(changed, state.ID, recordedAt) {
		if err := state.apply(change); err != nil {
			return fmt.Errorf("aplicar o fato %s: %w", changed.FactKind(), err)
		}
	}
	return nil
}

func (s *CharacterState) put(table, key, row string) {
	if s.Rows[table] == nil {
		s.Rows[table] = map[string]string{}
	}
	s.Rows[table][key] = row
}

// apply é a mudança de linha na ficha refeita, como o `db.WriteCharacterRows` a faz nas tabelas.
func (s *CharacterState) apply(change db.RowChange) error {
	key := canonicalRow(change.Key)
	switch change.Op {
	case db.RowPut:
		s.put(change.Table, key, canonicalRow(change.Columns))
	case db.RowPatch:
		stored, exists := s.Rows[change.Table][key]
		if !exists {
			return fmt.Errorf("a linha %s de %s não existe na ficha refeita", key, change.Table)
		}
		var row map[string]any
		if err := json.Unmarshal([]byte(stored), &row); err != nil {
			return fmt.Errorf("ler a linha %s de %s na ficha refeita: %w", key, change.Table, err)
		}
		maps.Copy(row, change.Columns)
		s.put(change.Table, key, canonicalRow(row))
	case db.RowDelete:
		delete(s.Rows[change.Table], key)
	case db.RowDeleteWhere:
		for rowKey, stored := range s.Rows[change.Table] {
			var row map[string]any
			if err := json.Unmarshal([]byte(stored), &row); err != nil {
				return fmt.Errorf("ler a linha %s de %s na ficha refeita: %w", rowKey, change.Table, err)
			}
			matches := true
			for column, value := range change.Key {
				// Pela forma em JSON, para o 5 do fato casar com o 5 lido da linha.
				matches = matches && canonicalRow(map[string]any{"v": value}) == canonicalRow(map[string]any{"v": row[column]})
			}
			if matches {
				delete(s.Rows[change.Table], rowKey)
			}
		}
	default:
		return fmt.Errorf("a mudança %d da linha %s de %s não é RowPut, RowPatch, RowDelete nem RowDeleteWhere",
			change.Op, key, change.Table)
	}
	return nil
}

// idFromGenesis acha o personagem na linha de `characters` da gênese: é por ele que os fatos seguintes montam a
// chave das linhas que gravam.
func (s *CharacterState) idFromGenesis() error {
	for key := range s.Rows["characters"] {
		var id struct {
			ID int64 `json:"id"`
		}
		if err := json.Unmarshal([]byte(key), &id); err != nil {
			return fmt.Errorf("ler a chave %s da ficha: %w", key, err)
		}
		s.ID = id.ID
		return nil
	}
	return fmt.Errorf("a gênese da ficha não tem a linha de characters")
}

// canonicalJSON reescreve um objeto JSON com as chaves em ordem alfabética, que é a forma do `json.Marshal` de
// um mapa.
func canonicalJSON(raw json.RawMessage) (string, error) {
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", fmt.Errorf("ler a linha %s: %w", raw, err)
	}
	body, err := json.Marshal(value)
	return string(body), err
}

// canonicalRow é a chave ou a linha de uma mudança, na forma do `canonicalJSON`. O mapa de texto e número não tem
// o que falhar ao virar JSON.
func canonicalRow(columns map[string]any) string {
	body, _ := json.Marshal(columns)
	return string(body)
}
