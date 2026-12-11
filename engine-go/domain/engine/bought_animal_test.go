package engine

import (
	"slices"
	"strings"
	"testing"
)

// boughtAnimal é a linha da mochila com o animal do catálogo, na quantidade pedida.
func boughtAnimal(row int64, catalogID string, quantity int) CharacterItem {
	id := catalogID
	return CharacterItem{ID: row, CatalogID: &id, Name: catalogID, Quantity: quantity}
}

// humanWith é um guerreiro humano (Médio) com os animais na mochila.
func humanWith(level int, items ...CharacterItem) Character {
	ch := attributeSumHero("Guerreiro", level, `[]`)
	ch.Races = []CharacterRace{{Race: "humano"}}
	ch.Items = items
	return ch
}

// "Animais comprados são parceiros iniciantes" (p162), e o cavalo é parceiro montaria (p162, p262). O cavalo
// sem treino pede Cavalgar CD 20 por rodada para continuar montado em combate; a ficha só informa.
func TestABoughtHorseIsABeginnerMountThatAsksForTheRidingTest(t *testing.T) {
	world := BookRuleset(primeBook(t))
	horse := onlyPartner(t, world, humanWith(1, boughtAnimal(7, "cavalo", 1)))
	if got := horse.Name() + " " + horse.Tier; got != "Cavalo iniciante" || !horse.Rideable || !horse.InLimit {
		t.Errorf("o cavalo comprado é %q (montável: %v, no limite: %v); o livro dá Cavalo iniciante montável", got, horse.Rideable, horse.InLimit)
	}
	if !strings.Contains(horse.Note, "Cavalgar") || !strings.Contains(horse.Note, "CD 20") {
		t.Errorf("o cavalo sem treino não avisa do teste de Cavalgar (p162): nota %q", horse.Note)
	}

	riding := humanWith(1, boughtAnimal(7, "cavalo", 1))
	riding.Mount = horse.Key()
	if got := world.ComputeSheet(riding, nil).Displacement.Total; got != SquaresForDisplacement(12) {
		t.Errorf("no cavalo iniciante comprado, %d quadrados; want %d (12m, p262)", got, SquaresForDisplacement(12))
	}
}

// "Cavalos de guerra dispensam esse teste" (p162), e os pôneis de guerra também (p163).
func TestTheWarAnimalDoesNotAskForTheRidingTest(t *testing.T) {
	world := BookRuleset(primeBook(t))
	for _, c := range []struct{ item, name string }{{"cavalo-de-guerra", "Cavalo"}, {"ponei-de-guerra", "Pônei"}} {
		p := onlyPartner(t, world, humanWith(1, boughtAnimal(7, c.item, 1)))
		if p.Name() != c.name || p.Note != "" {
			t.Errorf("o %s é %q com a nota %q; want %s, sem nota", c.item, p.Name(), p.Note, c.name)
		}
	}
}

// Dois cavalos na mesma linha são dois parceiros (decisão do dono), e no 1º nível o segundo passa do limite
// (p260). Cada um tem a própria chave, para o personagem montar um deles.
func TestTwoAnimalsInOneRowAreTwoPartners(t *testing.T) {
	world := BookRuleset(primeBook(t))
	partners, limit := world.PartnersOf(humanWith(1, boughtAnimal(7, "cavalo", 2)))
	if len(partners) != 2 || limit != 1 {
		t.Fatalf("dois cavalos no 1º nível deram %d parceiros com limite %d; want 2 e 1", len(partners), limit)
	}
	if !partners[0].InLimit || partners[1].InLimit {
		t.Errorf("o primeiro cavalo cabe e o segundo passa do limite; no limite: %v e %v", partners[0].InLimit, partners[1].InLimit)
	}
	if partners[0].Key() == partners[1].Key() {
		t.Errorf("os dois cavalos têm a mesma chave %q, e montar um montaria os dois", partners[0].Key())
	}
}

// O animal comprado disputa o limite DEPOIS dos parceiros dos poderes (decisão do dono): o druida de 1º nível
// com o Companheiro Animal fica com o companheiro, e o cavalo passa do limite.
func TestTheBoughtAnimalComesAfterThePowerPartners(t *testing.T) {
	world := BookRuleset(primeBook(t))
	druid := druidWith(1, "guardiao")
	druid.Items = []CharacterItem{boughtAnimal(7, "cavalo", 1)}
	partners, _ := world.PartnersOf(druid)
	if len(partners) != 2 || partners[0].Source != "Companheiro Animal" || !partners[0].InLimit || partners[1].InLimit {
		t.Errorf("o druida com o cavalo comprado: %+v; want o companheiro no limite e o cavalo fora", partners)
	}
}

// O estábulo também é da categoria animal no catálogo (p157), mas não é bicho: não dá parceiro.
func TestTheStableIsNotAPartner(t *testing.T) {
	world := BookRuleset(primeBook(t))
	if partners, _ := world.PartnersOf(humanWith(1, boughtAnimal(7, "estabulo", 3))); len(partners) != 0 {
		t.Errorf("o estábulo deu %d parceiros", len(partners))
	}
}

