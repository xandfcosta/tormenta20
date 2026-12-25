package engine

import (
	"cmp"
	"slices"
	"strings"

	"t20engine/domain/catalog/transcript"
)

// OS PARCEIROS DOS PODERES: o poder que declara `Partner` dá um, de classe, geral, concedido ou da origem. O tipo sai da
// escolha do poder, ou do próprio `Partner` quando é fixo (o Homúnculo, p69); e o patamar, do nível NA CLASSE que
// concede o poder, ou do nível do personagem no poder geral. Outro poder pode APRIMORAR um parceiro já dado: um segundo
// tipo, ou o dobro do tipo original (p62).

// PartnerGrant é o que um poder faz com parceiros — o `transcript.PartnerGrant`, com os modificadores do motor.
// O que DÁ um traz os níveis em que ele muda de patamar (`Tiers`) e, quando o tipo não é escolha, o tipo
// (`Type`). O que APRIMORA um que outro poder deu traz esse poder (`Upgrades`) e o que dá a ele (`Gives`):
// `PartnerSecondType`, com a escolha no par "companheiro:tipo"; `PartnerDoubled`, com a escolha no companheiro; ou
// `PartnerBenefit`, sem escolha, com os `Modifiers`.
type PartnerGrant struct {
	Tiers     []PartnerTierAt `json:"tiers"`
	Type      string          `json:"type"`
	Upgrades  string          `json:"upgrades"`
	Gives     string          `json:"gives"`
	Modifiers []Modifier      `json:"modifiers"`
	// PresentWhile e OutsideLimit são os do `transcript.PartnerGrant`: o parceiro que só existe enquanto o efeito
	// daquela ativação vive, e o que não ocupa vaga.
	PresentWhile string `json:"presentWhile"`
	OutsideLimit bool   `json:"outsideLimit"`
	// Shape é a forma do `transcript.PartnerShape`: o tipo a mais enquanto o efeito daquela ativação vive.
	Shape *PartnerShape `json:"shape"`
	// Sacrifice é o do `transcript.PartnerGrant`: o que se sacrifica para sofrer metade do dano.
	Sacrifice string `json:"sacrifice"`
	// Animal é o do `transcript.PartnerGrant`.
	Animal bool `json:"animal"`
}

// PartnerShape é o `transcript.PartnerShape`.
type PartnerShape = transcript.PartnerShape

// O que um aprimoramento dá ao parceiro (`PartnerGrant.Gives`).
const (
	PartnerSecondType = "second-type"
	PartnerDoubled    = "doubled"
	// PartnerBenefit são modificadores a mais: a Montaria Corajosa, +1d6 no dano corpo a corpo (p54).
	PartnerBenefit = "benefit"
)

// PartnerTierAt é o nível na classe a partir do qual o parceiro tem o patamar.
type PartnerTierAt = transcript.PartnerTierAt

// powerPartners são os parceiros que os poderes dão, na ordem dos poderes e das escolhas, ainda sem vaga.
func (r *Ruleset) powerPartners(ch Character) []Partner {
	picks := parsePowerChoices(ch.PowerChoices)
	owned := r.ownedPowersOfEveryClass(ch)
	var out []Partner
	for _, source := range r.partnerSources(ch, owned) {
		// O poder sem patamares dá o PARCEIRO ESPECIAL, que não tem patamar (p38, p54, p85); o que tem patamares
		// ainda não deu nada antes do primeiro.
		tier := partnerTierAt(*source.grant, source.level)
		if tier == "" && len(source.grant.Tiers) > 0 {
			continue
		}
		// O PARCEIRO QUE VEM E VAI só soma enquanto o efeito que o chamou vive (decisão do dono).
		called, kept := source.grant.PresentWhile, ""
		if called != "" {
			kept = r.partnerKeptBy(ch, called)
		}
		absent := called != "" && kept == "" && !hasEffectOf(ch, called)
		for _, pick := range source.kinds(picks) {
			kind := r.book.partnerTypes[pick]
			if kind == nil {
				continue
			}
			partner := Partner{
				SourceID: source.id, Source: source.name, Types: []PartnerType{*kind}, Tier: tier,
				Special: kind.Special, OutsideLimit: source.grant.OutsideLimit, CalledBy: called, Absent: absent, KeptBy: kept,
				Sacrifice: source.grant.Sacrifice, Granted: source.granted, Animal: source.grant.Animal,
				extra: source.extra(picks), class: source.class,
			}
			r.upgradePartner(&partner, owned, picks)
			r.shapePartner(ch, &partner, source.grant.Shape)
			out = append(out, partner)
		}
	}
	return out
}

// partnerSource é um poder que DÁ parceiro, com o nível que decide o patamar.
type partnerSource struct {
	id, name string
	// class é a classe do poder, vazia no poder geral: é ela que diz o atributo-chave (`KeyAttribute`).
	class string
	// pickedIsTheType diz que a escolha do poder é o TIPO do parceiro. No poder da origem com tipo fixo ela é a
	// perícia que o animal do Amigo Especial dá (p85); no sem tipo fixo, é o tipo (o Antigo Mestre, p94).
	pickedIsTheType bool
	// granted diz que o poder é concedido, e não de classe, geral ou da origem.
	granted bool
	grant   *PartnerGrant
	level   int
}

