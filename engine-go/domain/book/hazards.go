package book

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"t20engine/domain/catalog"
)

// Os quatro tipos de perigo (p317-321), como o recurso `hazards` os guarda (ver GLOSSARY, **perigo**).
const (
	HazardKindTrap    = "armadilha"
	HazardKindDisease = "doenca"
	HazardKindAmbient = "ambiente"
	HazardKindComplex = "complexo"
)

// HazardKinds são os tipos na ordem em que a tela os oferece, com o nome que ela escreve.
var HazardKinds = []struct{ ID, Name string }{
	{HazardKindTrap, "Armadilha"},
	{HazardKindDisease, "Doença"},
	{HazardKindAmbient, "Ambiente"},
	{HazardKindComplex, "Complexo"},
}

// Hazard é um perigo do Capítulo 7: a ameaça que não é criatura. A armadilha, a doença e o complexo trazem a
// ficha; o perigo do ambiente é a descrição, porque cada um tem regra própria (o ácido e a lava, com a exposição).
type Hazard struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Kind        string         `json:"kind"`
	BookPage    int            `json:"bookPage"`
	Description string         `json:"description"`
	Trap        *HazardTrap    `json:"trap"`
	Disease     *HazardDisease `json:"disease"`
	// Exposures é o dano por rodada de quem fica no perigo do ambiente: a exposição e a imersão total do ácido e da
	// lava. Vazio no resto.
	Exposures []HazardExposure `json:"exposures"`
	// Complex é a ficha do perigo complexo (p320-321): o ND, o objetivo e as ações; o efeito é a Description.
	Complex *HazardComplex `json:"complex"`
}

// HazardComplex é a ficha do perigo complexo: uma cena por si só, montada sobre o teste estendido.
type HazardComplex struct {
	ND        float64          `json:"nd"`
	Objective string           `json:"objective"`
	Actions   []HazardAction   `json:"actions"`
	Clock     *HazardClockSpec `json:"clock"`
	Counters  []HazardCounter  `json:"counters"`
	Lengths   []HazardLength   `json:"lengths"`
	// Foresees é o que a ficha prevê para o fim do relógio ou para cada falha, só para o mestre.
	Foresees string `json:"foresees"`
}

// ActionWritten é a ação pelo nome, escrita como a tela a escreve ("Derrubar Porta · Força CD 30"), ou o nome
// sozinho quando a ficha não a tem.
func (c HazardComplex) ActionWritten(name string) string {
	for _, a := range c.Actions {
		if a.Name == name {
			return a.Written()
		}
	}
	return name
}

// HazardAction é uma ação do perigo complexo: o nome, a perícia e a CD, e o que ela faz. Sem perícia, não há
// teste; Varies diz que a CD — ou, sem perícia, a própria perícia — varia.
type HazardAction struct {
	Name        string `json:"name"`
	Test        string `json:"test"`
	DC          int    `json:"dc"`
	Varies      bool   `json:"varies"`
	Description string `json:"description"`
}

// Written é a ação como a tela a escreve: "Correr · Atletismo CD 20", "Avançar · Sobrevivência ou outras, CD
// varia", "Ajudar o Piloto · varia", "Esconder-se · sem teste".
func (a HazardAction) Written() string {
	switch {
	case a.Test == "" && a.Varies:
		return a.Name + " · varia"
	case a.Test == "":
		return a.Name + " · sem teste"
	case a.Varies:
		return a.Name + " · " + a.Test + ", CD varia"
	}
	return fmt.Sprintf("%s · %s CD %d", a.Name, a.Test, a.DC)
}

// HazardExposure é uma forma de ficar no perigo do ambiente ("exposicao", "imersao") e o dano dela por rodada.
// Lingers diz que o dano persiste uma rodada depois de sair (p317, p319).
type HazardExposure struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Dice    string `json:"dice"`
	Kind    string `json:"kind"`
	Lingers bool   `json:"lingers"`
}

// ExposureByID acha a forma de ficar no perigo pelo id ("imersao").
func (h Hazard) ExposureByID(id string) (HazardExposure, bool) {
	for _, e := range h.Exposures {
		if e.ID == id {
			return e, true
		}
	}
	return HazardExposure{}, false
}

// HazardTrap é a ficha da armadilha (p317). Investigation e Thievery são as CDs para achá-la e para desarmá-la.
type HazardTrap struct {
	ND      float64        `json:"nd"`
	Magical bool           `json:"magical"`
	Damage  []HazardDamage `json:"damage"`
	Area    string         `json:"area"`
	Save    *HazardSave    `json:"save"`
	// Rounds é o dado de quantas rodadas o dano se repete ("2d4" no Gás Venenoso), vazio no dano de uma vez.
	Rounds        string `json:"rounds"`
	Investigation int    `json:"investigation"`
	Thievery      int    `json:"thievery"`
}

// DamageWritten é o dano da armadilha como TODA tela o escreve: curto, o dado e o tipo de cada parcela — "1
// perfuração + 1d12 perda de vida por veneno" —, porque o mestre o lê de relance e a frase do livro fica no selo de
// página (decisão do dono). Vazio na armadilha sem dano.
func (t HazardTrap) DamageWritten() string {
	parts := make([]string, len(t.Damage))
	for i, d := range t.Damage {
		parts[i] = strings.TrimSpace(d.Dice + " " + d.Kind)
	}
	return strings.Join(parts, " + ")
}

