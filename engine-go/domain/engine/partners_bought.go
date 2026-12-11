package engine

import (
	"fmt"
	"slices"
	"strings"
)

// O ANIMAL COMPRADO é parceiro iniciante: "Animais comprados são parceiros iniciantes. Para parceiros de maior
// nível, você precisa adquiri-los através de uma habilidade" (p162). Ele vem da MOCHILA, e as três decisões do dono
// que o livro não fecha moram aqui: todo animal da mochila é parceiro, e não só o que o jogador marcasse; ele
// disputa o limite DEPOIS dos parceiros dos poderes, na ordem da mochila; e cada animal é um parceiro, então uma
// linha com dois cavalos ocupa duas vagas.

// boughtTier é o patamar de todo animal comprado (p162).
const boughtTier = "iniciante"

// boughtAnimals são os parceiros que a mochila dá, depois dos `taken` que os poderes já ocuparam do `limit`.
func (r *Ruleset) boughtAnimals(ch Character, taken, limit int) []Partner {
	var out []Partner
	for _, item := range ch.Items {
		if item.CatalogID == nil {
			continue
		}
		entry := r.itemOf(*item.CatalogID)
		if entry == nil || entry.Partner == nil {
			continue
		}
		kind, serves, idle := r.animalKind(ch, *entry, item.Choice)
		if kind == nil {
			continue
		}
		for unit := 1; unit <= max(item.Quantity, 1); unit++ {
			// O animal que não serve ao personagem não ocupa vaga; os outros disputam o limite na ordem de chegada.
			inLimit := idle == "" && taken < limit
			if idle == "" {
				taken++
			}
			partner := Partner{
				SourceID: fmt.Sprintf("item:%d:%d", item.ID, unit), Source: entry.Name, ItemID: item.ID,
				Types: []PartnerType{*kind}, Tier: boughtTier, InLimit: inLimit, Idle: idle,
			}
			if len(serves) > 1 {
				partner.Serves = serves
			}
			if entry.Partner.Untrained {
				partner.Note = fmt.Sprintf("sem treino de guerra: em combate, Cavalgar CD 20 por rodada para continuar montado (p%d)", entry.BookPage)
			}
			r.settleTheMount(&partner, ch, limit)
			// A recusa de montar do parceiro de PODER manda escolher a espécie em Por nível; o animal comprado não tem
			// essa escolha, e a recusa dele é dele.
			switch {
			case idle != "":
				partner.MountRefusal = idle
			case kind.Mount == nil:
				partner.MountRefusal = fmt.Sprintf("o %s não é uma montaria (p%d)", strings.ToLower(kind.Name), entry.BookPage)
			}
			partner.Mounted = partner.Mounted && partner.MountRefusal == ""
			partner.Modifiers, partner.WhenMounted, partner.Unmodeled = partnerBenefit(partner)
			out = append(out, partner)
		}
	}
	return out
}

// animalKind é o tipo que o animal serve a ESTE personagem: o escolhido no item, se serve; senão o primeiro que
// serve, na ordem do livro. Devolve também todos os que servem. Quando nenhum serve, o primeiro tipo, com o
// porquê — o animal fica parado.
func (r *Ruleset) animalKind(ch Character, entry CatalogItem, choice string) (*PartnerType, []PartnerType, string) {
	var fits []*PartnerType
	var conditions []string
	for _, option := range entry.Partner.Types {
		kind := r.book.partnerTypes[option.Type]
		if kind == nil {
			continue
		}
		if r.animalServes(ch, *kind, option.TrainedIn) {
			fits = append(fits, kind)
		}
		conditions = append(conditions, animalCondition(*kind, option.TrainedIn))
	}
	serves := make([]PartnerType, len(fits))
	for i, kind := range fits {
		serves[i] = *kind
	}
	if at := slices.IndexFunc(fits, func(k *PartnerType) bool { return k.ID == choice }); at >= 0 {
		return fits[at], serves, ""
	}
	if len(fits) > 0 {
		return fits[0], serves, ""
	}
	first := r.book.partnerTypes[entry.Partner.Types[0].Type]
	return first, nil, fmt.Sprintf("o %s só serve a quem %s (p%d)",
		strings.ToLower(entry.Name), strings.Join(conditions, ", ou a quem "), entry.BookPage)
}

// animalServes diz se o personagem pode usar o animal como este tipo: a espécie de montaria, se ela é maior que
// ele (p261); o outro tipo, se ele é treinado na perícia que o tipo pede (p162). O treino é o da coluna da ficha,
// o mesmo que o pré-requisito "treinado" dos poderes lê.
func (r *Ruleset) animalServes(ch Character, kind PartnerType, trainedIn string) bool {
	if kind.Mount != nil {
		_, fits := r.mountSizeFor(ch, kind)
		return fits
	}
	return trainedIn == "" || slices.ContainsFunc(ch.Expertises, func(e CharacterExpertise) bool {
		return e.Name == trainedIn && e.Trained
	})
}

// animalCondition é o que o tipo pede, escrito para a frase do animal parado: "é treinado em Adestramento, como
// perseguidor", "é menor que ele, como montaria".
func animalCondition(kind PartnerType, trainedIn string) string {
	if kind.Mount != nil {
		return "é menor que ele, como montaria"
	}
	if trainedIn != "" {
		return "é treinado em " + trainedIn + ", como " + strings.ToLower(kind.Name)
	}
	return "o tem, como " + strings.ToLower(kind.Name)
}
