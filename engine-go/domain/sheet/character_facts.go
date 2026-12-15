package sheet

import (
	"encoding/json"
	"fmt"

	"t20engine/infra/db"
)

// OS FATOS DA FICHA dizem o que aconteceu no jogo — a condição marcada, a forma selvagem desfeita, o dano —, e as tabelas
// da ficha são a projeção deles (ver "O diário" em docs/infra.md). O gesto DECIDE o fato, com o resultado já
// resolvido, e a aplicação só atribui: refazer a linha do tempo não roda regra nenhuma, e mudar a regra amanhã não
// reescreve o passado.
//
// O `at` de cada fato é o carimbo que a aplicação grava em `characters.updatedAt`, a versão da ficha pela qual a
// Mesa e a ficha aberta se relêem. Ele é resultado do gesto, como o dado rolado: refazer não pode pedir a hora de
// hoje.

// CharacterGenesis é a ficha do personagem como estava quando a linha do tempo dele começou: todas as linhas das
// tabelas da ficha.
type CharacterGenesis struct {
	Rows []db.CharacterRow `json:"rows"`
}

func (CharacterGenesis) FactKind() string { return "character-genesis" }

// ConditionMarked é uma condição do livro posta na ficha (p394-395).
type ConditionMarked struct {
	Condition string `json:"condition"`
	At        string `json:"at"`
}

func (ConditionMarked) FactKind() string { return "condition-marked" }

// ConditionCleared é uma condição tirada da ficha.
type ConditionCleared struct {
	Condition string `json:"condition"`
	At        string `json:"at"`
}

func (ConditionCleared) FactKind() string { return "condition-cleared" }

// WildShapeReverted é a forma selvagem desfeita: o druida que cai inconsciente volta à forma dele (p62-63).
type WildShapeReverted struct {
	At string `json:"at"`
}

func (WildShapeReverted) FactKind() string { return "wild-shape-reverted" }

// DamageSet é o dano da ficha como ficou depois que o PV ou o PM mudou, pelo funil (`ApplyToLoadedPools`): o PV
// perdido, o PM gasto e quanto do dano é não letal (p236). Zero é ficha intacta, sem linha.
type DamageSet struct {
	HpDamage  int64  `json:"hpDamage"`
	MpSpent   int64  `json:"mpSpent"`
	NonLethal int64  `json:"nonLethal"`
	At        string `json:"at"`
}

func (DamageSet) FactKind() string { return "damage-set" }

// TempPoolsDrained é o que uma perda fez com as poças temporárias, que pagam primeiro (p106): as que sobraram,
// com os modificadores como ficaram, e as que esvaziaram, que saem da ficha.
type TempPoolsDrained struct {
	Rewritten []RewrittenPool `json:"rewritten,omitempty"`
	Emptied   []int64         `json:"emptied,omitempty"`
	At        string          `json:"at"`
}

// RewrittenPool é uma poça que sobrou de uma perda, com os modificadores como ficaram.
type RewrittenPool struct {
	EffectID  int64  `json:"effectId"`
	Modifiers string `json:"modifiers"`
}

func (TempPoolsDrained) FactKind() string { return "temp-pools-drained" }

// TempPoolRestored é a poça de uma perda desfeita, com a linha inteira como ficou: a que ainda existia, com o que
// voltou somado, ou a que esvaziara, de volta com o id e o createdAt que tinha.
type TempPoolRestored struct {
	Pool PoolRow `json:"pool"`
	At   string  `json:"at"`
}

// PoolRow é a linha de uma poça temporária nos efeitos ativos.
type PoolRow struct {
	ID        int64  `json:"id"`
	Source    string `json:"source"`
	CatalogID string `json:"catalogId"`
	Scope     string `json:"scope"`
	Modifiers string `json:"modifiers"`
	CreatedAt string `json:"createdAt"`
}

func (TempPoolRestored) FactKind() string { return "temp-pool-restored" }

