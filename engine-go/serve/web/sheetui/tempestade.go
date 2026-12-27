package sheetui

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/a-h/templ"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
	"t20engine/serve/web/ds"
	"t20engine/serve/web/ui"
)

// A FICHA NO TEMPESTADE (ALE-473): a casca e o que ela calcula para desenhar.

// datastarAsked diz que o pedido veio de um gesto do Datastar (`@get`), e não
// de uma navegação: o Datastar marca os pedidos dele com este cabeçalho.
func datastarAsked(r *http.Request) bool {
	return r.Header.Get("Datastar-Request") == "true"
}

// tabGesture é o que o toque numa aba faz. Solta, a troca macia guarda o
// endereço e pede a cena; DENTRO DA SESSÃO o endereço é o da sessão e não
// muda, e a aba só pede a ficha nova (`tabEmbeddedGet`).
func tabGesture(v View, tab string) templ.Attributes {
	if v.Embedded {
		return templ.Attributes{"data-on:click__prevent": tabEmbeddedGet(v, tab)}
	}
	return ds.SoftNav()
}

// moreGesture é a troca macia que fecha o "Mais seções": o remendo preserva o diálogo aberto, e a seção nova viria por
// baixo dele. Só a ficha solta tem o "Mais"; dentro da sessão a barra rola por todas as seções.
func moreGesture() templ.Attributes {
	gesture := ds.SoftNav()
	gesture["data-on:click"] = fmt.Sprintf("%s; el.closest('dialog').close()", gesture["data-on:click"])
	return gesture
}

// bottomNavPlace é um lugar da barra de baixo.
type bottomNavPlace struct {
	Tab     Tab
	Href    string
	Current bool
	// Count é o número no ícone — só o de Efeitos, que conta o que está em vigor.
	Count int
}

// bottomNavPlaces são os cinco links da barra; o sexto é o "Mais", que é
// botão. O quinto depende de quem CONJURA (decisão do dono): quem conjura tem
// Magias à mão, e quem não conjura tem a Mochila — e o que sai vai para o Mais,
// porque as concedidas por poder também moram em Magias.
func bottomNavPlaces(v View) []bottomNavPlace {
	order := []string{"expertises", "combat", "conditionals", "abilities", fifthPlace(v)}
	places := make([]bottomNavPlace, 0, len(order))
	for _, value := range order {
		tab := tabByValue(v, value)
		place := bottomNavPlace{Tab: tab, Href: sheetRoute(v.ID, value), Current: tab.Active}
		// O NÚMERO É O TAMANHO DA LISTA QUE A COLUNA DESENHA, e conta COISAS e não
		// modificadores do motor: a Fúria entra como oito modificadores e é UM crachá.
		// Contado à parte, ele somava a situação ligada que a coluna não mostrava.
		if value == "conditionals" {
			place.Count = len(activeEffects(v))
		}
		places = append(places, place)
	}
	return places
}

// moreTabs são as que moram no "Mais", na ordem das sete.
func moreTabs(v View) []Tab {
	inBar := map[string]bool{"expertises": true, "combat": true, "conditionals": true, "abilities": true, fifthPlace(v): true}
	var more []Tab
	for _, tab := range v.Tabs {
		if !inBar[tab.Value] {
			more = append(more, tab)
		}
	}
	return more
}

// moreIsCurrent marca o "Mais" quando a aba aberta é uma das dele: sem isso,
// com a Mochila aberta pelo Mais, nenhum lugar da barra diria onde a pessoa está.
func moreIsCurrent(v View) bool {
	for _, tab := range moreTabs(v) {
		if tab.Active {
			return true
		}
	}
	return false
}

func fifthPlace(v View) string {
	if v.Spells.IsCaster {
		return "spells"
	}
	return "bag"
}

