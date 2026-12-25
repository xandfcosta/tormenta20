package engine

import "testing"

// O tamanho que decide o espaço no mapa (p107): montado, o da montaria (p261); na Forma Selvagem, o da forma (p62); senão, o
// da raça.
func TestTheSizeOnTheMapIsTheMountsThenTheShapesThenTheRaces(t *testing.T) {
	world := BookRuleset(primeBook(t))
	hynne := knightOnFoot(5, `[]`)
	hynne.Races = []CharacterRace{{Race: "hynne"}}
	unknown := knightOnFoot(5, `[]`)
	unknown.Races = []CharacterRace{{Race: "raça da mesa"}}
	rider := druidWith(7, "cavalo")
	rider.Mount = onlyPartner(t, world, rider).Key()
	// O filhote de grifo não se monta, e quem ficou com ele gravado está a pé.
	onTheCub := druidWith(1, "grifo")
	onTheCub.Mount = onlyPartner(t, world, onTheCub).Key()
	shaped := druidIn(&WildShape{Form: WildFerocious, Tier: WildTierImproved, DamageType: "corte"})
	for _, c := range []struct {
		who  string
		ch   Character
		want string
	}{
		{"o humano a pé", knightOnFoot(5, `[]`), "Médio"},
		{"o hynne", hynne, "Pequeno"},
		{"a raça que o livro não tem", unknown, "Médio"},
		{"o humano no cavalo", rider, "Grande"},
		{"o humano no filhote de grifo", onTheCub, "Médio"},
		{"o druida na Feroz aprimorada", shaped, "Grande"},
		{"o druida na Feroz normal", druidIn(&WildShape{Form: WildFerocious, Tier: WildTierNormal, DamageType: "corte"}), "Médio"},
	} {
		if got := world.SizeOnTheMap(c.ch); got != c.want {
			t.Errorf("%s ocupa o espaço de %q; o livro dá %q", c.who, got, c.want)
		}
	}
}
