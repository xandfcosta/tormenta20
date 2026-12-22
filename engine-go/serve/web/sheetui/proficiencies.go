package sheetui

import (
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
	found := sheet.SavedProficiencies(dto.Proficiencies)
	sources := sheet.ClassProficiencySources(dto)
	byRace := sheet.RaceProficiencySources(dto)
	byPower := sheet.PowerProficiencySources(dto)
	needed := sheet.ProficienciesTheChoicesNeed(dto)
	partial := partialProficienciesOf(dto)

	byGroup := map[string]*proficiencyGroup{}
	order := []string{book.WeaponGroup, book.ArmorGroup}
	for _, title := range order {
		byGroup[title] = &proficiencyGroup{Title: title}
	}
	for _, cat := range book.ProficiencyCategories {
		g := byGroup[cat.Group]
		has := found[cat.Key] || len(sheet.WholeProficiencySources(dto)[cat.Key]) > 0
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
			Sources:   sheet.ProficiencyGranters(dto, cat.Key),
			Origin:    lockedOrigin(has, sheet.ProficiencyGranters(dto, cat.Key), needed[cat.Key]),
			Partial:   notes,
		})
	}
	return []proficiencyGroup{*byGroup[book.WeaponGroup], *byGroup[book.ArmorGroup]}
}

// partialProficienciesOf diz, por categoria, a PARTE que um poder ou uma habilidade dá: um propósito dela (o
// Armeiro, p68) ou armas nomeadas, que contam na categoria de cada uma (a Tradição de Heredrimm, p20).
func partialProficienciesOf(dto sheet.CharacterDTO) map[string][]string {
	out := map[string][]string{}
	for _, granted := range sheet.SheetProficiency(dto).Granted {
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

// A lista que a mensagem de erro cita é a do livro (`book.ProficiencyKeys`), na
// ordem DELE e não em ordem alfabética: alfabética também seria estável, e
// trocaria a escala de dificuldade da p142 por uma ordem que não diz nada.