func tabByValue(v View, value string) Tab {
	for _, tab := range v.Tabs {
		if tab.Value == value {
			return tab
		}
	}
	panic(fmt.Sprintf("aba %q não existe; as sete estão em Tabs()", value))
}

// activeEffect é um efeito em vigor com o gesto que o tira e a descrição que
// o nome abre, para a coluna da ficha: condição, postura e efeito aplicado. O
// situacional fica de fora — ele é interruptor da aba Efeitos, e não algo que
// "está em você".
type activeEffect struct {
	// Kind é "condition", "stance", "declared", "situational", "wild-shape", "mount", "borrowed" ou "applied": a aba
	// Efeitos separa a condição do que está em vigor.
	Kind   string
	Name   string
	Remove string
	// Dialog é o `id` da descrição; Meta é a linha de cima dela
	// ("Condição · p394"), Text o que o efeito faz, e Terms os modificadores
	// do efeito aplicado.
	Dialog string
	Meta   string
	Text   string
	Terms  []ds.SumTerm
	// Worded são os efeitos em texto da magia em vigor, uma frase cada.
	Worded []string
	// Does é o que o efeito aplicado faz, numa linha; vazio nos outros, cuja nota já o diz.
	Does string
	// TurnRolls são os botões do dado da vez da magia em vigor (ver `turn_roll.go`).
	TurnRolls []turnRollOffer
	// End é o rótulo do gesto que tira o efeito, quando não é "Encerrar": a montaria se desmonta.
	End string
	// Partners são os parceiros que a magia em vigor trouxe.
	Partners []partnerLine
}

func activeEffects(v View) []activeEffect {
	var out []activeEffect
	for _, c := range v.Effects.Conditions {
		out = append(out, activeEffect{
			Kind: "condition", Name: c.Name, Remove: sheetPost(v, "/efeitos/condicao/"+c.Command),
			Dialog: "effect-condition-" + c.ID, Meta: withPage("Condição", c.Page), Text: c.Effect,
		})
	}
	for _, s := range v.Effects.Stances {
		effect := activeEffect{
			Kind: "stance", Name: s.Name, Remove: sheetPost(v, "/efeitos/postura/"+s.Command),
			Dialog: "effect-stance-" + s.PowerID, Meta: stanceMeta(s),
		}
		// O TEXTO DA POSTURA é o do poder que a concede: a postura em curso só
		// sabe o que foi pago e o que ela dá.
		if power, ok := stancePower(v, s.PowerID); ok {
			effect.Meta = withPage(effect.Meta, power.Page)
			effect.Text = power.Detail
		}
		out = append(out, effect)
	}
	for _, d := range v.Effects.Declared {
		out = append(out, activeEffect{
			Kind: "declared", Name: d.Name, Remove: sheetPost(v, "/efeitos/declaracao/"+d.Flag),
			Dialog: "effect-declared-" + d.Flag, Meta: declaredMeta(d), Text: declaredText(v, d.Flag),
		})
	}
	// A SITUAÇÃO LIGADA está em vigor como as outras (decisão do dono): o X do crachá
	// desliga o mesmo interruptor da aba Efeitos.
	for _, row := range v.Effects.Situational {
		if !row.Active {
			continue
		}
		out = append(out, activeEffect{
			Kind: "situational", Name: row.Label, Remove: situationalToggles(v, row),
			Dialog: "effect-" + situationalSheetID(row), Meta: "Situação · " + situationalMeta(row),
		})
	}
	// A FORMA SELVAGEM em vigor: o "Voltar ao normal" da aba Efeitos é o X do crachá.
	if shape := v.WildShape.Active; shape != nil {
		out = append(out, activeEffect{
			Kind: "wild-shape", Name: shape.Name, Remove: sheetPost(v, "/efeitos/forma-selvagem"),
			Dialog: "effect-wild-shape", Meta: "Forma Selvagem · " + shape.Meta,
		})
	}
	// A MONTARIA em vigor: o "Desmontar" da aba Efeitos é o X do crachá.
	if riding := v.Effects.Riding; riding != nil {
		out = append(out, activeEffect{
			Kind: "mount", Name: riding.Name, Remove: sheetPost(v, "/efeitos/montaria"), End: "Desmontar",
			Dialog: "effect-mount", Meta: "Montaria · " + riding.Meta + " · p261", Text: riding.Text,
		})
	}
	for _, b := range v.Effects.Borrowed {
		meta := "Parceiro de " + b.From
		if b.Line.OutOfLimit {
			meta += " · " + b.Line.Why
		}
		out = append(out, activeEffect{
			Kind: "borrowed", Name: b.Line.Name, Remove: sheetPost(v, "/parceiros/dispensa/"+strconv.FormatInt(b.LoanID, 10)), End: "Dispensar",
			Dialog: "effect-borrowed-" + strconv.FormatInt(b.LoanID, 10), Meta: meta, Partners: []partnerLine{b.Line},
		})
	}
	for _, a := range v.Effects.Applied {
		out = append(out, activeEffect{
			Kind: "applied", Name: a.Name, Remove: sheetPost(v, "/efeitos/encerra/"+a.Command),
			Dialog: "effect-applied-" + strconv.FormatInt(a.ID, 10), Meta: appliedMeta(a),
			Text: a.Detail, Terms: sumTermsOf(a.Modifiers), Worded: a.Worded, Does: a.Does, TurnRolls: a.TurnRolls,
			Partners: a.Partners,
		})
	}
	return out
}

