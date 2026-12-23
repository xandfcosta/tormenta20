package sheet

import (
	"errors"
	"fmt"
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// ToggleSituational decide o interruptor do efeito situacional `key`: recusa a chave que a ficha não oferece e o
// degrau acima do teto, e liga ou desliga — com os degraus pagos, quando o poder os vende.
//
//	err := d.ToggleSituational(&dto, "flag:baluarte", 2)
func (d *Decision) ToggleSituational(dto *CharacterDTO, key string, steps int) error {
	if err := refuseUnofferedSituational(*dto, key); err != nil {
		return err
	}
	offer, sold := degreeOfferFor(key)
	if sold {
		if err := refuseDegreesAboveTheCeiling(*dto, offer, steps); err != nil {
			return err
		}
	}
	if slices.Contains(dto.Conditionals, key) {
		return turnTheSituationalOff(d, key, offer, sold)
	}
	return turnTheSituationalOn(d, key, offer, sold, steps)
}

// SetSituationalDegrees liga o situacional `key` com os degraus escolhidos, sem alternar: recusa o que a ficha não
// oferece, o situacional que não vende degrau e o degrau acima do teto.
//
//	err := d.SetSituationalDegrees(&dto, "flag:baluarte", 4)
func (d *Decision) SetSituationalDegrees(dto *CharacterDTO, key string, steps int) error {
	if err := refuseUnofferedSituational(*dto, key); err != nil {
		return err
	}
	offer, sold := degreeOfferFor(key)
	if !sold {
		return fmt.Errorf("este efeito situacional não vende degrau")
	}
	if err := refuseDegreesAboveTheCeiling(*dto, offer, steps); err != nil {
		return err
	}
	return turnTheSituationalOn(d, key, offer, true, steps)
}

// turnTheSituationalOn liga o condicional e, quando o poder vende degrau, decide
// o que os degraus pagos valem, na mesma decisão: o degrau é exatamente o que o
// interruptor prometeu, e um commit que ligasse a flag e perdesse o bônus daria
// um Baluarte de +2 a quem escolheu +10.
func turnTheSituationalOn(decision *Decision, key string, offer book.DegreeOffer, sold bool, steps int) error {
	if err := decision.TurnConditionalOn(key); err != nil {
		return fmt.Errorf("ligar o condicional %q: %w", key, err)
	}
	if !sold {
		return nil
	}
	// O DEGRAU ANTERIOR SAI PRIMEIRO, e é o que faz DESCER funcionar: o
	// efeito é gravado por chave do poder, então escolher menos degraus
	// reescreve a linha — mas escolher ZERO não escreve nada, e sem este
	// apagar o +10 de antes ficava na ficha com o seletor dizendo +2.
	if err := decision.EndEffectsOf(offer.PowerID); err != nil {
		return fmt.Errorf("tirar o degrau anterior de %q: %w", offer.PowerID, err)
	}
	return decideDegrees(decision, offer, steps)
}

// turnTheSituationalOff desliga o condicional e leva o degrau junto.
func turnTheSituationalOff(decision *Decision, key string, offer book.DegreeOffer, sold bool) error {
	if err := decision.TurnConditionalOff(key); err != nil {
		return fmt.Errorf("desligar o condicional %q: %w", key, err)
	}
	if !sold {
		return nil
	}
	return decision.EndEffectsOf(offer.PowerID)
}

// decideDegrees decide o que os degraus pagos valem, num efeito ativo com a chave
// do PODER — a mesma chave e o mesmo caminho que a postura usa, pela mesma
// razão: o efeito ativo já é por onde passa "estado de jogo que vira
// modificador", e ele vem com a aba Efeitos de graça.
//
// ESCOPO CENA porque não há escopo mais curto que alguém apague: o SQL de
// expiração só conhece `scene` e `day`. Quem encerra o Baluarte é o
// interruptor, e o fim da cena é a rede embaixo dele.
func decideDegrees(decision *Decision, offer book.DegreeOffer, steps int) error {
	mods := book.DegreeModifiers(offer, steps)
	if len(mods) == 0 {
		return nil
	}
	if err := decision.ApplyEffect(EffectLine{
		Source: "power", CatalogID: offer.PowerID, Scope: "scene",
		Modifiers: ModifiersColumn(mods),
	}); err != nil {
		return fmt.Errorf("decidir os %d degraus de %q: %w", steps, offer.PowerID, err)
	}
	return nil
}

// degreeOfferFor acha a oferta de degrau pela chave do CONDICIONAL, que é a
// flag com o prefixo do grupo.
func degreeOfferFor(key string) (book.DegreeOffer, bool) {
	for flag, offer := range book.DegreesByFlag() {
		if engine.FlagGroupID(flag) == key {
			return offer, true
		}
	}
	return book.DegreeOffer{}, false
}

// refuseDegreesAboveTheCeiling cobra o teto que o NÍVEL NA CLASSE autoriza.
//
// A fronteira é o servidor pela mesma razão da recusa de postura (`Decision.AssumeStance`): a
// tela desenhar só até o teto não é garantia nenhuma, e um cavaleiro de 1º
// postando `steps: 4` levaria +10 sem ter nível para comprar um degrau.
func refuseDegreesAboveTheCeiling(dto CharacterDTO, offer book.DegreeOffer, steps int) error {
	if steps < 0 {
		return fmt.Errorf("%s: %d degraus não é um número de degraus", offer.PowerName, steps)
	}
	if max := offer.Degrees.MaxDegrees(ClassPowerLevel(dto, offer.PowerID)); steps > max {
		return fmt.Errorf("%s: o nível permite comprar até %d degraus, e o gesto pediu %d",
			offer.PowerName, max, steps)
	}
	return nil
}

// refuseUnofferedSituational recusa a chave que a ficha não oferece.
func refuseUnofferedSituational(dto CharacterDTO, key string) error {
	effects, _, err := CharacterEffects(dto)
	if errors.Is(err, ErrSheetWithoutRules) {
		return fmt.Errorf("a ficha %d chegou sem o mundo dela; não dá para dizer o que ela oferece", dto.ID)
	}
	if err != nil {
		return fmt.Errorf("montar o personagem do motor (%d): %w", dto.ID, err)
	}
	offered := effects.Conditional
	for _, g := range SituationalGroupsOf(offered) {
		if g.Key == key {
			return nil
		}
	}
	return fmt.Errorf("este efeito situacional não é oferecido por esta ficha")
}
