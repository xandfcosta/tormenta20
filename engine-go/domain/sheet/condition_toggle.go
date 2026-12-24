package sheet

import (
	"errors"
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// ToggleBookCondition liga ou desliga UMA condição do livro (p394-395).
//
// Ela recebe a CONDIÇÃO e não a lista, pela razão de sempre: mandar a lista perde para o clique repetido e para a
// segunda aba aberta. Só o que ENTRA é perguntado (`engine.MarkRefusal`): a marca gravada antes de uma regra ainda
// sai pelo mesmo gesto. A Inconsciente desfaz a forma selvagem na mesma decisão (`Decision.ChangeConditions`).
func (d *Decision) ToggleBookCondition(condition string) error {
	on, err := d.sheet.ActiveConditions()
	if err != nil {
		return err
	}
	if slices.Contains(on, condition) {
		return d.ChangeConditions(nil, []string{condition})
	}
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	target, err := ConditionTargetOf(dto)
	if err != nil {
		return err
	}
	if err := engine.MarkRefusal(condition, target); err != nil {
		return err
	}
	return d.ChangeConditions([]string{condition}, nil)
}

// ReplaceConditions troca a lista inteira: tira a que ficou de fora e põe a que falta. Só a que ENTRA é perguntada
// (`engine.MarkRefusal`), pela razão do `ToggleBookCondition`, e uma recusada recusa a troca toda.
//
//	err := decision.ReplaceConditions(&dto, []string{"caido"})
func (d *Decision) ReplaceConditions(dto *CharacterDTO, conditions []string) error {
	before, err := d.sheet.ActiveConditions()
	if err != nil {
		return err
	}
	target, err := ConditionTargetOf(*dto)
	if err != nil {
		return err
	}
	var mark []string
	for _, condition := range conditions {
		if slices.Contains(before, condition) || slices.Contains(mark, condition) {
			continue
		}
		if err := engine.MarkRefusal(condition, target); err != nil {
			return err
		}
		mark = append(mark, condition)
	}
	unmark := slices.DeleteFunc(slices.Clone(before), func(c string) bool { return slices.Contains(conditions, c) })
	return d.ChangeConditions(mark, unmark)
}

// ConditionTargetOf é o personagem para a pergunta de quem pode receber a condição: as imunidades do tipo da raça
// dele (p228) — o osteon é morto-vivo e o golem é construto (p27, p29); a mente ele tem, é personagem, e por isso o
// medo e o mental entram — e os efeitos da ficha, onde mora o poder que barra uma condição (a Esquiva Sobrenatural).
//
// A FICHA SEM REGRAS não tem efeito a ler, e então nenhum poder a barra: é o "nada a ler" do
// `ErrSheetWithoutRules`, e não uma falha do gesto.
//
//	target, err := sheet.ConditionTargetOf(dto)
//	refused := engine.MarkRefusal("abalado", target)
func ConditionTargetOf(dto CharacterDTO) (engine.ConditionTarget, error) {
	who := engine.ConditionTarget{Name: dto.Name}
	if len(dto.Races) > 0 {
		nature := book.CharacterNature(dto.Races[0].Race, int(dto.Intelligence))
		who.Immunities = engine.ImmunitiesOfCreature(nature.Kind, nature.Intelligence)
	}
	effects, _, err := CharacterEffects(dto)
	if errors.Is(err, ErrSheetWithoutRules) {
		return who, nil
	}
	if err != nil {
		return who, err
	}
	who.Effects = effects
	return who, nil
}
