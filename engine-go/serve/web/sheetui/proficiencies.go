package sheetui

import (
	"fmt"
	"slices"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// AS PROFICIÊNCIAS como dado.
//
// A tabela de "que classe sabe usar o quê" é dado transcrito do livro, então
// mora onde o dado transcrito mora: o campo `proficiencies` de
// `transcript.Classes`, ao lado da página. O que sobra aqui é só a
// RESOLUÇÃO — juntar as classes e as raças do personagem (o Vanguardista do
// kliren dá armas de fogo, ALE-493), aplicar as duas linhas de base e dizer
// quais categorias ele tem.
//
// Ser proficiente ou não é o que a Mochila lê para avisar "sem proficiência"
// (p142: −5 no ataque; a penalidade da armadura nas perícias de Força e
// Destreza) — esta aba é onde esse aviso se resolve.

// As sete categorias moram no `book` (`ProficiencyCategories`), e não aqui: três
// transcrições da mesma lista já conviveram sem ninguém notar.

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

// sheetProficiency é uma linha do painel.
type sheetProficiency struct {
	Key   string
	Label string
	// Has é o estado GUARDADO — o que o personagem de fato tem, depois de
	// qualquer ajuste manual.
	Has bool
	// FromClass é o que as classes concedem por si. Ela existe separada de `Has`
	// para o jogador distinguir o que marcou na mão do que tem origem — e o que
	// tem origem não se desmarca na mão (ALE-510).
	FromClass bool
	// FromRace marca a concessão que é SÓ da raça — o Vanguardista do kliren
	// (ALE-493) —, para o selo dizer "raça" e não "classe".
	FromRace bool
	// FromPower marca a concessão que é SÓ do poder Proficiência (p129,
	// ALE-510), para o selo dizer "poder".
	FromPower bool
	// Origin é a frase da linha TRAVADA — "vem de Guerreiro", "o Foco em Arma
	// pede" —, vazia quando a linha se marca e desmarca na mão. A linha
	// travada não é botão: o servidor recusaria o toque (ALE-510).
	Origin string
	// Sources são as classes e raças que concedem, para a etiqueta explicar de
	// onde vem.
	Sources []string
	// Partial é a PARTE da categoria que um poder ou uma habilidade de raça dá, escrita: "Armeiro: as corpo
	// a corpo" (p68). Ela não marca a linha — a categoria inteira a pessoa não sabe —, e a arma que ela
	// alcança perde o –5 no motor (`engine.ProficiencyOf`).
	Partial []string
}

// Badge é o selo de fábrica: "classe", ou "raça" quando só a raça concede.
func (p sheetProficiency) Badge() string {
	if p.FromRace {
		return "raça"
	}
	if p.FromPower {
		return "poder"
	}
	return "classe"
}

// proficiencyGroup é um dos dois blocos do painel.
type proficiencyGroup struct {
	Title string
	Rows  []sheetProficiency
}

// proficiencyGroupsOf monta as sete linhas nos dois grupos.
func proficiencyGroupsOf(dto sheet.CharacterDTO) []proficiencyGroup {
	found := savedProficiencies(dto.Proficiencies)
	sources := proficiencySources(dto)
	byRace := raceProficiencySources(dto)
	byPower := powerProficiencySources(dto)
	needed := sheet.ProficienciesTheChoicesNeed(dto)
	partial := partialProficienciesOf(dto)

	byGroup := map[string]*proficiencyGroup{}
	order := []string{book.WeaponGroup, book.ArmorGroup}
	for _, title := range order {
		byGroup[title] = &proficiencyGroup{Title: title}
	}
	for _, cat := range book.ProficiencyCategories {
		g := byGroup[cat.Group]
		has := found[cat.Key] || len(grantedWholeSources(dto)[cat.Key]) > 0
		// A PARTE só se diz a quem não tem a categoria inteira: na anã guerreira, que sabe as marciais, a
		// nota do Heredrimm repetiria o que a linha já diz.
		notes := partial[cat.Key]
		if has {
			notes = nil
		}
		g.Rows = append(g.Rows, sheetProficiency{
			Key:       cat.Key,
			Label:     cat.Label,
			Has:       has,
			FromClass: len(sources[cat.Key]) > 0,
			FromRace:  len(sources[cat.Key]) == 0 && len(byRace[cat.Key]) > 0,
			FromPower: len(sources[cat.Key]) == 0 && len(byRace[cat.Key]) == 0 && len(byPower[cat.Key]) > 0,
			Sources:   grantersOf(dto, cat.Key),
			Origin:    lockedOrigin(has, grantersOf(dto, cat.Key), needed[cat.Key]),
			Partial:   notes,
		})
	}
	return []proficiencyGroup{*byGroup[book.WeaponGroup], *byGroup[book.ArmorGroup]}
}

// savedProficiencies lê o blob da coluna `proficiencies`.
//
// Blob CORROMPIDO vira conjunto VAZIO, e não erro: a coluna é um `string[]` cru
// e a ficha inteira não pode deixar de abrir porque uma linha do banco está
// torta. Sem proficiência nenhuma é um estado legítimo (um arcanista de nível 1
// chega perto disso), então a degradação é para um estado que a tela sabe
// desenhar.
func savedProficiencies(blob string) map[string]bool {
	return sheet.ToStringSet(sheet.UnmarshalStrings(blob))
}

// proficiencyOfTheSheet é a proficiência que o motor usa, para a Mochila avisar do mesmo item que ele
// penaliza: a coluna gravada e o que os poderes e as habilidades de raça concedem (`engine.ProficiencyOf`).
// Sem o motor, ou com a ficha ilegível, fica a coluna: avisar a mais é melhor que calar uma penalidade.
func proficiencyOfTheSheet(dto sheet.CharacterDTO) engine.Proficiency {
	saved := engine.Proficiency{Saved: savedProficiencies(dto.Proficiencies)}
	if dto.Ruleset == nil {
		return saved
	}
	ec, err := sheet.EngineCharacterFrom(dto)
	if err != nil {
		return saved
	}
	return dto.Ruleset.ProficiencyOf(ec)
}

// proficiencySources diz, por categoria, QUAIS classes a concedem.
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
func proficiencySources(dto sheet.CharacterDTO) map[string][]string {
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
		sources[key] = repetirSem(sources[key])
	}
	return sources
}

