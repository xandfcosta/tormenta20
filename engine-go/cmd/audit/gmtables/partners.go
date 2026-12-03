package main

import (
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"t20engine/domain/catalog/transcript"
	"t20engine/domain/engine"
	"t20engine/infra/bookpdf"
)

// OS PARCEIROS (p260-261) são prosa, como a Ruína: cada tipo é um parágrafo com "Iniciante: …", "Veterano: …" e
// "Mestre: …". O auditor acha o parágrafo pela frase que o abre e confere, patamar a patamar, que o número de
// cada bônus constante do catálogo está no trecho daquele patamar, e que o alvo dele está no parágrafo.

// partnerOpenings é a frase que abre o parágrafo de cada tipo que tem bônus constante.
var partnerOpenings = map[string]string{
	"combatente":  "Um bucaneiro, guerreiro",
	"guardiao":    "Um cavaleiro, cão de guarda",
	"perseguidor": "Um caçador, animal farejador",
	"magivocador": "Um conjurador especializado em magias ofensivas",
	"vigilante":   "Um vigia ou animal de guarda",
}

// partnerTargetWord é como o livro nomeia o alvo de cada modificador nos parágrafos dos parceiros.
func partnerTargetWord(m transcript.Modifier) string {
	switch m.Target.Kind {
	case "attack":
		return "testes de ataque"
	case "defense":
		return "Defesa"
	case "resistance":
		return "testes de resistência"
	case "expertise":
		return m.Target.Name
	case "spellDC":
		return "CD para resistir a suas magias"
	}
	return ""
}

// tierLabels é como o livro abre o trecho de cada patamar.
var tierLabels = map[string]string{"iniciante": "Iniciante:", "veterano": "Veterano:", "mestre": "Mestre:"}

// auditPartnerTypes confere os bônus constantes dos tipos de parceiro. O patamar com os MESMOS modificadores do
// anterior é a decisão do dono para o perseguidor: o livro não escreve "muda para", e o bônus continua — o
// trecho dele não traz número, e por isso ele é contado à parte, e não conferido.
func auditPartnerTypes(pdf *bookpdf.Book) (tiers, carried int) {
	for _, pt := range transcript.PartnerTypes {
		withModifiers := false
		for _, t := range pt.Tiers {
			withModifiers = withModifiers || len(t.Modifiers) > 0
		}
		if !withModifiers {
			continue
		}
		opening, known := partnerOpenings[pt.ID]
		if !known {
			fail("o parceiro %q tem bônus constante, e o auditor não sabe que frase abre o parágrafo dele", pt.ID)
			continue
		}
		text := bookText(pdf, pt.BookPage)
		start := strings.Index(text, opening)
		if start < 0 {
			fail("o parceiro %s: a p%d não tem %q", pt.Name, pt.BookPage, opening)
			continue
		}
		paragraph := partnerParagraph(text[start:])
		var previous []transcript.Modifier
		for _, t := range pt.Tiers {
			if len(t.Modifiers) > 0 && reflect.DeepEqual(t.Modifiers, previous) {
				carried++
				continue
			}
			previous = t.Modifiers
			segment := tierSegment(paragraph, t.Tier)
			for _, m := range t.Modifiers {
				tiers++
				amount := "+" + strconv.FormatFloat(m.Amount, 'f', -1, 64)
				if !strings.Contains(segment, amount) {
					fail("o parceiro %s %s: o catálogo dá %s, e o trecho do livro é %q", pt.Name, t.Tier, amount, segment)
				}
				if word := partnerTargetWord(m); word == "" || !strings.Contains(paragraph, word) {
					fail("o parceiro %s %s: o alvo %s (%q) não está no parágrafo do livro", pt.Name, t.Tier, m.Target.Kind, word)
				}
			}
		}
	}
	fmt.Printf("PARCEIROS (p260-261)  %d bônus conferidos, %d patamares que repetem o anterior\n", tiers, carried)
	return tiers, carried
}

// partnerTypeHeading é o começo do parágrafo de um tipo nas p260-261: o nome, a frase que o descreve ("Um
// vigia ou animal de guarda…") e o primeiro patamar.
var partnerTypeHeading = regexp.MustCompile(`(\p{Lu}\p{Ll}+) Uma? [^.]+\. Iniciante:`)

// partnerTypePages são as páginas dos tipos de parceiro. A montaria, a da p261, não abre parágrafo com
// "Iniciante:": as montarias da p262 são outra lista, e é dela que o tipo tira o benefício.
var partnerTypePages = []int{260, 261}

// auditPartnerTypesInBook é o denominador dos tipos: cada parágrafo de tipo que o livro abre tem de existir no
// catálogo, com o mesmo nome. Sem ele o `auditPartnerTypes` só confere quem o catálogo já tem, e o tipo que
// falta passa calado.
func auditPartnerTypesInBook(pdf *bookpdf.Book) int {
	byName := map[string]bool{}
	for _, pt := range transcript.PartnerTypes {
		byName[pt.Name] = true
	}
	found := 0
	for _, page := range partnerTypePages {
		for _, m := range partnerTypeHeading.FindAllStringSubmatch(bookText(pdf, page), -1) {
			found++
			if !byName[m[1]] {
				fail("a p%d descreve o parceiro %s, e o catálogo (transcript.PartnerTypes) não tem esse tipo", page, m[1])
			}
		}
	}
	if found == 0 {
		fail("as p260-261 não abriram nenhum parágrafo de tipo de parceiro: a frase de abertura mudou?")
	}
	return found
}

