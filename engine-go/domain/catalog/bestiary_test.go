package catalog

import (
	"encoding/json"
	"testing"
)

// O bestiário — 80 verbetes transcritos do livro.
//
// A regra da casa para catálogo é SCHEMA no dump, não um `expect` por campo
// repetindo o mesmo número: prender a tabela inteira só transcreve o erro para
// um segundo lugar. O que se prende é a EXCEÇÃO — a armadilha da tabela.
//
// Aqui a armadilha é o atributo AUSENTE. O livro escreve `Int —` no Zumbi, no
// Esqueleto, no Golem de Ferro e em mais seis, e `For —` na Aparição: a
// criatura não TEM aquele atributo. A importação inventava um número no lugar
// — o Glop ficou com `Int -5` —, e um número diz outra coisa: que ele tem
// Inteligência, muito baixa. São dez casos, e é exatamente o tipo de dado que
// alguém "conserta" de volta para zero achando que é um buraco.

type monsterRow struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Kind         string `json:"tipo"`
	Size         string `json:"size"`
	HP           int    `json:"hp"`
	Defense      int    `json:"defesa"`
	Strength     *int   `json:"forca"`
	Dexterity    *int   `json:"destreza"`
	Constitution *int   `json:"constituicao"`
	Intelligence *int   `json:"inteligencia"`
	Wisdom       *int   `json:"sabedoria"`
	Charisma     *int   `json:"carisma"`
	Skills       *[]struct {
		Name  string `json:"name"`
		Bonus int    `json:"bonus"`
		Note  string `json:"nota"`
	} `json:"skills"`
	Treasure string `json:"tesouro"`
	BookPage int    `json:"bookPage"`
}

func lerBestiario(t *testing.T) []monsterRow {
	t.Helper()
	raw, err := resourceJSON("bestiary")
	if err != nil {
		t.Fatalf("ler bestiary.json: %v", err)
	}
	var rows []monsterRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatalf("bestiary.json não casa com o schema: %v", err)
	}
	return rows
}

// O schema: o que NUNCA pode faltar, e a faixa de página do capítulo.
//
// O campo esquecido no verbete em Go sai como ZERO, e não como ausente. Por isso só se cobram os zeros impossíveis:
// numa resistência ou na Iniciativa, zero é um valor do livro.
func TestBestiarySchema(t *testing.T) {
	rows := lerBestiario(t)
	if len(rows) != 80 {
		t.Fatalf("verbetes=%d, queria 80", len(rows))
	}
	seen := map[string]bool{}
	for _, m := range rows {
		if m.ID == "" || m.Name == "" || m.Kind == "" || m.Size == "" {
			t.Errorf("%q: identidade incompleta", m.Name)
		}
		if seen[m.ID] {
			t.Errorf("id repetido: %q", m.ID)
		}
		seen[m.ID] = true
		if m.HP <= 0 || m.Defense <= 0 {
			t.Errorf("%q: %d PV e Defesa %d — toda criatura do livro tem os dois acima de zero", m.Name, m.HP, m.Defense)
		}
		if m.Skills == nil {
			t.Errorf("%q: skills ausente — vazio é uma lista vazia, não um buraco", m.Name)
		}
		if m.Treasure == "" {
			t.Errorf("%q: tesouro vazio — o livro dá um a todo verbete", m.Name)
		}

		// O capítulo do bestiário. Uma página fora da faixa é transcrição
		// errada, e foi assim que verbetes ficaram com números do vizinho.
		if m.BookPage < 286 || m.BookPage > 316 {
			t.Errorf("%q: p%d fora do capítulo (286–316)", m.Name, m.BookPage)
		}
	}
}

// A exceção presa pelo nome: quem NÃO tem um atributo, e qual.
//
// Prender o conjunto inteiro (e não só "existe algum nulo") é de propósito: o
// risco real é alguém preencher um deles de volta com zero, e uma asserção
// frouxa passaria verde com nove dos dez consertados.
func TestBestiaryMissingAttribute(t *testing.T) {
	noAttribute := map[string]string{
		"zumbi":                 "inteligencia",
		"esqueleto":             "inteligencia",
		"esqueleto-elite":       "inteligencia",
		"turba-zumbi":           "inteligencia",
		"golem-de-ferro":        "inteligencia",
		"glop":                  "inteligencia",
		"colosso-supremo":       "inteligencia",
		"falange":               "inteligencia",
		"engenho-guerra-goblin": "inteligencia",
		"aparicao":              "forca",
	}
	attributes := func(m monsterRow) map[string]*int {
		return map[string]*int{
			"forca": m.Strength, "destreza": m.Dexterity, "constituicao": m.Constitution,
			"inteligencia": m.Intelligence, "sabedoria": m.Wisdom, "carisma": m.Charisma,
		}
	}

	findings := map[string]string{}
	for _, m := range lerBestiario(t) {
		for name, v := range attributes(m) {
			if v == nil {
				findings[m.ID] = name
			}
		}
	}
	for id, field := range noAttribute {
		if findings[id] != field {
			t.Errorf("%s: o livro marca %s com travessão, e o catálogo tem %v",
				id, field, findings[id])
		}
	}
	for id, field := range findings {
		if noAttribute[id] != field {
			t.Errorf("%s: %s virou ausente e não está na lista do livro", id, field)
		}
	}
}
