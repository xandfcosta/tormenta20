package sheetui

import (
	"net/http"

	"t20engine/domain/engine"
	"t20engine/infra/db/sqlcgen"
)

// takeWildShape transforma o druida, com a escolha do diálogo (`character.Commands.TakeWildShape`).
func takeWildShape(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	shape := engine.WildShape{
		Form: engine.WildForm(signals.WildForm), Tier: engine.WildTier(signals.WildTier),
		DamageType: signals.WildDamage, Movement: engine.WildMovement(signals.WildMove),
		Second: engine.WildForm(signals.WildSecond), WeaponFrom: engine.WildForm(signals.WildWeaponFrom),
		SizeFrom: engine.WildForm(signals.WildSizeFrom),
	}
	return s.commands.TakeWildShape(r.Context(), s.caller(r), row.ID, shape)
}

// leaveWildShape volta o druida ao normal, na aba Efeitos, onde a forma em vigor aparece.
func leaveWildShape(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.LeaveWildShape(r.Context(), s.caller(r), row.ID)
}