// partnerSources são os poderes que dão parceiro, na ordem em que a ficha os pegou: é a ordem em que eles
// disputam o limite, e quem chegou depois fica de fora (decisão do dono). A ordem de chegada é a da lista de
// poderes da ficha, e não a do catálogo, que é a do `ownedPowersOfEveryClass`; o poder que a classe dá sem
// escolha não está na lista e vem antes. O patamar do poder de classe conta o nível NA CLASSE; o do poder geral,
// o do personagem.
func (r *Ruleset) partnerSources(ch Character, owned []classPowerAtLevel) []partnerSource {
	var out []partnerSource
	for _, power := range owned {
		if power.Partner != nil && power.Partner.Upgrades == "" {
			out = append(out, partnerSource{
				id: power.ID, name: power.Name, class: power.ClassName, grant: power.Partner, level: power.ClassLevel,
				pickedIsTheType: true,
			})
		}
	}
	for _, id := range r.chosenGeneralPowers(ch).list {
		if power := r.getGeneralPower(id); power != nil && power.Partner != nil {
			out = append(out, partnerSource{id: power.ID, name: power.Name, grant: power.Partner, level: ch.Level, pickedIsTheType: true})
		}
	}
	// O poder CONCEDIDO conta o nível do personagem, como o geral: não há classe que o conceda.
	for _, power := range r.grantedPowersInForce(ch) {
		if power.Partner != nil {
			out = append(out, partnerSource{id: power.ID, name: power.Name, grant: power.Partner, level: ch.Level, pickedIsTheType: true, granted: true})
		}
	}
	if origin := r.getOrigin(ch.Origin); origin != nil && origin.UniquePower.Partner != nil &&
		slices.Contains(parseChoiceSet(ch.OriginChoices).list, origin.UniquePower.ID) {
		unique := origin.UniquePower
		out = append(out, partnerSource{
			id: unique.ID, name: unique.Name, grant: unique.Partner, level: ch.Level,
			pickedIsTheType: unique.Partner.Type == "",
		})
	}
	taken := parseChoiceSet(ch.ClassPowers).list
	slices.SortStableFunc(out, func(a, b partnerSource) int {
		return cmp.Compare(slices.Index(taken, a.id), slices.Index(taken, b.id))
	})
	return out
}

// kinds são os tipos do parceiro deste poder: a escolha, quando ela é o tipo, ou o tipo FIXO, que vale sem escolha —
// o Homúnculo não tem escolha, e o cavalo do cavaleiro é o cavalo até a ficha escolher outra espécie (p55).
func (s partnerSource) kinds(picks map[string][]string) []string {
	var kinds []string
	if s.pickedIsTheType {
		kinds = picks[s.id]
	}
	if len(kinds) == 0 && s.grant.Type != "" {
		kinds = []string{s.grant.Type}
	}
	return kinds
}

// extra é o bônus que o poder dá ao parceiro além do tipo, com a escolha do poder no alvo quando ela não é o tipo
// (a perícia do animal do Amigo Especial, p85).
func (s partnerSource) extra(picks map[string][]string) []Modifier {
	if s.pickedIsTheType {
		return slices.Clone(s.grant.Modifiers)
	}
	return expandChoiceModifiers(s.grant.Modifiers, picks[s.id], nil)
}

// upgradePartner aplica ao parceiro os aprimoramentos que apontam para ele: o poder que aprimora o que o deu, com
// a escolha no tipo original dele. O aprimoramento de um companheiro que a ficha não tem não acha ninguém.
func (r *Ruleset) upgradePartner(partner *Partner, owned []classPowerAtLevel, picks map[string][]string) {
	original := partner.Types[0].ID
	for _, power := range owned {
		if power.Partner == nil || power.Partner.Upgrades != partner.SourceID {
			continue
		}
		if power.Partner.Gives == PartnerBenefit {
			partner.extra = append(partner.extra, power.Partner.Modifiers...)
			continue
		}
		for _, pick := range picks[power.ID] {
			companion, second, _ := strings.Cut(pick, ":")
			if companion != original {
				continue
			}
			switch power.Partner.Gives {
			case PartnerDoubled:
				partner.Doubled = true
			case PartnerSecondType:
				if kind := r.book.partnerTypes[second]; kind != nil {
					partner.Types = append(partner.Types, *kind)
				}
			}
		}
	}
}

// partnerTierAt é o patamar do parceiro no nível que conta para ele: o último degrau alcançado, ou vazio antes do
// primeiro.
func partnerTierAt(grant PartnerGrant, level int) string {
	tier := ""
	for _, step := range grant.Tiers {
		if level >= step.Level {
			tier = step.Tier
		}
	}
	return tier
}
