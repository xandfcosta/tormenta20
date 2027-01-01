package sheet

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// OS FATOS DA FICHA dizem o que aconteceu no jogo — a condição marcada, a forma selvagem desfeita, o dano —, e as tabelas
// da ficha são a projeção deles (ver "O diário" em docs/infra.md). O gesto DECIDE o fato, com o resultado já
// resolvido, e a aplicação só atribui: refazer a linha do tempo não roda regra nenhuma, e mudar a regra amanhã não
// reescreve o passado.
//
// Cada fato diz UMA VEZ o que muda na ficha (`applyTo`), em memória, e não conhece tabela nenhuma: quem grava compara a
// ficha de antes com a de depois e escreve as linhas que mudaram (`character/sheet_tables.go`). A versão da ficha, o
// `UpdatedAt`, pela qual a Mesa e a ficha aberta se relêem, é o carimbo do ENVELOPE do fato (`recordedAt`), e não um
// campo dele: refazer lê a hora do diário, e não pede a de hoje.
//
// Os fatos que trazem a ficha INTEIRA — a gênese, o nascimento, o retrato — não moram aqui: eles guardam as linhas como o
// banco as tem, e são do caso de uso (`character/whole_sheet_facts.go`).

// Fact é um fato como o diário o grava: um nome (`kind`), e o resto vira o `payload` em JSON.
type Fact interface{ FactKind() string }

// characterFact é um fato da ficha: ele sabe o que muda nela.
type characterFact interface {
	Fact
	applyTo(s *CharacterState) error
}

// ConditionMarked é uma condição do livro posta na ficha (p394-395).
type ConditionMarked struct {
	Condition string `json:"condition"`
}

func (ConditionMarked) FactKind() string { return "condition-marked" }

func (f ConditionMarked) applyTo(s *CharacterState) error {
	s.Conditions = with(s.Conditions, f.Condition, strings.Compare)
	return nil
}

// ConditionCleared é uma condição tirada da ficha.
type ConditionCleared struct {
	Condition string `json:"condition"`
}

func (ConditionCleared) FactKind() string { return "condition-cleared" }

func (f ConditionCleared) applyTo(s *CharacterState) error {
	s.Conditions = without(s.Conditions, func(c string) bool { return c == f.Condition })
	return nil
}

// DamageSet é o dano da ficha como ficou depois que o PV ou o PM mudou, pelo funil (`Decision.ApplyToPools`): o PV
// perdido, o PM gasto e quanto do dano é não letal (p236). Zero é ficha intacta, sem linha.
type DamageSet struct {
	HpDamage  int64 `json:"hpDamage"`
	MpSpent   int64 `json:"mpSpent"`
	NonLethal int64 `json:"nonLethal"`
}

func (DamageSet) FactKind() string { return "damage-set" }

func (f DamageSet) applyTo(s *CharacterState) error {
	s.Damage = f
	return nil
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

func (f TempPoolsDrained) applyTo(s *CharacterState) error {
	for _, pool := range f.Rewritten {
		if err := s.changeEffect(pool.EffectID, func(e *ActiveEffect) { e.Modifiers = pool.Modifiers }); err != nil {
			return err
		}
	}
	s.dropEffects(f.Emptied)
	return nil
}

// TempPoolRestored é a poça de uma perda desfeita, com a linha inteira como ficou: a que ainda existia, com o que
// voltou somado, ou a que esvaziara, de volta com o id e o createdAt que tinha.
type TempPoolRestored struct {
	Pool EffectRow `json:"pool"`
}

func (TempPoolRestored) FactKind() string { return "temp-pool-restored" }

func (f TempPoolRestored) applyTo(s *CharacterState) error {
	s.putEffect(f.Pool)
	return nil
}

// characterFactDecoders lê o fato gravado pelo `kind`. Todo `kind` que muda a ficha mora aqui, e o ouro cobra um passo
// de cada um (`TestEveryCharacterFactKindIsInTheGoldenTimeline`).
var characterFactDecoders = map[string]func(json.RawMessage) (any, error){
	ConditionMarked{}.FactKind():        decodeInto[ConditionMarked],
	ConditionCleared{}.FactKind():       decodeInto[ConditionCleared],
	WildShapeReverted{}.FactKind():      decodeInto[WildShapeReverted],
	DamageSet{}.FactKind():              decodeInto[DamageSet],
	TempPoolsDrained{}.FactKind():       decodeInto[TempPoolsDrained],
	TempPoolRestored{}.FactKind():       decodeInto[TempPoolRestored],
	EffectApplied{}.FactKind():          decodeInto[EffectApplied],
	EffectChargesSet{}.FactKind():       decodeInto[EffectChargesSet],
	PartnerDismissed{}.FactKind():       decodeInto[PartnerDismissed],
	PartnerHelpSet{}.FactKind():         decodeInto[PartnerHelpSet],
	PartnerLent{}.FactKind():            decodeInto[PartnerLent],
	PartnersReturned{}.FactKind():       decodeInto[PartnersReturned],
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
	PictureSet{}.FactKind():             decodeInto[PictureSet],
	PiecePictureSet{}.FactKind():        decodeInto[PiecePictureSet],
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
	TrainingReceived{}.FactKind():       decodeInto[TrainingReceived],
	TrainingUndone{}.FactKind():         decodeInto[TrainingUndone],
	TrainingLost{}.FactKind():           decodeInto[TrainingLost],
	TrainingCarried{}.FactKind():        decodeInto[TrainingCarried],
	CampaignLeft{}.FactKind():           decodeInto[CampaignLeft],
}

// CharacterFactKinds são os `kind` de todos os fatos daqui, em ordem alfabética.
func CharacterFactKinds() []string { return slices.Sorted(maps.Keys(characterFactDecoders)) }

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

// ApplyCharacterFact aplica à ficha um fato gravado em `recordedAt`, que passa a ser a versão dela.
//
//	err := sheet.ApplyCharacterFact(state, sheet.TibarSet{Tibar: 40}, recordedAt)
func ApplyCharacterFact(state *CharacterState, fact any, recordedAt string) error {
	change, ok := fact.(characterFact)
	if !ok {
		return fmt.Errorf("o fato %T não é da ficha", fact)
	}
	if err := change.applyTo(state); err != nil {
		return fmt.Errorf("aplicar o fato %s: %w", change.FactKind(), err)
	}
	state.UpdatedAt = recordedAt
	return nil
}