// appliedMeta é "Efeito · sustentada", e "· rola no início do turno" na magia com dado da vez, ou "· cavalo veterano" na
// que trouxe parceiro.
func appliedMeta(a appliedEffectRow) string {
	meta := strings.TrimSuffix("Efeito · "+a.Scope, " · ")
	if a.TurnMeta != "" {
		meta += " · " + a.TurnMeta
	}
	for _, short := range countedShorts(a.Partners) {
		meta += " · " + short
	}
	return meta
}

// stanceMeta é "Postura · pago 2 PM · +3".
func stanceMeta(s stanceRow) string {
	parts := []string{"Postura"}
	if s.Paid != "" {
		parts = append(parts, "pago "+s.Paid)
	}
	if s.Bonus != "" {
		parts = append(parts, s.Bonus)
	}
	return strings.Join(parts, " · ")
}

// declaredText é o texto do poder que declarou, como a postura em curso usa o do poder dela.
func declaredText(v View, flag string) string {
	for _, row := range v.Powers.Actions {
		if row.Declares == flag {
			return row.Detail
		}
	}
	return ""
}

// stancePower acha o poder que concede a postura, pelo ID dela.
func stancePower(v View, powerID string) (powerRow, bool) {
	for _, row := range v.Powers.Actions {
		if row.Stance != nil && row.Stance.PowerID == powerID {
			return row, true
		}
	}
	return powerRow{}, false
}

// withPage acrescenta a página à linha de cima, quando há uma.
func withPage(meta string, page int) string {
	if page <= 0 {
		return meta
	}
	return meta + " · p" + strconv.Itoa(page)
}

// vitalAmountPost é o gesto do diálogo de dano ou cura: o VALOR digitado entra no
// caminho. O dano e o gasto têm rota própria, porque a poça temporária paga primeiro; a
// cura e o recuperar são o +1 com outro número, e prendem na faixa. O zero não sai: as
// duas rotas o recusam.
func vitalAmountPost(v View, which string, sign int) string {
	path := "/vitais/" + which + "/§"
	if sign < 0 {
		path = "/vitais/" + which + "/gasto/§"
	}
	return "$vital_amount > 0 && " + sheetPostWith(v, path, "$vital_amount")
}

