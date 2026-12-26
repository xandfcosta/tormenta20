package sheet

import (
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// A IMUNIDADE DE PODER, ORIGEM E MAGIA RECUSA A CONDIÇÃO, como a da raça (p228), e a recusa diz quem a barra. A
// Coragem Total "não elimina fobias raciais (como o medo de altura dos minotauros)" (p133), que os deixa abalados (p25).
func TestAnImmunityOfPowerOrSpellRefusesTheCondition(t *testing.T) {
	under := func(spell, choice string) CharacterDTO {
		effect := EffectDTO{Source: "spell", CatalogID: spell, Scope: "scene"}
		if choice != "" {
			modifiers, err := BuffModifiers(spell, choice)
			if err != nil {
				t.Fatalf("escolher %q em %q: %v", choice, spell, err)
			}
			effect.Modifiers = StoredModifiersOf(ModifiersColumn(modifiers))
		}
		return CharacterDTO{Races: []RaceDTO{{Race: "humano"}}, ActiveEffects: []EffectDTO{effect}}
	}
	devout := func(race, power string) CharacterDTO {
		return CharacterDTO{Races: []RaceDTO{{Race: race}}, GodPowers: []string{power}}
	}
	arcanist := func(familiar string) CharacterDTO {
		return CharacterDTO{
			Races: []RaceDTO{{Race: "humano"}}, Classes: []ClassDTO{{ClassName: "Arcanista", Level: 1}}, Level: 1,
			ClassPowers: `["class.arcanista.familiar"]`, PowerChoices: `{"class.arcanista.familiar":["` + familiar + `"]}`,
		}
	}
	minotaurUnderHeroism := under("heroismo", "")
	minotaurUnderHeroism.Races = []RaceDTO{{Race: "minotauro"}}
	for _, tt := range []struct {
		name, condition string
		dto             CharacterDTO
		giver           string // quem barra; vazio quando a condição entra
	}{
		{"a Coragem Total barra o medo", "abalado", devout("humano", "coragem-total"), "Coragem Total"},
		{"e o medo pior", "apavorado", devout("humano", "coragem-total"), "Coragem Total"},
		{"e nada além dele", "caido", devout("humano", "coragem-total"), ""},
		{"a fobia do minotauro passa por ela", "abalado", devout("minotauro", "coragem-total"), ""},
		{"a fobia só deixa abalado", "apavorado", devout("minotauro", "coragem-total"), "Coragem Total"},
		{"o Heroísmo barra o medo", "abalado", under("heroismo", ""), "Heroísmo"},
		{"o Heroísmo não abre exceção à fobia", "abalado", minotaurUnderHeroism, "Heroísmo"},
		{"o Dom da Esperança barra as três dele", "frustrado", devout("humano", "dom-da-esperanca"), "Dom da Esperança"},
		{"e não o resto do mental", "pasmo", devout("humano", "dom-da-esperanca"), ""},
		{"a Libertação barra o movimento", "lento", under("libertacao", ""), "Libertação"},
		{"a proteção mental barra o pasmo", "pasmo", under("invulnerabilidade", "mental"), "Invulnerabilidade, proteção mental"},
		{"e não a cegueira", "cego", under("invulnerabilidade", "mental"), ""},
		{"a proteção física barra a cegueira", "cego", under("invulnerabilidade", "fisica"), "Invulnerabilidade, proteção física"},
		{"e a doença", "doente", under("invulnerabilidade", "fisica"), "Invulnerabilidade, proteção física"},
		{"e não o pasmo", "pasmo", under("invulnerabilidade", "fisica"), ""},
		{"o falcão barra a surpresa (p38)", "surpreendido", arcanist("falcao"), "Familiar: falcão"},
		{"e o desprevenido", "desprevenido", arcanist("falcao"), "Familiar: falcão"},
		{"e o gato, não", "surpreendido", arcanist("gato"), ""},
		{"a gravada sem escolha não barra nada", "atordoado", under("invulnerabilidade", ""), ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dto := tt.dto
			dto.Name = "Ada"
			catalogs, err := book.EngineCatalogs()
			if err != nil {
				t.Fatal(err)
			}
			dto.Ruleset = engine.BookRuleset(catalogs)
			target, err := ConditionTargetOf(dto)
			if err != nil {
				t.Fatal(err)
			}
			refusal := engine.MarkRefusal(tt.condition, target)
			if tt.giver == "" {
				if refusal != nil {
					t.Fatalf("recusou: %v", refusal)
				}
				return
			}
			if want := "Ada não fica " + tt.condition + ": tem " + tt.giver; refusal == nil || refusal.Error() != want {
				t.Fatalf("a recusa é %v, want %q", refusal, want)
			}
		})
	}
}
