package sheetui

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"t20engine/domain/engine"
	"t20engine/infra/db/sqlcgen"
)

// O ANIMAL COMPRADO é parceiro (p162), e a folha do item é a casa dele: as linhas do parceiro, uma por animal, e a
// escolha do tipo quando ele serve a mais de um (o cão de caça do hynne treinado em Adestramento). A escolha só
// oferece o que serve AGORA (decisão do dono); o motor relê a escolha guardada contra a ficha a cada conta, então
// destreinar a perícia não deixa um tipo que não serve mais.

// itemPartnerKind é a escolha na folha: o tipo em uso e os que servem.
type itemPartnerKind struct {
	Chosen  string
	Options []partnerKindOption
}

// partnerKindOption é um tipo na escolha. A espécie de montaria se escreve "Montaria": o nome dela é o do próprio
// animal ("Cão de caça"), que a folha já leva no título, e a pergunta é perseguidor ou montaria.
type partnerKindOption struct {
	ID, Label string
}

// partnerKindOnTheItemSheet é a escolha do animal desta linha da mochila, ou nil quando ele serve a um tipo só.
func partnerKindOnTheItemSheet(partners []engine.Partner, item int64) *itemPartnerKind {
	for _, p := range partners {
		if p.ItemID == item && p.Serves != nil {
			kind := &itemPartnerKind{Chosen: p.Types[0].ID}
			for _, option := range p.Serves {
				label := option.Name
				if option.Mount != nil {
					label = "Montaria"
				}
				kind.Options = append(kind.Options, partnerKindOption{ID: option.ID, Label: label})
			}
			return kind
		}
	}
	return nil
}

// choosesTheItemPartner grava o tipo do animal comprado.
func choosesTheItemPartner(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	itemID, err := pathItemID(r)
	if err != nil {
		return err
	}
	return s.commands.ChooseItemPartner(r.Context(), s.caller(r), row.ID, itemID, chi.URLParam(r, "tipo"))
}
