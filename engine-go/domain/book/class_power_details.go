package book

import (
	"slices"
	"sync"

	"t20engine/domain/engine"
)

// DOIS RECORTES do `class-powers` que o catálogo tipado não expunha (ALE-278).
//
// O `ClassPower` guarda id, nome, classe, nível e descrição — o que a lista de
// poderes desenha. Estes dois leem campos que ela não carrega: os MODIFICADORES
// (para saber que flag um poder liga) e o bloco de ESCOLHA (para saber que magia
// um poder ensina).
//
// Eles moravam na cena da ficha, lendo `catalog.Resource("class-powers")`
// direto — duas vezes, em dois arquivos, com o mesmo `Unmarshal` anônimo. É a
// mesma forma do `items.go` da forja e do improviso do trilho do mestre, e vêm
// para cá pela mesma regra: **o destino de uma função é a DEPENDÊNCIA dela.**

// ClassPowerFlags mapeia id do poder → flag que os modificadores dele ligam.
func ClassPowerFlags() map[string]string {
	findings := map[string]string{}
	for _, p := range ClassPowersWithModifiers() {
		for _, m := range p.Modifiers {
			if m.Condition != nil && m.Condition.C == "flagOn" && m.Condition.Flag != "" {
				findings[p.ID] = m.Condition.Flag
				break
			}
		}
	}
	return findings
}

// PowerModifiers é um poder de classe com os modificadores dele, que é tudo o
// que as duas perguntas deste arquivo precisam.
type PowerModifiers struct {
	ID        string            `json:"id"`
	Modifiers []engine.Modifier `json:"modifiers"`
}

// ClassPowersWithModifiers devolve o par id e modificadores de cada poder de
// classe, tirado da leitura única (`resolvedClassPowers`): é a mesma forma que
// o `GeneralPowersWithModifiers` devolve, e os leitores dos dois a percorrem
// juntos. A lista é montada uma vez, e quem chama recebe uma cópia.
func ClassPowersWithModifiers() []PowerModifiers {
	return slices.Clone(classPowersWithModifiersOnce())
}

var classPowersWithModifiersOnce = sync.OnceValue(func() []PowerModifiers {
	powers := resolvedClassPowers()
	out := make([]PowerModifiers, len(powers))
	for i, p := range powers {
		out[i] = PowerModifiers{ID: p.ID, Modifiers: p.Modifiers}
	}
	return out
})

// GeneralPowersWithModifiers é o mesmo par para os poderes GERAIS, e ele nasceu
// com a isenção do Fanático (p128): o `book.GeneralPower` é uma visão de TELA —
// id, nome, descrição, página — e não carrega modificador nenhum, então quem
// precisa saber o que um poder geral CONCEDE não tinha a quem perguntar.
//
// A ficha o pergunta a cada página: a lista é lida do livro em Go uma vez, e
// quem chama recebe uma cópia.
func GeneralPowersWithModifiers() []PowerModifiers {
	return slices.Clone(generalPowersWithModifiersOnce())
}

var generalPowersWithModifiersOnce = sync.OnceValue(powerModifiersFromTranscript)

// PowerTeachingSpells é um poder que ENSINA magia, com o que ele oferece.
type PowerTeachingSpells struct {
	ID   string
	Name string
	// Options mapeia o id da escolha para o NOME da magia, que é o que a `note`
	// do catálogo guarda.
	Options map[string]string
}

// PowersThatTeachSpells são os poderes cujo bloco de escolha concede magia.
func PowersThatTeachSpells() []PowerTeachingSpells {
	return slices.Clone(powersThatTeachSpellsOnce())
}

var powersThatTeachSpellsOnce = sync.OnceValue(func() []PowerTeachingSpells {
	// A lista, e não o `ClassPowers()`: a tela escreve as magias na ordem dos poderes, e o mapa a embaralharia.
	outside := []PowerTeachingSpells{}
	for _, p := range resolvedClassPowers() {
		if p.Choice == nil || p.Choice.GrantsSpellAttribute == "" {
			continue
		}
		options := map[string]string{}
		for _, o := range p.Choice.Options {
			options[o.ID] = o.Note
		}
		outside = append(outside, PowerTeachingSpells{ID: p.ID, Name: p.Name, Options: options})
	}
	return outside
})