// vitalSacrificePost é o Dano que sacrifica o parceiro chamado por `calledBy`, com o valor do campo.
func vitalSacrificePost(v View, calledBy string) string {
	return "$vital_amount > 0 && " + sheetPostWith(v, "/vitais/pv/sacrificio/"+calledBy+"/§", "$vital_amount")
}

// vitalTempPost é o gesto de somar ou tirar temporários, com o valor do campo.
func vitalTempPost(v View, which string, sign int) string {
	value := "$vital_temp_amount"
	if sign < 0 {
		value = "-" + value
	}
	return "$vital_temp_amount > 0 && " + sheetPostWith(v, "/vitais/"+which+"/temporarios/§", value)
}

// whoLine é a linha de quem é, debaixo do nome: classe, raça e devoção.
func whoLine(v View) string {
	parts := []string{}
	if v.Classes != "" {
		parts = append(parts, v.Classes)
	}
	if v.Summary != "" {
		parts = append(parts, v.Summary)
	}
	return strings.Join(parts, " · ")
}

// identityLine é uma linha de quem é, no ⋯.
type identityLine struct {
	Label string
	Value string
}

// identityOf é quem o personagem é, por extenso: no celular o cabeçalho só
// cabe o nome, e isto mora no ⋯ (decisão do dono). Personagem sem classe,
// raça ou origem ainda está sendo feito, e a linha diz o que falta em vez de
// sumir.
func identityOf(dto sheet.CharacterDTO, classes string) []identityLine {
	races := make([]string, 0, len(dto.Races))
	for _, r := range dto.Races {
		races = append(races, book.RaceLabel(r.Race))
	}
	god := "Nenhuma"
	if dto.God != nil && *dto.God != "" {
		god = book.DevotionName(*dto.God)
	}
	return []identityLine{
		{"Classe", orMissing(classes)},
		{"Raça", orMissing(strings.Join(races, " / "))},
		{"Divindade", god},
		{"Origem", orMissing(book.OriginLabel(dto.Origin))},
		{"Tamanho", orMissing(dto.Size)},
	}
}

func orMissing(value string) string {
	if strings.TrimSpace(value) == "" {
		return "—"
	}
	return value
}

// meterOf traduz o vital da ficha para o medidor do kit. O temporário chega
// escrito ("+6"), porque é assim que a ficha do grimório o mostra.
func meterOf(label string, vital sheetVital, kind ds.MeterKind) ds.Meter {
	temp, _ := strconv.Atoi(strings.TrimPrefix(vital.Temp, "+"))
	meter := ds.Meter{Label: label, Value: int(vital.Current), Max: int(vital.Max), Temp: temp, Kind: kind, Down: vital.Down}
	if kind == ds.MeterPV {
		meter.Tone = ui.HpTone(vital.Percent)
	}
	return meter
}

// sheetMenuLabel é o nome do ⋯ da ficha, nos três lugares que o abrem: o cabeçalho
// da ficha solta, e a fileira de seções e as abas da ficha dentro da sessão.
const sheetMenuLabel = "Quem é, nível e aparência"

// stripVitalName é o nome do botão do vital na faixa. Ele SUBSTITUI o texto do botão
// para quem ouve a tela, e por isso carrega tudo o que o texto mostra — a palavra de
// quem caiu e a reserva —, na ordem da frase da fileira da mesa (`barLabel`):
// "PV −1/63, morrendo, mais 30 temporários, ajustar".
func stripVitalName(label string, vital sheetVital) string {
	name := label + " " + vital.Fraction
	if vital.Down != "" {
		name += ", " + vital.Down
	}
	if vital.Temp != "" {
		name += ", mais " + strings.TrimPrefix(vital.Temp, "+") + " temporários"
	}
	return name + ", ajustar"
}

// vitalTone é o degrau da escada da barra da faixa: o do PV, e nenhum no PM.
func vitalTone(kind ds.MeterKind, vital sheetVital) string {
	if kind != ds.MeterPV {
		return ""
	}
	return ui.HpTone(vital.Percent)
}
