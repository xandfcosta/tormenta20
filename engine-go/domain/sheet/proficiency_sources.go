package sheet

import (
	"fmt"
	"slices"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// DE ONDE VEM CADA PROFICIÊNCIA DA FICHA: a classe, a raça, o poder Proficiência e o que um poder dá inteiro. É a
// regra que o painel desenha e que o comando confere — a proficiência que tem origem não se desmarca na mão, e o
// "Restaurar padrão" volta ao que as origens dão.

// everyoneStartsWith é a proficiência que ninguém precisa ganhar.
//
// p142: *"Armas Simples. […] Todos os personagens sabem usar armas simples."*
// Ela aparece na lista mesmo assim, e marcada, porque a lista é a resposta à
// pergunta "com o que eu sei lutar?" — esconder a resposta mais comum obrigaria
// o jogador a saber a regra de cor.
const everyoneStartsWith = "armas-simples"

// everyoneSourceLabel é o que a etiqueta diz quando a proficiência não vem de
// classe nenhuma.
const everyoneSourceLabel = "Todas as classes"

// SavedProficiencies lê o blob da coluna `proficiencies`.
//
// Blob CORROMPIDO vira conjunto VAZIO, e não erro: a coluna é um `string[]` cru
// e a ficha inteira não pode deixar de abrir porque uma linha do banco está
// torta. Sem proficiência nenhuma é um estado legítimo (um arcanista de nível 1
// chega perto disso), então a degradação é para um estado que a tela sabe
// desenhar.
func SavedProficiencies(blob string) map[string]bool {
	return ToStringSet(UnmarshalStrings(blob))
}

// SheetProficiency é a proficiência que o motor usa, para a Mochila avisar do mesmo item que ele
// penaliza: a coluna gravada e o que os poderes e as habilidades de raça concedem (`engine.ProficiencyOf`).
// Sem o motor, ou com a ficha ilegível, fica a coluna: avisar a mais é melhor que calar uma penalidade.
func SheetProficiency(dto CharacterDTO) engine.Proficiency {
	saved := engine.Proficiency{Saved: SavedProficiencies(dto.Proficiencies)}
	if dto.Ruleset == nil {
		return saved
	}
	ec, err := EngineCharacterFrom(dto)
	if err != nil {
		return saved
	}
	return dto.Ruleset.ProficiencyOf(ec)
}

// ClassProficiencySources diz, por categoria, QUAIS classes a concedem.
//
// # As duas linhas de base
//
//  1. `armas-simples` é de todo mundo (p142), e por isso a fonte dela é a frase
//     "Todas as classes" em vez de um nome de classe.
//
//  2. Quem sabe usar armadura PESADA sabe usar a LEVE. **Isso o livro não
//     escreve** — a p148 define as duas categorias e a penalidade por não
//     proficiência, e não há linha dizendo que uma implica a outra. É decisão de
//     produto, e é a que NÃO machuca: sem ela, "restaurar o padrão de classe"
//     tiraria a armadura leve de um guerreiro, e o motor passaria a aplicar a
//     penalidade da p148 num personagem treinado em algo mais pesado. Está aqui
//     explícita para poder ser revista de propósito, e não redescoberta como
//     defeito.
func ClassProficiencySources(dto CharacterDTO) map[string][]string {
	ofClass := book.ProficienciesByClass()
	sources := map[string][]string{everyoneStartsWith: {everyoneSourceLabel}}
	// SÓ A PRIMEIRA CLASSE: "não ganha as perícias treinadas ou proficiências da nova classe"
	// (p35). As outras não entram no padrão, e por isso o "Restaurar" não as dá.
	for _, cl := range dto.Classes[:min(1, len(dto.Classes))] {
		concede := ofClass[cl.ClassName]
		for _, key := range concede {
			sources[key] = append(sources[key], cl.ClassName)
			if key == "armaduras-pesadas" {
				sources["armaduras-leves"] = append(sources["armaduras-leves"], cl.ClassName)
			}
		}
	}
	for key := range sources {
		sources[key] = withoutRepeats(sources[key])
	}
	return sources
}

// withoutRepeats tira o nome duplicado de quem tem a mesma classe duas vezes —
// impossível hoje, e a etiqueta "Padrão: Guerreiro, Guerreiro" seria o sintoma.
func withoutRepeats(names []string) []string {
	seen := map[string]bool{}
	unique := names[:0]
	for _, name := range names {
		if seen[name] {
			continue
		}
		seen[name] = true
		unique = append(unique, name)
	}
	return unique
}

// RaceProficiencySources diz, por categoria, QUAIS raças a concedem.
func RaceProficiencySources(dto CharacterDTO) map[string][]string {
	out := map[string][]string{}
	for _, r := range dto.Races {
		for _, key := range book.RaceProficiencies(r.Race) {
			out[key] = append(out[key], book.RaceLabel(r.Race))
		}
	}
	return out
}

// PowerProficiencySources diz, por categoria, se o poder Proficiência a
// concede (p129).
func PowerProficiencySources(dto CharacterDTO) map[string][]string {
	out := map[string][]string{}
	for _, key := range PowerProficiencies(dto.PowerChoices) {
		out[key] = []string{"Proficiência"}
	}
	return out
}

// ProficiencyGranters são as ORIGENS da categoria — classes, raças, o poder Proficiência e o que um poder de classe
// ou uma habilidade de raça dá inteira (o Pistoleiro, p48) —, na ordem em que a etiqueta as diz.
func ProficiencyGranters(dto CharacterDTO, key string) []string {
	out := append([]string{}, ClassProficiencySources(dto)[key]...)
	out = append(out, RaceProficiencySources(dto)[key]...)
	out = append(out, PowerProficiencySources(dto)[key]...)
	return append(out, WholeProficiencySources(dto)[key]...)
}

// WholeProficiencySources diz, por categoria, quem a dá INTEIRA pelo motor: a categoria entra marcada e travada,
// e sai com o poder, sem passar pela coluna (decisão do dono).
func WholeProficiencySources(dto CharacterDTO) map[string][]string {
	out := map[string][]string{}
	for _, granted := range SheetProficiency(dto).Granted {
		if granted.Whole() && !slices.Contains(out[granted.Category], granted.Source) {
			out[granted.Category] = append(out[granted.Category], granted.Source)
		}
	}
	return out
}

// ClassDefaultProficiencies é o alvo do "Restaurar padrão": tudo o que as classes, as
// raças e o poder Proficiência concedem, e nada do que foi acrescentado na mão.
func ClassDefaultProficiencies(dto CharacterDTO) []string {
	standard := []string{}
	for _, cat := range book.ProficiencyCategories {
		if len(ProficiencyGranters(dto, cat.Key)) > 0 {
			standard = append(standard, cat.Key)
		}
	}
	return standard
}

// ToggledProficiency devolve o conjunto DEPOIS de ligar ou desligar uma.
//
// A saída sai na ordem do catálogo e não na de chegada: o blob é lido por
// pessoa numa revisão de banco, e uma ordem estável faz o diff de duas gravações
// significar alguma coisa.
func ToggledProficiency(dto CharacterDTO, key string) ([]string, error) {
	if !book.IsProficiencyCategory(key) {
		return nil, fmt.Errorf("proficiência %q não existe: são %s",
			key, strings.Join(book.ProficiencyKeys(), ", "))
	}
	found := SavedProficiencies(dto.Proficiencies)
	// O QUE TEM ORIGEM NÃO SE DESMARCA NA MÃO (decisão do dono):
	// desmarcar deixaria a ficha dizendo que a classe, a raça ou o poder dão
	// uma proficiência que ela não tem. Ela sai com a origem.
	if granters := ProficiencyGranters(dto, key); found[key] && len(granters) > 0 {
		return nil, fmt.Errorf("A proficiência em %s vem de %s, e sai com a origem, não na mão",
			book.ProficiencyLabel(key), strings.Join(granters, ", "))
	}
	// E a que um poder PEDE também fica: o Foco em Arma tem a proficiência com
	// a arma como pré-requisito (p128).
	if power, needed := ProficienciesTheChoicesNeed(dto)[key]; found[key] && needed {
		return nil, fmt.Errorf("O %s pede a proficiência em %s: troque a escolha dele antes, em Por nível",
			power, book.ProficiencyLabel(key))
	}
	found[key] = !found[key]
	after := make([]string, 0, len(found))
	for _, cat := range book.ProficiencyCategories {
		if found[cat.Key] {
			after = append(after, cat.Key)
		}
	}
	return after, nil
}