// SaveWritten é a resistência da vítima escrita: "Reflexos CD 20 evita". Vazio na armadilha sem resistência.
func (t HazardTrap) SaveWritten() string {
	if t.Save == nil {
		return ""
	}
	return fmt.Sprintf("%s CD %d %s", t.Save.Test, t.Save.DC, t.Save.Effect)
}

// HazardDamage é uma parcela do dano da armadilha ("1d12" de "perda de vida por veneno").
type HazardDamage struct {
	Dice string `json:"dice"`
	Kind string `json:"kind"`
}

// HazardSave é a resistência da vítima e o que passar nela faz ("evita", "reduz à metade").
type HazardSave struct {
	Test   string `json:"test"`
	DC     int    `json:"dc"`
	Effect string `json:"effect"`
}

// HazardDisease é a ficha da doença (p318): o contágio, a CD de Fortitude e os efeitos, um por falha seguida.
type HazardDisease struct {
	Contagion string   `json:"contagion"`
	DC        int      `json:"dc"`
	Effects   []string `json:"effects"`
}

var (
	hazardsOnce sync.Once
	hazards     []Hazard
)

// Hazards são os perigos na ordem do livro.
//
//	for _, h := range book.Hazards() { if h.Trap != nil { … } }
func Hazards() []Hazard {
	hazardsOnce.Do(func() {
		raw, ok := catalog.Resource("hazards")
		if !ok {
			panic("o recurso `hazards` não está no catálogo embutido: confira a lista de recursos em domain/catalog/catalog.go")
		}
		if err := json.Unmarshal(raw, &hazards); err != nil {
			panic(fmt.Sprintf("o recurso `hazards` não tem a forma de []book.Hazard: %v", err))
		}
	})
	return hazards
}

// HazardByID acha o perigo pelo id ("fosso-camuflado").
func HazardByID(id string) (Hazard, bool) {
	for _, h := range Hazards() {
		if h.ID == id {
			return h, true
		}
	}
	return Hazard{}, false
}

// HazardKindName é o nome que a tela escreve para o tipo ("doenca" → "Doença").
func HazardKindName(kind string) string {
	for _, k := range HazardKinds {
		if k.ID == kind {
			return k.Name
		}
	}
	return kind
}

// HazardFields é o que a busca dos catálogos varre no perigo.
func HazardFields(h Hazard) []string {
	fields := []string{h.Name, h.Description, HazardKindName(h.Kind)}
	if c := h.Complex; c != nil {
		fields = append(fields, c.Objective)
		for _, a := range c.Actions {
			fields = append(fields, a.Name, a.Description)
		}
	}
	return fields
}

// O QUE O ABRIR DA MESA MONTA (ver GLOSSARY, **perigo complexo aberto**): o relógio, as contagens, os tamanhos e o que
// a ficha prevê. Cada número carrega o trecho do livro (`Book`) que o diz, e o auditor confere os dois.

// HazardClockSpec é o relógio de rodadas: um número fixo (Rounds) ou um dado que o app rola ao abrir (Dice).
type HazardClockSpec struct {
	Rounds int    `json:"rounds"`
	Dice   string `json:"dice"`
	Book   string `json:"book"`
}

// HazardCounter é uma contagem que o Abrir monta como teste estendido: o nome, as ações que a alimentam, se é de
// cada um da fila, os sucessos exigidos (zero: sem exigido), se três falhas são a falha total, as marcas que o
// mestre põe nela (Marks: "sucesso", "duplo", "falha" — escritas, e não deduzidas, por decisão do dono), o trecho do
// livro que faz o sucesso por 10 contar dois (DoubleBook, onde há o "duplo"), o efeito dos sucessos no relógio e as
// faixas do desfecho.
type HazardCounter struct {
	Name       string           `json:"name"`
	Actions    []string         `json:"actions"`
	Each       bool             `json:"each"`
	Required   int              `json:"required"`
	Failures   bool             `json:"failures"`
	Marks      []string         `json:"marks"`
	DoubleBook string           `json:"doubleBook"`
	Book       string           `json:"book"`
	ClockStep  *HazardClockStep `json:"clockStep"`
	Bands      []HazardBand     `json:"bands"`
}

// HazardClockStep é o que os sucessos da contagem fazem com o relógio: a cada Every sucessos, Rounds rodadas (+1
// das paredes, −1 do navegar).
type HazardClockStep struct {
	Every  int    `json:"every"`
	Rounds int    `json:"rounds"`
	Book   string `json:"book"`
}

// HazardBand é uma faixa do desfecho: até UpTo sucessos (zero: o resto), o que a ficha prevê.
type HazardBand struct {
	UpTo int    `json:"upTo"`
	Says string `json:"says"`
	Book string `json:"book"`
}

// HazardLength é um tamanho que o mestre escolhe ao abrir (a jornada curta, média ou longa) e os sucessos que ele
// exige.
type HazardLength struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Required int    `json:"required"`
	Note     string `json:"note"`
	Book     string `json:"book"`
}