// repetirSem tira o nome duplicado de quem tem a mesma classe duas vezes —
// impossível hoje, e a etiqueta "Padrão: Guerreiro, Guerreiro" seria o sintoma.
func repetirSem(names []string) []string {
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

// raceProficiencySources diz, por categoria, QUAIS raças a concedem.
func raceProficiencySources(dto sheet.CharacterDTO) map[string][]string {
	out := map[string][]string{}
	for _, r := range dto.Races {
		for _, key := range book.RaceProficiencies(r.Race) {
			out[key] = append(out[key], book.RaceLabel(r.Race))
		}
	}
	return out
}

// powerProficiencySources diz, por categoria, se o poder Proficiência a
// concede (p129, ALE-510).
func powerProficiencySources(dto sheet.CharacterDTO) map[string][]string {
	out := map[string][]string{}
	for _, key := range sheet.PowerProficiencies(dto.PowerChoices) {
		out[key] = []string{"Proficiência"}
	}
	return out
}

// grantersOf são as ORIGENS da categoria — classes, raças, o poder Proficiência e o que um poder de classe
// ou uma habilidade de raça dá inteira (o Pistoleiro, p48) —, na ordem em que a etiqueta as diz.
func grantersOf(dto sheet.CharacterDTO, key string) []string {
	out := append([]string{}, proficiencySources(dto)[key]...)
	out = append(out, raceProficiencySources(dto)[key]...)
	out = append(out, powerProficiencySources(dto)[key]...)
	return append(out, grantedWholeSources(dto)[key]...)
}

// grantedWholeSources diz, por categoria, quem a dá INTEIRA pelo motor: a categoria entra marcada e travada,
// e sai com o poder, sem passar pela coluna (ALE-649, decisão do dono).
func grantedWholeSources(dto sheet.CharacterDTO) map[string][]string {
	out := map[string][]string{}
	for _, granted := range proficiencyOfTheSheet(dto).Granted {
		if granted.Whole() && !slices.Contains(out[granted.Category], granted.Source) {
			out[granted.Category] = append(out[granted.Category], granted.Source)
		}
	}
	return out
}

// partialProficienciesOf diz, por categoria, a PARTE que um poder ou uma habilidade dá: um propósito dela (o
// Armeiro, p68) ou armas nomeadas, que contam na categoria de cada uma (a Tradição de Heredrimm, p20).
func partialProficienciesOf(dto sheet.CharacterDTO) map[string][]string {
	out := map[string][]string{}
	for _, granted := range proficiencyOfTheSheet(dto).Granted {
		if granted.Whole() {
			continue
		}
		note := granted.Source + ": " + granted.Label
		categories := []string{granted.Category}
		if len(granted.Weapons) > 0 {
			categories = weaponCategories(granted.Weapons)
		}
		for _, key := range categories {
			if !slices.Contains(out[key], note) {
				out[key] = append(out[key], note)
			}
		}
	}
	return out
}

// weaponCategories são as categorias de proficiência das armas nomeadas, sem repetir e na ordem do livro.
func weaponCategories(weapons []string) []string {
	found := map[string]bool{}
	for _, id := range weapons {
		if item := book.ItemByID(id); item != nil {
			found[engine.ProficiencyForCategory(item.Category)] = true
		}
	}
	out := []string{}
	for _, cat := range book.ProficiencyCategories {
		if found[cat.Key] {
			out = append(out, cat.Key)
		}
	}
	return out
}

// lockedOrigin é a frase da linha que não se desmarca na mão: a que a ficha
// TEM e que uma origem dá, ou que um poder pede. Vazia para as outras — a que
// não tem continua se marcando, mesmo com origem.
func lockedOrigin(has bool, granters []string, neededBy string) string {
	switch {
	case !has:
		return ""
	case len(granters) > 0:
		return "vem de " + strings.Join(granters, ", ")
	case neededBy != "":
		return "o " + neededBy + " pede"
	}
	return ""
}

// classDefault é o alvo do "Restaurar padrão": tudo o que as classes, as
// raças e o poder Proficiência concedem, e nada do que foi acrescentado na mão.
func classDefault(dto sheet.CharacterDTO) []string {
	standard := []string{}
	for _, cat := range book.ProficiencyCategories {
		if len(grantersOf(dto, cat.Key)) > 0 {
			standard = append(standard, cat.Key)
		}
	}
	return standard
}

// proficiencySwap devolve o conjunto DEPOIS de ligar ou desligar uma.
//
// A saída sai na ordem do catálogo e não na de chegada: o blob é lido por
// pessoa numa revisão de banco, e uma ordem estável faz o diff de duas gravações
// significar alguma coisa.
func proficiencySwap(dto sheet.CharacterDTO, key string) ([]string, error) {
	if !book.IsProficiencyCategory(key) {
		return nil, fmt.Errorf("proficiência %q não existe: são %s",
			key, strings.Join(book.ProficiencyKeys(), ", "))
	}
	found := savedProficiencies(dto.Proficiencies)
	// O QUE TEM ORIGEM NÃO SE DESMARCA NA MÃO (decisão do dono, ALE-510):
	// desmarcar deixaria a ficha dizendo que a classe, a raça ou o poder dão
	// uma proficiência que ela não tem. Ela sai com a origem.
	if granters := grantersOf(dto, key); found[key] && len(granters) > 0 {
		return nil, fmt.Errorf("A proficiência em %s vem de %s, e sai com a origem, não na mão",
			book.ProficiencyLabel(key), strings.Join(granters, ", "))
	}
	// E a que um poder PEDE também fica: o Foco em Arma tem a proficiência com
	// a arma como pré-requisito (p128).
	if power, needed := sheet.ProficienciesTheChoicesNeed(dto)[key]; found[key] && needed {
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

// A lista que a mensagem de erro cita é a do livro (`book.ProficiencyKeys`), na
// ordem DELE e não em ordem alfabética: alfabética também seria estável, e
// trocaria a escala de dificuldade da p142 por uma ordem que não diz nada.
