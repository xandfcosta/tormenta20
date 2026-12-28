package book

import (
	"slices"
	"testing"
)

// O BESTIÁRIO ORDENA PELO ND E, NO EMPATE, PELO NOME COMO SE LÊ EM PORTUGUÊS: o mestre procura o nível de ameaça
// primeiro, e "Águia" vem antes de "Bandido". Pela ordem dos bytes o acento a mandaria para o fim da lista.
func TestTheBestiaryOrdersByChallengeAndThenByName(t *testing.T) {
	sorted := FilterCreatures([]Entry{
		{Name: "Zumbi", ND: 1}, {Name: "Dragão", ND: 12}, {Name: "Bandido", ND: 1}, {Name: "Águia", ND: 1},
	}, CreatureFilter{NDMin: CRMin, NDMax: CRMax})

	var names []string
	for _, entry := range sorted {
		names = append(names, entry.Name)
	}
	if want := []string{"Águia", "Bandido", "Zumbi", "Dragão"}; !slices.Equal(names, want) {
		t.Errorf("a ordem saiu %v, queria %v", names, want)
	}
}

// AUSÊNCIA DE ATRIBUTO NÃO É ZERO. Um `int` recebendo `null` vira 0, e "+0" é um número plausível: a tela diria que o
// Zumbi tem a Inteligência média de um humano, sem erro em lugar nenhum.
func TestTheEmDashSurvivesTheParse(t *testing.T) {
	noIntelligence := 0
	noStrength := 0
	for _, m := range Creatures() {
		if m.Intelligence == nil {
			noIntelligence++
		}
		if m.Strength == nil {
			noStrength++
		}
	}
	if noIntelligence == 0 || noStrength == 0 {
		t.Fatalf("nenhum travessão sobreviveu ao parse: %d sem Int, %d sem For — "+
			"o campo virou `int` e `null` virou zero", noIntelligence, noStrength)
	}
	if got := WithSignPtr(nil); got != "—" {
		t.Errorf("WithSignPtr(nil) = %q, quero o travessão %q", got, "—")
	}
}

// `bookPage`, `equipamento` e `tesouro`
// não existem no `CreatureBlock` (ou existem com OUTRO nome), e o
// `encoding/json` os deixaria vazios em silêncio.
func TestTheFieldsTheEmbedWouldLoseAreThere(t *testing.T) {
	all := Creatures()
	if len(all) == 0 {
		t.Fatal("bestiário vazio: o catálogo não carregou")
	}
	var noPage, withEquipment, withTreasure int
	for _, m := range all {
		if m.BookPage == 0 {
			noPage++
		}
		if m.Equipment != "" {
			withEquipment++
		}
		if m.Treasure != "" {
			withTreasure++
		}
	}
	if noPage > 0 {
		t.Errorf("%d criaturas sem `bookPage` — a linha mostra \"p0\"", noPage)
	}
	if withEquipment == 0 {
		t.Error("nenhuma criatura com `equipamento`: o campo do livro é `equipamento` " +
			"e o do bloco do mestre é `equipment` — nomes diferentes não casam")
	}
	if withTreasure == 0 {
		t.Error("nenhuma criatura com `tesouro`: mesmo motivo, o bloco do mestre diz `treasure`")
	}
}

// A faixa vem da URL, que qualquer um
// edita à mão. Um 999 ou um texto esconderia TODAS as criaturas, e a tela leria
// como "bestiário vazio" em vez de "filtro absurdo".
func TestAnAbsurdRangeDoesNotEmptyTheBestiary(t *testing.T) {
	cases := []struct{ name, min, max string }{
		{"texto no lugar do número", "abc", "xyz"},
		{"acima do teto do livro", "999", "9999"},
		{"negativo", "-5", ""},
		{"vazio", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			min, max := CRRange(c.min, c.max)
			if min != CRMin || max != CRMax {
				t.Fatalf("CRRange(%q, %q) = %v..%v, quero a faixa inteira %v..%v",
					c.min, c.max, min, max, CRMin, CRMax)
			}
		})
	}
}

