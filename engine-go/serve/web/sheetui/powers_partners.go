package sheetui

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// OS PARCEIROS NA FICHA (p260): eles moram na folha do poder que os dá — e o animal comprado, na folha do item
// na Mochila (p162), e o da magia, na folha dela em vigor —, e o bônus constante deles já está nas contas,
// decomposto com o nome do parceiro. A folha diz o resto — o patamar, o que o motor não soma e quem passou do
// limite.

// partnerLine é um parceiro na folha do poder ou do item que o dá.
type partnerLine struct {
	// Name é o tipo e o patamar ("Guardião mestre"), e Gives o que ele dá, escrito.
	Name  string
	Gives string
	// Short é o parceiro no resumo da magia em vigor: "guardião veterano", ou "elemental do fogo".
	Short      string
	OutOfLimit bool
	// Why é a marca de quem passou do limite, com o limite, ou por que o animal comprado não serve ao personagem.
	Why string
	// Note é o que a ficha só informa: o Cavalgar do animal sem treino de guerra (p162).
	Note string
	// Mount é a chave do parceiro no gesto de montar, vazia quando não se monta nele agora; Mounted diz que o
	// personagem já está nele, e CannotMount é por que a montaria não se monta (o tamanho, p261).
	Mount       string
	Mounted     bool
	CannotMount string
	// Dismiss é o lugar do parceiro da magia no gesto de dispensar ("41/2"), vazio no que ela trouxe sozinho: ali o
	// Tirar da magia já o manda embora.
	Dismiss string
	// DismissVerb é o que o gesto diz: "Dispensar", ou "Desfazer" no parceiro que a magia só melhorou.
	DismissVerb string
	// SendTo é o endereço que troca quem o parceiro ajuda ("41/2/ajuda/aliado"), vazio no que não se manda, e SendVerb o
	// que o gesto diz.
	SendTo   string
	SendVerb string
	// PassTo é a quem o parceiro pode ser passado (p260), CannotPass por que não pode, e PassHelp o que isso custa. Os três
	// ficam vazios no que não se oferece. CallBack é a chave do parceiro passado, no gesto de chamá-lo de volta.
	PassTo     []passOption
	CannotPass string
	PassTitle  string
	PassHelp   string
	CallBack   string
	// PassList é o `$sheet_dialog` da lista de quem pode receber, que só se desenha aberta: contar as vagas monta a ficha de
	// cada companheiro.
	PassList string
	// position é o lugar do parceiro na linha da magia, que o Dispensar nomeia.
	position int64
}

// partnersOf são os parceiros da ficha, e o limite; nada sem o motor.
func partnersOf(dto sheet.CharacterDTO) ([]engine.Partner, int) {
	if dto.Ruleset == nil {
		return nil, 0
	}
	ec, err := sheet.EngineCharacterFrom(dto)
	if err != nil {
		return nil, 0
	}
	return dto.Ruleset.PartnersWithOutdone(ec)
}

// partnerHome é a folha onde o parceiro mora: o poder que o dá, a linha da mochila do animal comprado, ou a magia em
// vigor que o trouxe, ou a linha do que outro personagem passou. O do poder concedido mora na linha dele no acervo, que
// tem o id prefixado (`book.DivinePowerID`).
func partnerHome(p engine.Partner) string {
	switch {
	case p.ItemID != 0:
		return itemPartnerHome(p.ItemID)
	case p.EffectID != 0:
		return effectPartnerHome(p.EffectID)
	case p.LoanID != 0:
		return loanPartnerHome(p.LoanID)
	case p.Granted:
		return book.DivinePowerID(p.SourceID)
	}
	return p.SourceID
}

// effectPartnerPlace é o lugar de um parceiro da magia na rota do gesto que o manda embora: "41/2".
func effectPartnerPlace(effectID, position int64) string {
	return strconv.FormatInt(effectID, 10) + "/" + strconv.FormatInt(position, 10)
}

func effectPartnerHome(effectID int64) string { return "effect:" + strconv.FormatInt(effectID, 10) }

// effectPartnerLines são as linhas da magia em vigor: os parceiros que ela trouxe (`brought`) e os que ela melhorou, com
// o Dispensar em cada uma quando são mais de uma. O parceiro melhorado mora na folha dele, e aqui
// vai só o nome; o servo que só obedece não é parceiro, e só aparece aqui.
func effectPartnerLines(effect sheet.EffectDTO, brought []partnerLine, partners []engine.Partner) []partnerLine {
	lines := slices.Clone(brought)
	for _, up := range effect.Partners {
		if up.Kind() == engine.PartnerOnlyObeys {
			nature := engine.VarietyOfTheBrought(effect.PartnerSpell, up).Nature
			lines = append(lines, partnerLine{
				Name: capitalized(nature), Short: nature, Gives: "só obedece: não acompanha você, e não conta no limite",
				DismissVerb: "Dispensar", position: up.Position,
			})
		}
		if up.Kind() != engine.PartnerRaised {
			continue
		}
		line := partnerLine{
			Name: "Parceiro melhorado", Short: "melhora um parceiro que não está mais na ficha",
			Gives: "ele não está mais na ficha", DismissVerb: "Desfazer", position: up.Position,
		}
		if at := slices.IndexFunc(partners, func(p engine.Partner) bool { return p.Key() == up.Raises }); at >= 0 {
			p := partners[at]
			line.Name, line.Gives = p.Source+": "+p.Label(), "melhorado enquanto a magia durar"
			line.Short = "melhora " + p.Source + " (" + strings.ToLower(p.Types[0].Name) + ")"
		}
		lines = append(lines, line)
	}
	if len(effect.Partners) > 1 {
		for i := range lines {
			lines[i].Dismiss = effectPartnerPlace(effect.ID, lines[i].position)
		}
	}
	return lines
}

