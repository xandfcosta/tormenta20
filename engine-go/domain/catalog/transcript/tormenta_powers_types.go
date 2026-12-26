package transcript

type TormentaPower struct {
	NaturalWeapon       *NaturalWeapon `json:"naturalWeapon,omitempty"`
	ID                  string         `json:"id"`
	Name                string         `json:"name"`
	Description         string         `json:"description"`
	RequiresOtherPowers int            `json:"requiresOtherPowers"`
	BookPage            int            `json:"bookPage"`
	UID                 string         `json:"uid"`
	RequiresPower       string         `json:"requiresPower,omitempty"`
	// WordedEffects são os sentidos e as imunidades que o poder dá — ver `WordedEffect`.
	WordedEffects []WordedEffect `json:"wordedEffects,omitempty"`
	// Modifiers são os números que o poder dá sempre; os do poder que custa PM moram na concessão da ativação dele.
	Modifiers []Modifier `json:"modifiers,omitempty"`
}
