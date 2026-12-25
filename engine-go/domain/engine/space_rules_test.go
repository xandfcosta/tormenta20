package engine

import (
	"strings"
	"testing"
)

// O tamanho que decide o espaço no mapa (p107): montado, o da montaria (p261); na Forma Selvagem, o da forma (p63); senão, o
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

// O tamanho de quem monta é o que ele tem AGORA: o da forma, quando ela o muda (p63). Só se monta uma montaria maior que
// si, e montado a Furtividade usa o tamanho da montaria, e não a soma dos dois (p261).
func TestTheWildShapeSizeCountsForMounting(t *testing.T) {
	world := BookRuleset(primeBook(t))
	onHorse := func(shape *WildShape) Character {
		ch := druidWith(12, "cavalo")
		ch.Expertises = []CharacterExpertise{{Name: "Furtividade", Attribute: "dexterity"}}
		ch.Mount = onlyPartner(t, world, ch).Key()
		ch.WildShape = shape
		return ch
	}
	grande := onHorse(&WildShape{Form: WildFerocious, Tier: WildTierImproved, DamageType: "corte"})
	if partner := onlyPartner(t, world, grande); partner.Mounted || !strings.Contains(partner.MountRefusal, "que é Grande") {
		t.Errorf("na forma Grande o cavalo Grande leva o druida (montado: %v, recusa %q); a montaria tem de ser maior", partner.Mounted, partner.MountRefusal)
	}
	small := onHorse(&WildShape{Form: WildSneaky, Tier: WildTierNormal, DamageType: "corte"})
	if got := world.SizeOnTheMap(small); got != "Grande" {
		t.Fatalf("na forma Pequena, no cavalo, o druida ocupa o espaço de %q; o caso não mediu a montaria", got)
	}
	onFoot := small
	onFoot.Mount = ""
	if got := expertiseTotal(t, world, small, "Furtividade") - expertiseTotal(t, world, onFoot, "Furtividade"); got != -4 {
		t.Errorf("na forma Pequena, montar o cavalo mudou a Furtividade em %+d; de Pequeno (+2) a Grande (−2) são −4", got)
	}
}