// O cão de caça é "parceiro perseguidor por personagens treinados em Adestramento ou montaria por personagens
// Pequenos e Minúsculos" (p162). Ele serve ao que o personagem pode usar; quando servem os dois, vale a escolha
// do item; e quem não pode usá-lo de jeito nenhum o vê na lista sem ocupar vaga, com o porquê.
func TestTheHuntingDogServesWhatTheCharacterCanUse(t *testing.T) {
	world := BookRuleset(primeBook(t))
	dog := boughtAnimal(8, "cao-de-caca", 1)
	trained := func(ch Character) Character {
		ch.Expertises = append(ch.Expertises, CharacterExpertise{Name: "Adestramento", Attribute: "charisma", Trained: true})
		return ch
	}
	small := func(ch Character) Character {
		ch.Races = []CharacterRace{{Race: "hynne"}}
		return ch
	}
	chosen := func(ch Character, pick string) Character {
		ch.Items[0].Choice = pick
		return ch
	}
	for _, c := range []struct {
		name string
		ch   Character
		want string
	}{
		{"o humano treinado", trained(humanWith(1, dog)), "Perseguidor"},
		{"o hynne sem treino", small(humanWith(1, dog)), "Cão de caça"},
		{"o hynne treinado, sem escolha", trained(small(humanWith(1, dog))), "Perseguidor"},
		{"o hynne treinado que escolheu a montaria", chosen(trained(small(humanWith(1, dog))), "cao-de-caca"), "Cão de caça"},
		{"o humano treinado com a montaria guardada", chosen(trained(humanWith(1, dog)), "cao-de-caca"), "Perseguidor"},
	} {
		p := onlyPartner(t, world, c.ch)
		if p.Name() != c.want || !p.InLimit || p.Idle != "" {
			t.Errorf("%s: o cão é %q (no limite: %v, parado: %q); want %s no limite", c.name, p.Name(), p.InLimit, p.Idle, c.want)
		}
	}
	// Só quem pode usar os dois tem escolha: a folha do item a oferece pelos tipos que servem.
	if serves := onlyPartner(t, world, trained(small(humanWith(1, dog)))).Serves; len(serves) != 2 {
		t.Errorf("o hynne treinado tem o cão como perseguidor ou montaria, e a escolha oferece %d tipos", len(serves))
	}
	if serves := onlyPartner(t, world, trained(humanWith(1, dog))).Serves; serves != nil {
		t.Errorf("o humano treinado só pode ter o cão como perseguidor, e a escolha oferece %+v", serves)
	}

	// O humano sem treino não usa o cão de jeito nenhum: ele fica na lista, sem ocupar vaga e sem dar nada, e o
	// cavalo comprado depois continua cabendo no limite de um.
	partners, _ := world.PartnersOf(humanWith(1, dog, boughtAnimal(9, "cavalo", 1)))
	if len(partners) != 2 {
		t.Fatalf("o humano com o cão e o cavalo tem %d parceiros; want 2", len(partners))
	}
	idle, horse := partners[0], partners[1]
	if idle.InLimit || !strings.Contains(idle.Idle, "Adestramento") || !strings.Contains(idle.Idle, "p162") {
		t.Errorf("o cão do humano sem treino: no limite %v, parado %q; want fora, dizendo Adestramento e p162", idle.InLimit, idle.Idle)
	}
	if !horse.InLimit {
		t.Error("o cão parado ocupou a vaga, e o cavalo ficou fora do limite")
	}

	// Montar o cão recusa com a razão dele: o parado, por que não serve; o perseguidor, que não é montaria — e não
	// a recusa do parceiro de poder, que manda escolher a espécie em Por nível, escolha que o animal comprado não tem.
	if idle.MountRefusal != idle.Idle {
		t.Errorf("montar o cão parado recusa com %q; want o porquê dele, %q", idle.MountRefusal, idle.Idle)
	}
	pursuer := onlyPartner(t, world, trained(humanWith(1, dog)))
	if refusal := pursuer.MountRefusal; !strings.Contains(refusal, "não é uma montaria") || strings.Contains(refusal, "Por nível") {
		t.Errorf("montar o cão perseguidor recusa com %q; want que ele não é montaria, sem mandar a Por nível", refusal)
	}
}

// O animal cujo verbete cita um tipo de parceiro que o catálogo não tem sumiria da lista sem aviso: o motor só
// lista o tipo que acha. Todo tipo de todo animal comprado tem de existir, e o iniciante dele também (p162).
func TestEveryBoughtAnimalNamesAPartnerTypeThatExists(t *testing.T) {
	book := primeBook(t)
	animals := 0
	for _, item := range book.itemsByID {
		if item.Partner == nil {
			continue
		}
		animals++
		if len(item.Partner.Types) == 0 {
			t.Errorf("o %s declara parceiro sem tipo nenhum", item.ID)
		}
		for _, option := range item.Partner.Types {
			kind := book.partnerTypes[option.Type]
			if kind == nil {
				t.Errorf("o %s cita o tipo de parceiro %q, que não está em transcript.PartnerTypes", item.ID, option.Type)
				continue
			}
			if !slices.ContainsFunc(kind.Tiers, func(tier PartnerTier) bool { return tier.Tier == boughtTier }) {
				t.Errorf("o %s é %s, e o tipo não tem o patamar %s que todo animal comprado tem (p162)", item.ID, kind.ID, boughtTier)
			}
		}
	}
	if animals == 0 {
		t.Fatal("nenhum item declara parceiro: o guarda não mediu nada")
	}
}