// partnerParagraph corta o texto no fim da frase do mestre, que é o fim do parágrafo do tipo.
func partnerParagraph(text string) string {
	master := strings.Index(text, tierLabels["mestre"])
	if master < 0 {
		return text
	}
	if end := strings.Index(text[master:], ". "); end >= 0 {
		return text[:master+end+1]
	}
	return text
}

// tierSegment é o trecho de um patamar: do rótulo dele até o rótulo seguinte.
func tierSegment(paragraph, tier string) string {
	start := strings.Index(paragraph, tierLabels[tier])
	if start < 0 {
		return ""
	}
	rest := paragraph[start+len(tierLabels[tier]):]
	end := len(rest)
	for _, label := range tierLabels {
		if i := strings.Index(rest, label); i >= 0 && i < end {
			end = i
		}
	}
	return rest[:end]
}

// auditPartnerLimit confere o limite que o MOTOR calcula contra a frase da p260, um patamar de personagem por vez.
func auditPartnerLimit(pdf *bookpdf.Book) int {
	text := bookText(pdf, partnerLimitPage)
	cases := []struct {
		level  int
		phrase string
	}{
		{4, "(até o 4º nível) podem ter %s parceiro"},
		{16, "(do 5º ao 16º nível) podem ter até %s"},
		{17, "(do 17º nível em diante) podem ter até %s"},
	}
	for _, c := range cases {
		says(text, "o limite de parceiros", fmt.Sprintf(c.phrase, numberWords[engine.PartnerLimit(c.level)]))
	}
	return len(cases)
}

// partnerLimitPage é a página do limite de parceiros.
const partnerLimitPage = 260

// partnerGiver é um poder, de classe ou geral, que DÁ parceiro, com a página do verbete.
type partnerGiver struct {
	id    string
	page  int
	grant *transcript.PartnerGrant
}

// partnerGivers são os poderes que dão parceiro; o que só aprimora o parceiro de outro fica de fora.
func partnerGivers() []partnerGiver {
	var out []partnerGiver
	for _, p := range transcript.ClassPowers {
		if p.Partner != nil && p.Partner.Upgrades == "" {
			out = append(out, partnerGiver{p.ID, p.BookPage, p.Partner})
		}
	}
	for _, p := range transcript.GeneralPowers {
		if p.Partner != nil {
			out = append(out, partnerGiver{p.ID, p.BookPage, p.Partner})
		}
	}
	return out
}

// auditPartnerTiers confere o patamar de cada poder que dá parceiro. O que sobe de patamar pela frase da
// progressão, que o livro escreve na página do poder (o Autômato, p69) ou no quadro do Companheiro Animal (p62,
// que o do caçador também cita), com ou sem a vírgula depois do nível. O que tem um patamar só, pelo "parceiro
// <tipo fixo> <patamar>" na página dele (o Homúnculo, p69; o Parceiro, p130).
func auditPartnerTiers(pdf *bookpdf.Book) int {
	powers := 0
	for _, g := range partnerGivers() {
		powers++
		if len(g.grant.Tiers) == 1 {
			phrase := strings.Join(strings.Fields("parceiro "+g.grant.Type+" "+g.grant.Tiers[0].Tier), " ")
			says(bookText(pdf, g.page), g.id, phrase)
			continue
		}
		levels := map[string]int{}
		for _, t := range g.grant.Tiers {
			levels[t.Tier] = t.Level
		}
		progression := regexp.MustCompile(fmt.Sprintf(`No %dº nível,? ele muda para veterano e, no %dº nível, para mestre`, levels["veterano"], levels["mestre"]))
		if !progression.MatchString(bookText(pdf, g.page)) && !progression.MatchString(bookText(pdf, companionBoxPage)) {
			fail("%s: nem a p%d nem o quadro da p%d dizem %q", g.id, g.page, companionBoxPage, progression.String())
		}
	}
	return powers
}

// companionBoxPage é a página do quadro do Companheiro Animal, que o do caçador também cita.
const companionBoxPage = 62

// auditCompanionUpgrades confere os aprimoramentos do Companheiro Animal na p62: o nível de druida que cada um pede,
// e, no que oferece tipos que o Companheiro Animal NÃO oferece (o Mágico), os tipos da escolha na frase do livro.
// O "Pré-requisitos" fica fora da frase porque o livro o quebra com hífen no fim da linha.
func auditCompanionUpgrades(pdf *bookpdf.Book) int {
	text := bookText(pdf, companionBoxPage)
	offeredBy := map[string][]string{}
	for _, p := range transcript.ClassPowers {
		if p.Choice != nil {
			offeredBy[p.ID] = optionIDs(p.Choice.Options)
		}
	}
	upgrades := 0
	for _, p := range transcript.ClassPowers {
		if p.Partner == nil || p.Partner.Upgrades == "" {
			continue
		}
		upgrades++
		says(text, p.ID, fmt.Sprintf("Companheiro Animal, %dº nível de druida", p.MinLevel))
		if p.Choice == nil || len(p.Choice.Options) < 2 || slices.Equal(optionIDs(p.Choice.Options), offeredBy[p.Partner.Upgrades]) {
			continue
		}
		names := make([]string, len(p.Choice.Options))
		for i, o := range p.Choice.Options {
			names[i] = strings.ToLower(o.Name)
		}
		last := len(names) - 1
		says(text, p.ID, "entre "+strings.Join(names[:last], ", ")+" ou "+names[last])
	}
	return upgrades
}

// optionIDs são os ids das opções de uma escolha, na ordem do catálogo.
func optionIDs(options []transcript.PowerChoiceOption) []string {
	ids := make([]string, len(options))
	for i, o := range options {
		ids[i] = o.ID
	}
	return ids
}
