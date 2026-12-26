package book

import (
	"regexp"
	"strings"
	"testing"
)

// Todo verbete dos catálogos aponta a página do livro: sem ela, o cartão do mestre não tem o que
// abrir, e a falta não aparece em lugar nenhum.
func TestEveryCatalogEntryHasABookPage(t *testing.T) {
	measured := 0
	for _, p := range FlattenedPowers() {
		measured++
		if p.BookPage == 0 {
			t.Errorf("o poder %s (%s) não tem página", p.ID, p.Source)
		}
	}
	for _, i := range Catalogs().Items {
		measured++
		if i.BookPage == 0 {
			t.Errorf("o item %s não tem página", i.ID)
		}
	}
	// A habilidade de raça sem página cairia na da ativação que ela usa, que pode ser de uma classe (a Empatia
	// Selvagem do dahllan mostrava a p51, do caçador). O índice tem cada raça duas vezes, pelo id e pelo nome.
	for key, race := range RaceTraitsByKey() {
		if key != race.ID {
			continue
		}
		for _, ability := range race.Abilities {
			measured++
			if ability.BookPage == 0 {
				t.Errorf("a habilidade de raça %s não tem página: confira no livro onde ela está impressa", ability.ID)
			}
		}
	}
	if measured < 500 {
		t.Fatalf("só %d verbetes medidos: o catálogo não carregou", measured)
	}
}

// A resistência diz O QUE se testa, como o livro escreve (Relâmpago, p203).
func TestTheSpellSaysWhatResists(t *testing.T) {
	for id, want := range map[string]string{
		"relampago":    "Reflexos reduz à metade",
		"bola-de-fogo": "Reflexos reduz à metade",
		"luz":          "Vontade anula (veja texto)", "armadura-arcana": "",
	} {
		spell, found := SpellByID(id)
		if !found {
			t.Fatalf("a magia %s não está no catálogo", id)
		}
		if got := SpellResistanceWritten(spell); got != want {
			t.Errorf("%s: a resistência saiu %q, e o livro diz %q", id, got, want)
		}
	}
	for _, spell := range Catalogs().Spells {
		if spell.Resistance != "" && SpellResistanceWritten(spell) == spell.Resistance {
			t.Errorf("%s: a resistência %q não diz o que se testa", spell.ID, spell.Resistance)
		}
	}
}

// O pré-requisito sai por extenso, com o nome de quem é pedido, e nunca o id.
func TestThePowerSaysWhatItRequires(t *testing.T) {
	for id, want := range map[string]string{
		"acuidade-com-arma":      "Des 1",
		"class.bucaneiro.aparar": "Esgrimista",
		"corpo-aberrante":        "outro poder da Tormenta",
		"asas-insetoides":        "4 outros poderes da Tormenta",
		"legiao-aberrante":       "Anatomia Insana, 3 outros poderes da Tormenta",
	} {
		if got := PowerRequirements(id); got != want {
			t.Errorf("%s: o pré-requisito saiu %q, e devia ser %q", id, got, want)
		}
	}
	for id := range ClassPowers() {
		if written := PowerRequirements(id); strings.Contains(written, "class.") {
			t.Errorf("%s: o pré-requisito cita um id: %q", id, written)
		}
	}
}

// Toda magia diz sobre o que ela age, nas palavras do livro: o Alvo, a Área ou o Efeito. A forma
// vale para as 198; o valor se prende só onde há armadilha.
func TestEverySpellSaysWhatItActsOn(t *testing.T) {
	shape := regexp.MustCompile(`^(Alvo|Alvos|Área|Efeito|Alvo ou Área): \S`)
	spells := Catalogs().Spells
	for _, spell := range spells {
		if !shape.MatchString(spell.Targeting) {
			t.Errorf("%s (p%d): %q não é um alvo do livro", spell.ID, spell.BookPage, spell.Targeting)
		}
	}
	if len(spells) != 198 {
		t.Fatalf("o catálogo tem %d magias, e o livro tem 198", len(spells))
	}
	for id, want := range map[string]string{
		"relampago":      "Área: linha de 30m",
		"dissipar-magia": "Alvo ou Área: 1 criatura ou 1 objeto mágico ou esfera com 3m de raio",
		"sono":           "Alvo: 1 humanoide",
	} {
		if spell, _ := SpellByID(id); spell.Targeting != want {
			t.Errorf("%s: saiu %q, e o livro diz %q", id, spell.Targeting, want)
		}
	}
}

