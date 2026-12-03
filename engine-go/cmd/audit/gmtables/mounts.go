package main

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"t20engine/domain/catalog/transcript"
	"t20engine/infra/bookpdf"
)

// AS MONTARIAS da p262 abrem o parágrafo de outro jeito que os tipos das p260-261: o nome, às vezes em versalete
// minúsculo, e o TAMANHO alinhado à direita na mesma linha, um pouco abaixo dela. A ordem de leitura perde o
// tamanho, então a espécie e o tamanho se acham pela posição das palavras; o parágrafo, pelo texto.

// mountSpeciesPage é a página das espécies de montaria.
const mountSpeciesPage = 262

// sizeWords é como o livro escreve cada tamanho no cabeçalho de uma espécie, na chave do catálogo.
var sizeWords = map[string]string{"pequeno": "pequeno", "médio": "medio", "grande": "grande", "enorme": "enorme"}

// columnSplitX separa as duas colunas da página: o cabeçalho de uma espécie começa na margem da coluna dele.
const columnSplitX = 280

// mountHeading é uma espécie como o livro a abre: o nome e os tamanhos, na chave do catálogo.
type mountHeading struct {
	name  string
	sizes []string
}

// mountHeadingsInBook acha os cabeçalhos das espécies pela forma da linha: palavras na margem da coluna e, um
// pouco abaixo delas e à direita, uma palavra de tamanho. A linha de prosa seguinte fica a mais de uma linha.
func mountHeadingsInBook(pdf *bookpdf.Book) []mountHeading {
	words := bookpdf.PositionedWithoutJunk(pdf.Words(mountSpeciesPage + pdfOffset))
	margins := map[bool]float64{false: math.Inf(1), true: math.Inf(1)}
	for _, w := range words {
		right := w.X >= columnSplitX
		margins[right] = math.Min(margins[right], w.X)
	}
	var out []mountHeading
	for _, first := range words {
		right := first.X >= columnSplitX
		if math.Abs(first.X-margins[right]) > 2 {
			continue
		}
		var name []string
		var sizes []string
		for _, w := range words {
			if w.X < first.X || (w.X >= columnSplitX) != right {
				continue
			}
			dy := w.Y - first.Y
			if size, ok := sizeWords[strings.ToLower(w.Text)]; ok && dy > 2 && dy <= 8 {
				sizes = append(sizes, size)
			} else if math.Abs(dy) <= 1 {
				name = append(name, w.Text)
			}
		}
		if len(sizes) > 0 {
			slices.Sort(sizes)
			out = append(out, mountHeading{strings.Join(name, " "), sizes})
		}
	}
	return out
}

// auditMountSpecies é o denominador das espécies: cada cabeçalho da p262 tem a espécie no catálogo com os mesmos
// tamanhos, e cada espécie do catálogo tem o cabeçalho dela. A variante menor (o pônei, o lobo) não tem cabeçalho:
// ela é uma frase no parágrafo da espécie de que é cópia, e é lá que o nome dela tem de estar.
func auditMountSpecies(pdf *bookpdf.Book) int {
	species := map[string]transcript.PartnerType{}
	for _, pt := range transcript.PartnerTypes {
		if pt.Mount != nil && pt.Mount.SameAs == "" {
			species[strings.ToLower(pt.Name)] = pt
		}
	}
	found := map[string]bool{}
	for _, h := range mountHeadingsInBook(pdf) {
		key := strings.ToLower(h.name)
		pt, ok := species[key]
		if !ok {
			fail("a p%d descreve a montaria %s, e o catálogo não tem essa espécie", mountSpeciesPage, h.name)
			continue
		}
		found[key] = true
		if mine := slices.Sorted(slices.Values(pt.Mount.Sizes)); !slices.Equal(mine, h.sizes) {
			fail("a montaria %s: o catálogo dá os tamanhos %v, e o livro, %v", pt.Name, mine, h.sizes)
		}
	}
	for key, pt := range species {
		if !found[key] {
			fail("a montaria %s do catálogo não tem cabeçalho na p%d", pt.Name, mountSpeciesPage)
		}
	}
	text := bookText(pdf, mountSpeciesPage)
	for _, pt := range transcript.PartnerTypes {
		if pt.Mount == nil || pt.Mount.SameAs == "" {
			continue
		}
		parent := transcript.PartnerTypes[slices.IndexFunc(transcript.PartnerTypes, func(t transcript.PartnerType) bool { return t.ID == pt.Mount.SameAs })]
		if !strings.Contains(strings.ToLower(mountSection(text, parent.Name, species)), strings.ToLower(pt.Name)) {
			fail("a montaria %s é cópia de %s, e o parágrafo dela na p%d não a cita", pt.Name, parent.Name, mountSpeciesPage)
		}
	}
	return len(found)
}

// mountParagraphStart é onde começa o parágrafo da espécie: o nome, sem caso, seguido da frase que a descreve,
// que começa em maiúscula. O nome também aparece na prosa ("um grifo à venda"), e ali não vem maiúscula depois.
func mountParagraphStart(text, name string) int {
	heading := regexp.MustCompile(`(?i:` + regexp.QuoteMeta(name) + `) \p{Lu}`)
	if at := heading.FindStringIndex(text); at != nil {
		return at[0]
	}
	return -1
}

// mountSection é o texto da espécie, do cabeçalho dela ao da espécie seguinte: a frase da variante menor vem
// depois do patamar mestre, e o `partnerParagraph` a corta.
func mountSection(text, name string, species map[string]transcript.PartnerType) string {
	start := mountParagraphStart(text, name)
	if start < 0 {
		return ""
	}
	end := len(text)
	for _, other := range species {
		if at := mountParagraphStart(text, other.Name); at > start && at < end {
			end = at
		}
	}
	return text[start:end]
}

// auditMountMetres confere o deslocamento e o voo de cada patamar no trecho dele. O patamar que repete o anterior
// não o escreve de novo, como os bônus.
func auditMountMetres(paragraph string, pt transcript.PartnerType) int {
	checked := 0
	var land, fly int
	for _, t := range pt.Tiers {
		segment := tierSegment(paragraph, t.Tier)
		for _, m := range []struct {
			what      string
			now, last int
		}{{"deslocamento", t.LandMetres, land}, {"voo", t.FlyMetres, fly}} {
			if m.now == 0 || m.now == m.last {
				continue
			}
			checked++
			if !strings.Contains(segment, strconv.Itoa(m.now)+"m") {
				fail("a montaria %s %s: o catálogo dá %s %dm, e o trecho do livro é %q", pt.Name, t.Tier, m.what, m.now, segment)
			}
		}
		land, fly = t.LandMetres, t.FlyMetres
	}
	return checked
}

// mountSummary é a linha do relatório das montarias.
func mountSummary(species, metres int) {
	fmt.Printf("MONTARIAS (p%d)  %d espécies com o tamanho, %d deslocamentos e voos conferidos\n", mountSpeciesPage, species, metres)
}