// characterFactDecoders lê o fato gravado pelo `kind`. Todo `kind` da ficha mora aqui, e o ouro cobra um passo
// de cada um (`TestEveryCharacterFactKindIsInTheGoldenTimeline`).
var characterFactDecoders = map[string]func(json.RawMessage) (any, error){
	CharacterGenesis{}.FactKind():  decodeInto[CharacterGenesis],
	ConditionMarked{}.FactKind():   decodeInto[ConditionMarked],
	ConditionCleared{}.FactKind():  decodeInto[ConditionCleared],
	WildShapeReverted{}.FactKind(): decodeInto[WildShapeReverted],
	DamageSet{}.FactKind():         decodeInto[DamageSet],
	TempPoolsDrained{}.FactKind():  decodeInto[TempPoolsDrained],
	TempPoolRestored{}.FactKind():  decodeInto[TempPoolRestored],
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
// compararem pelo conteúdo, e não pela ordem em que alguém escreveu as colunas.
type CharacterState struct {
	ID   int64
	Rows map[string]map[string]string
}

// ApplyCharacterFact aplica um fato à ficha refeita, como a projeção o aplica às tabelas
// (`projectCharacterFact`): os dois têm de dar a mesma ficha, e quem cobra é a prova de refazer.
func ApplyCharacterFact(state *CharacterState, fact any) error {
	switch f := fact.(type) {
	case CharacterGenesis:
		state.Rows = map[string]map[string]string{}
		for _, row := range f.Rows {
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
	case ConditionMarked:
		row := canonicalRow(map[string]any{"characterId": state.ID, "conditionId": f.Condition})
		state.put("character_active_conditions", row, row)
		return state.stamp(f.At)
	case ConditionCleared:
		delete(state.Rows["character_active_conditions"],
			canonicalRow(map[string]any{"characterId": state.ID, "conditionId": f.Condition}))
		return state.stamp(f.At)
	case WildShapeReverted:
		delete(state.Rows["character_wild_shape"], canonicalRow(map[string]any{"characterId": state.ID}))
		return state.stamp(f.At)
	case DamageSet:
		key := canonicalRow(map[string]any{"characterId": state.ID})
		delete(state.Rows["character_damage"], key)
		if f.HpDamage != 0 || f.MpSpent != 0 {
			state.put("character_damage", key,
				canonicalRow(map[string]any{"characterId": state.ID, "hpDamage": f.HpDamage, "mpSpent": f.MpSpent}))
		}
		delete(state.Rows["character_nonlethal_damage"], key)
		if f.NonLethal > 0 {
			state.put("character_nonlethal_damage", key,
				canonicalRow(map[string]any{"characterId": state.ID, "amount": f.NonLethal}))
		}
		return state.stamp(f.At)
	case TempPoolsDrained:
		for _, pool := range f.Rewritten {
			if err := state.rewriteEffect(pool.EffectID, pool.Modifiers); err != nil {
				return err
			}
		}
		for _, id := range f.Emptied {
			delete(state.Rows["active_effects"], canonicalRow(map[string]any{"id": id}))
		}
		return state.stamp(f.At)
	case TempPoolRestored:
		p := f.Pool
		state.put("active_effects", canonicalRow(map[string]any{"id": p.ID}), canonicalRow(map[string]any{
			"id": p.ID, "characterId": state.ID, "source": p.Source, "catalogId": p.CatalogID, "scope": p.Scope,
			"modifiers": p.Modifiers, "createdAt": p.CreatedAt,
		}))
		return state.stamp(f.At)
	}
	return fmt.Errorf("o fato %T não é da ficha", fact)
}

func (s *CharacterState) put(table, key, row string) {
	if s.Rows[table] == nil {
		s.Rows[table] = map[string]string{}
	}
	s.Rows[table][key] = row
}

// rewriteEffect troca os modificadores da linha `id` dos efeitos ativos, e mantém o resto dela.
func (s *CharacterState) rewriteEffect(id int64, modifiers string) error {
	key := canonicalRow(map[string]any{"id": id})
	var row map[string]any
	if err := json.Unmarshal([]byte(s.Rows["active_effects"][key]), &row); err != nil {
		return fmt.Errorf("ler a poça %d na ficha refeita: %w", id, err)
	}
	row["modifiers"] = modifiers
	s.put("active_effects", key, canonicalRow(row))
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

// stamp grava o `updatedAt` da linha de `characters`, a versão da ficha.
func (s *CharacterState) stamp(at string) error {
	key := canonicalRow(map[string]any{"id": s.ID})
	var row map[string]any
	if err := json.Unmarshal([]byte(s.Rows["characters"][key]), &row); err != nil {
		return fmt.Errorf("ler a linha do personagem %d na ficha refeita: %w", s.ID, err)
	}
	row["updatedAt"] = at
	body, err := json.Marshal(row)
	if err != nil {
		return err
	}
	s.Rows["characters"][key] = string(body)
	return nil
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

// canonicalRow é a chave ou a linha que um fato monta, na forma do `canonicalJSON`. O mapa de texto, número e
// texto não tem o que falhar ao virar JSON.
func canonicalRow(columns map[string]any) string {
	body, _ := json.Marshal(columns)
	return string(body)
}