// A magia diz o que a linha dela diz no livro, inclusive onde o motor guarda outra coisa: o custo de
// ação de "duas rodadas" é uma decisão à parte, mas a tela não pode trocar o texto.
func TestTheSpellLineReadsLikeTheBook(t *testing.T) {
	for id, want := range map[string]struct{ execution, reach, resistance string }{
		"relampago-flamejante-de-reynard": {"duas rodadas", "Médio", "Reflexos reduz à metade"},
		"cupula-de-repulsao":              {"Padrão", "Pessoal", "Vontade anula"},
		"conjurar-monstro":                {"Completa", "Curto", ""},
		"runa-de-protecao":                {"1 hora", "Toque", "varia (veja o texto)"},
		"sonho":                           {"10 minutos", "Ilimitado", ""},
		"roubar-a-alma":                   {"Padrão", "Curto", "Vontade parcial"},
		"controlar-o-clima":               {"Completa", "2km", ""},
		"desejo":                          {"Completa", "veja texto", "veja texto"},
		"luz":                             {"Padrão", "Curto", "Vontade anula (veja texto)"},
		"curar-ferimentos":                {"Padrão", "Toque", ""},
		"assassino-fantasmagorico":        {"Padrão", "Longo", "Vontade anula, Fortitude parcial"},
	} {
		spell, found := SpellByID(id)
		if !found {
			t.Fatalf("a magia %s não está no catálogo", id)
		}
		if got := SpellExecutionWritten(spell); got != want.execution {
			t.Errorf("%s: a execução saiu %q, e o livro diz %q", id, got, want.execution)
		}
		if got := SpellRangeWritten(spell); got != want.reach {
			t.Errorf("%s: o alcance saiu %q, e o livro diz %q", id, got, want.reach)
		}
		if got := SpellResistanceWritten(spell); got != want.resistance {
			t.Errorf("%s: a resistência saiu %q, e o livro diz %q", id, got, want.resistance)
		}
	}
}

// O texto do livro não mexe no custo de ação: "1 hora" continua custando o que o motor já cobra.
func TestTheBookTextDoesNotChangeTheActionCost(t *testing.T) {
	for _, id := range []string{"runa-de-protecao", "sonho", "banimento", "mata-dragao", "relampago-flamejante-de-reynard"} {
		if spell, _ := SpellByID(id); spell.Execution != "completa" {
			t.Errorf("%s: o custo de ação virou %q, e a decisão do dono é não mexer nele", id, spell.Execution)
		}
	}
}

// A duração sai como o livro escreve, e nenhuma magia fica sem ela.
func TestEverySpellSaysHowLongItLasts(t *testing.T) {
	for _, spell := range Catalogs().Spells {
		if SpellDurationWritten(spell) == "" {
			t.Errorf("%s (p%d) não diz a duração", spell.ID, spell.BookPage)
		}
	}
	for id, want := range map[string]string{
		"relampago":          "instantânea",
		"runa-de-protecao":   "permanente até ser descarregada",
		"hipnotismo":         "1d4 rodadas",
		"anular-a-luz":       "ver texto",
		"queda-suave":        "até chegar ao solo ou cena, o que vier primeiro",
		"telecinesia":        "sustentada ou instantânea (veja texto)",
		"palavra-primordial": "instantânea ou veja texto",
		"servos-invisiveis":  "1 cena",
	} {
		spell, _ := SpellByID(id)
		if got := SpellDurationWritten(spell); got != want {
			t.Errorf("%s: a duração saiu %q, e o livro diz %q", id, got, want)
		}
	}
}
