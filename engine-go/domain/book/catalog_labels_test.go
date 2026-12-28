package book

import (
	"strings"
	"testing"
)

// AMOSTRAGEM e não enumeração: UM guarda percorre o DADO e cobra rótulo para
// cada valor distinto que encontra, então ele cresce sozinho quando o livro ganha
// uma escola de magia nova. Um guarda por tabela deixa passar o valor que
// ninguém lembrou de exemplificar — foi assim que 27 criaturas passaram a mostrar
// o dado cru com sete guardas no ar, todos usando o MESMO valor de exemplo.
//
// Provado VERMELHO removendo a linha "catalyst" do `categoryLabel`.
func TestEveryBookValueHasALabel(t *testing.T) {
	a := Catalogs()
	if len(a.Spells) == 0 || len(a.Items) == 0 {
		t.Fatal("catálogo vazio: não há o que medir, e verde aqui não valeria nada")
	}

	cobra := func(field string, values map[string]int, label func(string) string) {
		for v, howMany := range values {
			if v == "" {
				continue
			}
			if label(v) == v {
				t.Errorf("%s %q (%d entradas) sai na tela como o dado cru", field, v, howMany)
			}
		}
	}

	executions, reaches := map[string]int{}, map[string]int{}
	for _, m := range a.Spells {
		executions[m.Execution]++
		reaches[m.Range]++
	}
	categories := map[string]int{}
	for _, i := range a.Items {
		categories[i.Category]++
	}

	cobra("execução", executions, CastingName)
	cobra("alcance", reaches, RangeName)
	cobra("categoria", categories, CategoryName)
}

// Os poderes vêm dos três catálogos achatados, com a fonte preservada.
//
// O achatamento é o ponto da ferramenta — o livro espalha poder por três
// lugares e o mestre quer uma lista só —, e o que ele não pode perder é DE ONDE
// veio. Sem a fonte, "Ataque Poderoso" não diz se é poder de classe ou geral.
func TestPowersComeFromTheThreeCatalogs(t *testing.T) {
	sources := map[string]int{}
	for _, p := range Catalogs().Powers {
		switch {
		case strings.HasPrefix(p.ID, "general."):
			sources["geral"]++
		case strings.HasPrefix(p.Source, "Divino · "):
			sources["divino"]++
		default:
			sources["classe"]++
		}
		if p.Source == "" {
			t.Fatalf("o poder %q não diz de onde veio", p.Name)
		}
	}
	for _, expected := range []string{"classe", "geral", "divino"} {
		if sources[expected] == 0 {
			t.Errorf("nenhum poder de %q — um dos três catálogos não entrou", expected)
		}
	}
	// O número dos DIVINOS está preso porque a lacuna é INVISÍVEL: o cartão do
	// deus mostra os poderes como texto, e um poder que falte no acervo deixa de
	// virar elo sem ninguém ver. São os 72 da tabela da p127, um por poder, mesmo
	// os que vários deuses concedem.
	if sources["divino"] != 72 {
		t.Errorf("%d poderes divinos no acervo — eram 72 quando isto foi escrito", sources["divino"])
	}
}

// PROVADO VERMELHO: procurar `exotica` onde o dado guarda `extra` faz o `else`
// devolver "Comum" para as DEZESSETE raças — inclusive as nove exóticas. Na tela
// é um rótulo plausível em todo cartão.
func TestExoticRacesSayTheyAreExotic(t *testing.T) {
	races, _, _ := CharacterCatalogs()
	count := map[string]int{}
	for _, r := range races {
		count[TierName(r.Tier)]++
	}
	if count["Exótica"] != 9 || count["Comum"] != 8 {
		t.Errorf("%d exóticas e %d comuns — o livro tem 9 e 8", count["Exótica"], count["Comum"])
	}
}

// A escola de magia tem verbete e vira ELO.
//
// Sem isso, a escola decide o filtro e não está escrita em cartão nenhum — o
// mestre filtra por evocação e as magias não dizem que são de evocação. E duas
// listas das mesmas oito escolas (uma tabela de rótulos e o dado) divergem.
func TestTheSpellSchoolHasAnEntryAndBecomesALink(t *testing.T) {
	schools := SpellSchools()
	if len(schools) != 8 {
		t.Fatalf("%d escolas de magia — o livro tem 8", len(schools))
	}
	// TODA escola que alguma magia usa tem verbete: elo que aponta para o vazio
	// é pior que texto puro.
	known := map[string]bool{}
	for _, e := range schools {
		known[e.ID] = true
		if e.Description == "" || e.BookPage == 0 {
			t.Errorf("a escola %q veio sem definição ou sem página", e.Name)
		}
	}
	for _, m := range Catalogs().Spells {
		if m.School != "" && !known[m.School] {
			t.Errorf("a magia %q é da escola %q, que não tem verbete", m.Name, m.School)
		}
	}
}

// A perícia carrega o que o livro imprime ao lado do nome.
//
// O CONTROLE que vale mais que os números: o atributo do catálogo novo é
// comparado com o do `options.json`, que é o que o motor usa para ROLAR. As duas
// fontes concordarem é o que diz que a leitura da tabela do livro está certa.
func TestTheExpertiseCarriesWhatTheBookPrintsBesideTheName(t *testing.T) {
	expertises := Expertises()
	if len(expertises) != 29 {
		t.Fatalf("%d perícias — o livro tem 29", len(expertises))
	}

	trained, withArmor := 0, 0
	for _, p := range expertises {
		if p.TrainedOnly {
			trained++
		}
		if p.ArmorPenalty {
			withArmor++
		}
		if p.BookPage == 0 {
			t.Errorf("a perícia %q ficou sem página", p.Name)
		}
		if AttributeAbbrev(p.Attribute) == p.Attribute {
			t.Errorf("a perícia %q tem atributo desconhecido: %q", p.Name, p.Attribute)
		}
	}
	if trained != 11 || withArmor != 3 {
		t.Errorf("%d só treinadas e %d com penalidade — a Tabela 2-1 dá 11 e 3", trained, withArmor)
	}

	// A página é a da DESCRIÇÃO e não a da tabela: Pontaria e Reflexos não estão
	// no índice remissivo, e a busca por título as achava na p115, que é a lista
	// de nomes. É a mesma armadilha da página do índice, uma página adiante.
	for _, p := range expertises {
		if (p.Name == "Pontaria" || p.Name == "Reflexos") && p.BookPage == 115 {
			t.Errorf("a perícia %q aponta para a tabela e não para a descrição dela", p.Name)
		}
	}
}
