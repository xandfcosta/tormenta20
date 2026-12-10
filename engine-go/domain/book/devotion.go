package book

import (
	"slices"
	"strings"
	"sync"

	"t20engine/domain/catalog/transcript"
)

// As devoções que não são um dos vinte deuses: quem cultua o Panteão (p57), o Paladino do Bem (p82) e
// quem serve a Tauron, que morreu na luta contra a Tormenta (p25) e por isso não concede nada.
const (
	DevotionPantheon = "panteao"
	DevotionOfGood   = "bem"
	DevotionTauron   = "tauron"
)

// DevotionName é o nome da devoção de id dado.
func DevotionName(id string) string {
	switch id {
	case DevotionPantheon:
		return "Panteão"
	case DevotionOfGood:
		return "Paladino do Bem"
	case DevotionTauron:
		return "Tauron"
	}
	return GodName(id)
}

// DevotionWritten é a devoção como a ficha a escreve no cabeçalho.
//
//	DevotionWritten("khalmyr") // "Devoto de Khalmyr"
func DevotionWritten(id string) string {
	switch id {
	case DevotionPantheon:
		return "Devoto do Panteão"
	case DevotionOfGood:
		return "Paladino do Bem"
	}
	return "Devoto de " + DevotionName(id)
}

// GrantedPower é um poder que o deus concede a quem é devoto dele.
type GrantedPower = transcript.GrantedPower

// GrantedPowersOf são os poderes que o deus concede, em ordem alfabética, que é a do verbete do deus no livro.
// O Panteão, o Paladino do Bem e Tauron não concedem nenhum.
//
//	GrantedPowersOf("khalmyr") // Coragem Total, Dom da Verdade, Espada Justiceira, Reparar Injustiça
func GrantedPowersOf(god string) []GrantedPower {
	out := []GrantedPower{}
	for _, power := range grantedPowersInBookOrder() {
		if slices.Contains(power.Gods, god) {
			out = append(out, power)
		}
	}
	return out
}

// GrantedPowerName é o nome do poder concedido pelo id do catálogo, para a tela. Um id que o livro não tem volta
// como está: é a ficha que guardava um nome que o mapa da migração não conhecia, e o nome é o que ela tinha.
//
//	GrantedPowerName("dom-da-verdade") // "Dom da Verdade"
func GrantedPowerName(id string) string {
	for _, power := range transcript.GrantedPowers {
		if power.ID == id {
			return power.Name
		}
	}
	return id
}

// grantedPowersInBookOrder são os poderes concedidos ordenados uma vez, na ordem alfabética: a ficha pergunta os
// de um deus várias vezes por página. A ordenação é numa cópia, porque a fatia é a do livro.
var grantedPowersInBookOrder = sync.OnceValue(func() []GrantedPower {
	powers := slices.Clone(transcript.GrantedPowers)
	slices.SortFunc(powers, func(a, b GrantedPower) int { return strings.Compare(KeyOfName(a.Name), KeyOfName(b.Name)) })
	return powers
})

// CatalogGods são os deuses que o catálogo do mestre mostra: os vinte do livro e Tauron, morto, na ordem
// de nome. Ele mora aqui e não em `transcript.Gods` porque aquela lista é conferida contra os verbetes do
// Capítulo 1, e o livro não tem verbete de quem já morreu.
func CatalogGods() []God {
	_, _, gods := CharacterCatalogs()
	all := append(slices.Clone(gods), God{Dead: true, God: transcript.God{
		ID: DevotionTauron, Name: "Tauron", BookPage: 25,
		Portfolio: "Deus da Força. Morreu na luta contra Aharadak, e o corpo dele está estirado sobre Tiberus.",
	}})
	slices.SortStableFunc(all, func(a, b God) int { return strings.Compare(a.Name, b.Name) })
	return all
}

// GodEnergy é a energia que o deus canaliza — "positiva", "negativa" ou "qualquer" —, vazia no id que não é deus.
//
//	book.GodEnergy("khalmyr") // "positiva"
func GodEnergy(id string) string {
	for _, god := range CatalogGods() {
		if god.ID == id {
			return god.Energy
		}
	}
	return ""
}
