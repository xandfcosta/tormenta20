package sheet

import (
	"fmt"

	"t20engine/domain/engine"
)

// O QUE A VEZ FAZ COM A FICHA: o que acaba quando uma vez termina, o que acaba quando a do dono dela começa, e o que a
// ficha dá a quem entra na vez. Quem gira a vez é a sessão.

// combatReflexesPowerID são os Reflexos de Combate (p129).
const combatReflexesPowerID = "reflexos-de-combate"

// EndTurn derruba o que durava UMA VEZ, a vez que está acabando — o "1 turno" do Escudo da Fé (p192) —, e desliga os
// interruptores de poder que acabam com ela (p233).
//
//	err := decision.EndTurn(catalogs)
func (d *Decision) EndTurn(catalogs *engine.Catalogs) error {
	return d.expireWithTheTurn(catalogs, engine.TurnScope(), engine.SwitchEndsTurn)
}

// BeginOwnTurn derruba o que durava "até o seu próximo turno" — a guarda aberta da investida (p235). Só para quem
// ENTRA na vez.
func (d *Decision) BeginOwnTurn(catalogs *engine.Catalogs) error {
	return d.expireWithTheTurn(catalogs, engine.OwnTurnScope(), engine.SwitchEndsOwnTurn)
}

func (d *Decision) expireWithTheTurn(catalogs *engine.Catalogs, scope, switchEnd string) error {
	if err := d.ExpireEffects(scope); err != nil {
		return err
	}
	return d.ExpireConditionals(catalogs, switchEnd)
}

// GainsFirstTurnMovement diz se a ficha ganha uma ação de movimento a mais no primeiro turno de cada combate, pelos
// Reflexos de Combate (p129).
func GainsFirstTurnMovement(dto CharacterDTO) bool { return OwnsPower(dto, combatReflexesPowerID) }

// SustainedBy são os efeitos que a ficha sustenta (`EffectDTO.Sustaining`), do mais antigo para o mais novo: é a ordem
// em que se pagam quando o mana não cobre todos. A magia só aplicada aqui é paga por quem a conjurou.
func SustainedBy(dto CharacterDTO) []EffectDTO {
	var sustained []EffectDTO
	for _, effect := range dto.ActiveEffects {
		if effect.Sustaining() {
			sustained = append(sustained, effect)
		}
	}
	return sustained
}

// ConstitutionOf é o total de Constituição da ficha computada: o que se soma ao d20 do teste de quem sangra (p236).
func ConstitutionOf(dto CharacterDTO) (int, error) {
	computed, err := Compute(dto)
	if err != nil {
		return 0, err
	}
	attr, found := computed.Attributes["constitution"]
	if !found {
		return 0, fmt.Errorf("a ficha %d não computou Constituição", dto.ID)
	}
	return attr.Total, nil
}