// countedShorts são os parceiros no resumo da magia, com os iguais juntos: "objeto Minúsculo ×3", "objeto Pequeno".
func countedShorts(partners []partnerLine) []string {
	var names []string
	count := map[string]int{}
	for _, partner := range partners {
		if count[partner.Short]++; count[partner.Short] == 1 {
			names = append(names, partner.Short)
		}
	}
	for i, name := range names {
		if count[name] > 1 {
			names[i] = name + " ×" + strconv.Itoa(count[name])
		}
	}
	return names
}

func itemPartnerHome(item int64) string { return "item:" + strconv.FormatInt(item, 10) }

// partnerLinesByHome são as linhas dos parceiros, agrupadas pela folha que dá cada um (`partnerHome`): "Guardião
// mestre" e "Defesa +4", com o benefício em palavras depois do que o motor soma, e a quem dos `companions` cada um pode ser
// passado.
func partnerLinesByHome(partners []engine.Partner, limit int, companions []sheet.Companion) map[string][]partnerLine {
	out := map[string][]partnerLine{}
	for _, p := range partners {
		parts := []string{}
		for _, m := range p.Modifiers {
			badge := modifierBadge(m)
			if p.IsOutdone(m) {
				badge += " (não soma: vale o maior entre parceiros)"
			}
			parts = append(parts, badge)
		}
		// Montado, a linha já diz "montado" ao lado do nome, e o que a montaria dá vem sem o prefixo.
		if mounted := whenMountedText(p); mounted != "" {
			if !p.Mounted {
				mounted = "montado: " + mounted
			}
			parts = append(parts, mounted)
		}
		if p.Unmodeled != "" {
			parts = append(parts, p.Unmodeled)
		}
		if p.Special {
			parts = append(parts, "não conta no limite (p"+strconv.Itoa(p.Types[0].BookPage)+")")
		}
		if p.Stats != "" {
			parts = append(parts, p.Stats)
		}
		if p.MaxPmPenalty > 0 {
			parts = append(parts, "PM máximo −"+strconv.FormatInt(p.MaxPmPenalty, 10)+" enquanto durar")
		}
		if spell, known := book.SpellByID(p.SpellID); known && spell.Partner != nil && spell.Partner.Note != "" {
			parts = append(parts, spell.Partner.Note)
		}
		if p.OutsideLimit && p.SpellID != "" {
			parts = append(parts, "não conta no limite")
		}
		if p.RaisedBy != "" {
			parts = append(parts, "melhorado por "+p.RaisedBy)
		}
		if p.KeptBy != "" {
			parts = append(parts, "sempre presente, pela regra da mesa "+p.KeptBy)
		}
		line := partnerLine{
			Name: partnerTitle(p), Short: cmp.Or(p.Nature, p.Label()), DismissVerb: "Dispensar", Gives: strings.Join(parts, " · "), OutOfLimit: !p.InLimit,
			Mounted: p.Mounted, Note: p.Note, position: p.EffectPosition,
		}
		if p.Commanded {
			who := helpsAnAlly
			line.SendVerb = "Mandar ajudar outra criatura"
			if p.WithAlly {
				who, line.SendVerb = helpsTheCaster, "Mandar ajudar você"
			}
			line.SendTo = effectPartnerPlace(p.EffectID, p.EffectPosition) + "/ajuda/" + who
		}
		// A montaria que espera o gesto: o Montar, ou a razão de não poder (o tamanho, p261). O filhote e a que
		// passou do limite já dizem o porquê no resto da linha.
		if p.Rideable && p.InLimit && !p.Mounted {
			if line.CannotMount = p.MountRefusal; line.CannotMount == "" {
				line.Mount = p.Key()
			}
		}
		switch {
		case p.Absent:
			// O ausente diz o que daria, e que é o Usar do poder que o chama.
			line.Why = "não está presente: chame com o Usar"
		case p.WithAlly:
			line.Why = "ajuda " + cmp.Or(p.HelpsName, "outra criatura") + ": o bônus não soma aqui"
		case p.Idle != "":
			// O animal que não serve não é tipo nenhum para o personagem: a linha leva o nome do animal, sem patamar,
			// e diz só por quê.
			line.Name, line.Gives, line.Why = p.Source, "", p.Idle
		case !p.InLimit:
			noun := " parceiros"
			if limit == 1 {
				noun = " parceiro"
			}
			line.Why = "fora do limite de " + strconv.Itoa(limit) + noun + ": não soma"
		}
		offerPassing(&line, p, companions)
		out[partnerHome(p)] = append(out[partnerHome(p)], line)
	}
	return out
}

// partnerTitle é o nome do parceiro na linha: "Guardião veterano", ou "Elemental do fogo: destruidor combatente mestre".
func partnerTitle(p engine.Partner) string {
	if p.Nature == "" {
		return p.Title()
	}
	return capitalized(p.Nature) + ": " + p.Label()
}

// whenMountedText é o que a montaria dá a quem a monta, escrito: "deslocamento 15m, ataque corpo a corpo +2".
// Vazio no parceiro que não é montaria.
func whenMountedText(p engine.Partner) string {
	parts := []string{}
	if p.LandMetres > 0 {
		parts = append(parts, "deslocamento "+strconv.Itoa(p.LandMetres)+"m")
	}
	if p.FlyMetres > 0 {
		parts = append(parts, "voo "+strconv.Itoa(p.FlyMetres)+"m")
	}
	for _, m := range p.WhenMounted {
		parts = append(parts, modifierBadge(m))
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ", ")
}
