package engine

import (
	"strings"
	"testing"
)

// A ORDEM DOS COLETORES É A REGRA, e esta é a única rede dela.
//
// O oráculo não a acusa: nenhuma ficha dele tem TODAS as fontes ao mesmo tempo, então a maior parte dos
// pares adjacentes nunca se encontra numa ficha, e trocar dois coletores de lugar passa verde. Este caso
// põe todas na mesma ficha.
//
// Ele prende a ESPÉCIE da fonte, e não o id: preso ao id, ele reprovaria no dia em que o catálogo ganhasse
// um poder de bárbaro, dizendo "a ordem mudou" quando o que mudou foi o livro.
func TestEveryCollectorLandsInTheDeclaredOrder(t *testing.T) {
	declared := []string{
		"item", "efeito", "raça", "origem", "classe", "parceiro", "geral", "devoção", "tormenta",
		"condição", "mesa", "corpo",
	}

	world := everyCollectorWorld(t)

	seen := []string{}
	for _, item := range world.ActiveItemsFor(everyCollectorCharacter()) {
		kind := collectorKindOf(item)
		if kind == "" {
			t.Fatalf("fonte %q (%q) não foi reconhecida por nenhuma espécie — o caso "+
				"deixou de saber o que está medindo", item.SourceID, item.Source)
		}
		if len(seen) == 0 || seen[len(seen)-1] != kind {
			seen = append(seen, kind)
		}
	}

	if strings.Join(seen, " → ") != strings.Join(declared, " → ") {
		t.Fatalf("a ordem dos coletores mudou.\n  declarada: %s\n  colhida:   %s\n"+
			"Se foi de propósito, o `collectionSystems` e esta lista mudam JUNTOS — a "+
			"ordem é a regra, e esta é a única rede dela desde que o coletor legado saiu.",
			strings.Join(declared, " → "), strings.Join(seen, " → "))
	}
}

// everyCollectorCharacter é o personagem que aciona todas as fontes de uma vez.
func everyCollectorCharacter() Character {
	wielded := "wielded"
	axe := "machado-taurico"
	dragonGod := "kallyadranoch" // quem dá Escamas Dracônicas (p133)
	return Character{
		ID: 7, Origin: "batedor", Level: 10,
		Races: []CharacterRace{{Race: "anao"}},
		// Um nível de DRUIDA pelo Companheiro Animal: o parceiro é fonte própria, e sem ele o caso não a mediria.
		Classes: []CharacterClass{{ClassName: "Bárbaro", Level: 9}, {ClassName: "Druida", Level: 1}},
		Items:   []CharacterItem{{Name: "Machado", CatalogID: &axe, Equipped: &wielded}},
		ActiveEffects: []ActiveEffectRow{{
			CatalogID: "bencao", Scope: "scene",
			Modifiers: effectModifiers(`[{"target":{"k":"attack","scope":"all"},"amount":1,"bonusType":"untyped"}]`),
		}},
		ActiveConditions: []string{"abalado"},
		// Escamas Dracônicas porque ela TEM modificador: a fonte da devoção só
		// nasce quando o poder concede alguma coisa, então um poder sem
		// modificador deixaria a devoção fora do que o caso mede.
		GodPowers: []string{"escamas-draconicas"}, God: &dragonGod,
		// `vitalidade` é poder GERAL e `pele-corrompida` é da TORMENTA: os dois
		// entram pela mesma coluna e saem por coletores diferentes.
		ClassPowers:          `["class.barbaro.golpe-poderoso","class.druida.companheiro-animal","vitalidade","pele-corrompida"]`,
		PowerChoices:         `{"class.druida.companheiro-animal":["guardiao"]}`,
		OriginChoices:        `["poder-sentidos-agucados"]`,
		RaceAttributeChoices: "{}",
	}
}

func everyCollectorWorld(t *testing.T) *Ruleset {
	t.Helper()
	return RulesetOf(primeBook(t), Amendments{Rules: []TableRule{{
		ID: "r1", Name: "Bênção da mesa", Applies: EveryoneIn(),
		Effect: RuleEffect{Kind: RuleAdds, Target: ModifierTarget{K: "attack", Scope: "all"}, Amount: 1},
	}}})
}

// collectorKindOf diz de qual coletor a fonte veio, ou "" para o que ele não
// reconhece — e não reconhecer FALHA o caso, em vez de sair da conta.
func collectorKindOf(item ActiveItem) string {
	switch {
	// O CORPO primeiro, porque a forma selvagem e as patas armadas têm id de poder de classe, e cairiam em
	// "classe" pelo prefixo.
	case item.Source == "as mãos":
		return "corpo"
	case strings.HasPrefix(item.SourceID, TableRuleSource):
		return "mesa"
	case item.Source == "Condições":
		return "condição"
	case item.Source == "Poderes da Tormenta", item.SourceID == "pele-corrompida":
		return "tormenta"
	case strings.HasPrefix(item.SourceID, partnerSourcePrefix):
		return "parceiro"
	case strings.HasPrefix(item.SourceID, "class."):
		return "classe"
	case strings.HasPrefix(item.Source, "Raça: "):
		return "raça"
	case strings.HasPrefix(item.Source, "Origem: "):
		return "origem"
	case strings.HasSuffix(item.Source, "(cena)") || strings.HasSuffix(item.Source, "(dia)"):
		return "efeito"
	case item.SourceID == "machado-taurico":
		return "item"
	case item.SourceID == "vitalidade":
		return "geral"
	case strings.HasPrefix(item.Source, "Devoção: "):
		return "devoção"
	}
	return ""
}