// Min 10 e max 2 devolve lista VAZIA, e a tela diz "Nenhuma criatura casa com os
// filtros".
//
// "Consertar" isso devolvendo a faixa inteira faz o filtro MENTIR: pedir 10..2 e
// receber as 80 é pior que receber nenhuma.
func TestAnInvertedRangeReturnsEmpty(t *testing.T) {
	min, max := CRRange("10", "2")
	outside := FilterCreatures(Creatures(), CreatureFilter{NDMin: min, NDMax: max})
	if len(outside) != 0 {
		t.Fatalf("faixa invertida devolveu %d criaturas, quero nenhuma", len(outside))
	}
}

// Tipo vazio quer dizer TODO tipo, não nenhum: sem crachá aceso o filtro não filtra
// por tipo, e tratar vazio como "nenhum" mostraria bestiário vazio a quem não
// escolheu nada.
func TestAnEmptyTypeMeansEveryType(t *testing.T) {
	all := Creatures()
	noKind := FilterCreatures(all, CreatureFilter{NDMax: CRMax})
	if len(noKind) != len(all) {
		t.Fatalf("sem tipo escolhido vieram %d de %d criaturas", len(noKind), len(all))
	}
	oneKind := FilterCreatures(all, CreatureFilter{Kinds: []string{"animal"}, NDMax: CRMax})
	if len(oneKind) == 0 || len(oneKind) == len(all) {
		t.Fatalf("filtrar por animal devolveu %d de %d — o filtro não filtrou", len(oneKind), len(all))
	}
	for _, m := range oneKind {
		if m.Kind != "animal" {
			t.Fatalf("%s é %q e passou pelo filtro de animal", m.Name, m.Kind)
		}
	}
}

// "ND 0.25" não existe em Tormenta 20 — a mesa
// diz "ND 1/4", e um decimal na linha lê como artefato de arredondamento.
func TestAChallengeBelowOneComesOutAsAFraction(t *testing.T) {
	cases := map[float64]string{0.25: "1/4", 0.5: "1/2", 1: "1", 3: "3", 20: "20"}
	for nd, want := range cases {
		if got := CRWritten(nd); got != want {
			t.Errorf("CRWritten(%v) = %q, quero %q", nd, got, want)
		}
	}
}

// TODO tipo que o livro usa está no trilho e tem rótulo.
//
// O defeito é um renome que casa DENTRO das strings e troca a chave do mapa de
// rótulos: o crachá passa a filtrar por um tipo que nenhuma criatura tem e
// devolve bestiário vazio. Nenhum guarda que use "animal" como tipo de exemplo
// pega isso — **um guarda só mede o que ele VISITA**, e a tabela inteira é o que
// precisa ser visitada.
//
// A direção da asserção importa. Não é "todo tipo do trilho tem criatura" —
// `planar` existe no domínio e tem ZERO verbetes hoje, e exigir criatura o
// faria falhar por um vazio legítimo. É o contrário: **todo tipo que o LIVRO
// usa precisa estar no trilho e ter rótulo**, senão existe criatura que ninguém
// consegue filtrar e que mostra o dado cru na linha.
func TestEveryBookTypeIsOnTheRailAndHasALabel(t *testing.T) {
	inBook := map[string]int{}
	for _, m := range Creatures() {
		inBook[m.Kind]++
	}
	if len(inBook) == 0 {
		t.Fatal("bestiário vazio: o catálogo não carregou")
	}
	for kind, howMany := range inBook {
		if !slices.Contains(CreatureTypes, kind) {
			t.Errorf("%d criaturas são do tipo %q e o trilho não o oferece — ninguém consegue filtrá-las",
				howMany, kind)
		}
		if label, ok := TypeLabels[kind]; !ok || label == kind {
			t.Errorf("o tipo %q (%d criaturas) sai na tela como o dado cru %q",
				kind, howMany, TypeName(kind))
		}
	}
	// E o outro lado: crachá do trilho sem rótulo é botão com nome de campo de
	// banco. Aqui é o trilho inteiro, `planar` incluído.
	for _, kind := range CreatureTypes {
		if _, ok := TypeLabels[kind]; !ok {
			t.Errorf("o trilho oferece %q e não há rótulo para ele", kind)
		}
	}
}
