package main

import (
	"fmt"
	"regexp"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/catalog/transcript"
	"t20engine/domain/engine"
	"t20engine/infra/bookpdf"
)

// O CLIMA DA P267 é prosa: cada clima abre um parágrafo com o nome, e o catálogo se confere dentro do parágrafo dele. O
// denominador é do livro: os parágrafos que dizem uma penalidade têm de ser tantos quantos os do catálogo.

// weatherNumber é um número de efeito: "8d10", "1,5", "CD 15" pelo 15.
var weatherNumber = regexp.MustCompile(`\d+(?:d\d+|,\d+)?`)

func auditWeather(pdf *bookpdf.Book) int {
	text := bookText(pdf, book.WeatherPage)
	weathers := transcript.GMTables.Weathers
	names := map[string]string{}
	for _, w := range weathers {
		names[w.ID] = w.Name
	}
	perception, ranged, impossible := 0, 0, 0
	for _, w := range weathers {
		paragraph := weatherParagraph(text, w.Name)
		if paragraph == "" {
			fail("a p%d não abre parágrafo com o clima %q", book.WeatherPage, w.Name)
			continue
		}
		if w.Perception != 0 {
			perception++
			says(paragraph, w.Name, fmt.Sprintf("–%d em testes de Percepção", -w.Perception))
		}
		if w.RangedAttack != 0 {
			ranged++
			says(paragraph, w.Name, fmt.Sprintf("–%d em testes de ataque à distância", -w.RangedAttack))
		}
		if w.NoRangedAttack {
			impossible++
			says(paragraph, w.Name, "Torna ataques à distância impossíveis")
		}
		carried := strings.ToLower(names[w.Like])
		if w.Like != "" && !strings.Contains(paragraph, "mesmos efeitos de "+carried) && !strings.Contains(paragraph, "Como "+carried) {
			fail("%s: o livro não diz que ele é como %q", w.Name, names[w.Like])
		}
		for _, effect := range w.Effects {
			for _, n := range weatherNumber.FindAllString(effect, -1) {
				says(paragraph, w.Name, n)
			}
		}
	}
	for _, count := range []struct {
		phrase  string
		catalog int
	}{
		{"em testes de Percepção", perception},
		{"em testes de ataque à distância", ranged},
		{"ataques à distância impossíveis", impossible},
	} {
		if said := strings.Count(text, count.phrase); said != count.catalog {
			fail("a p%d diz %q %d vezes, e o catálogo tem %d climas assim", book.WeatherPage, count.phrase, said, count.catalog)
		}
	}
	fmt.Printf("CLIMA (p%d)  catálogo: %d climas, %d temperaturas\n", book.WeatherPage, len(weathers), auditTemperatures(text))
	return len(weathers)
}

// weatherParagraph é o texto do nome do clima até o nome do seguinte, na ordem do livro. A maiúscula separa o título da
// menção: "os mesmos efeitos de vento forte." não abre o vento forte. A neblina espessa é a segunda frase da neblina, e
// não abre parágrafo.
func weatherParagraph(text, name string) string {
	opens := func(n string) int {
		ends := `\. `
		if n == "Neblina espessa" {
			ends = " "
		}
		at := regexp.MustCompile(n[:1] + "(?i:" + n[1:] + ")" + ends).FindStringIndex(text)
		if at == nil {
			return -1
		}
		return at[0]
	}
	start := opens(name)
	if start < 0 {
		return ""
	}
	end := len(text)
	for _, w := range transcript.GMTables.Weathers {
		if at := opens(w.Name); at > start && at < end {
			end = at
		}
	}
	return text[start:end]
}

func auditTemperatures(text string) int {
	says(text, "Calor e frio", fmt.Sprintf("CD %d +1 por teste anterior", engine.TemperatureDC(0)))
	temperatures := transcript.GMTables.Temperatures
	for _, t := range temperatures {
		for _, phrase := range []string{fmt.Sprintf("acima de %dº C", t.Above), fmt.Sprintf("abaixo de –%dº C", -t.Below), t.TestEvery} {
			says(text, t.Name, phrase)
		}
	}
	return len(temperatures)
}
