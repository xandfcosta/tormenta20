package book

import (
	"slices"
	"sync"

	"t20engine/domain/catalog/transcript"
)

// originsFromTranscript são as origens do livro (p85-95) na forma da tela, lidas direto em Go: os benefícios, o
// poder único e os itens iniciais. A lista fica ausente ou vazia como o livro a escreveu: o Amnésico (p86) não tem
// benefício, e a lista dele chega vazia, e não ausente.
func originsFromTranscript() []Origin {
	out := make([]Origin, len(transcript.Origins))
	for i, o := range transcript.Origins {
		origin := Origin{
			ID:   o.ID,
			Name: o.Name,
			UniquePower: OriginBenefit{
				ID:            o.UniquePower.ID,
				Name:          o.UniquePower.Name,
				Description:   o.UniquePower.Description,
				Choice:        powerChoiceFromTranscript(o.UniquePower.Choice),
				WordedEffects: cloneOrNil(o.UniquePower.WordedEffects),
			},
			BookPage:      o.BookPage,
			StartingItems: slices.Clone(o.StartingItems),
		}
		if o.Benefits != nil {
			origin.Benefits = make([]OriginBenefit, len(o.Benefits))
		}
		for j, b := range o.Benefits {
			origin.Benefits[j] = OriginBenefit{
				ID: b.ID, Name: b.Name, Description: b.Description, PowerPick: b.PowerPick,
				PowerUID: b.PowerUID, Expertise: b.Expertise,
			}
		}
		out[i] = origin
	}
	return out
}

var generalPowerIDByUID = sync.OnceValue(func() map[string]string {
	ids := map[string]string{}
	for _, power := range transcript.GeneralPowers {
		ids[power.UID] = power.ID
	}
	return ids
})

// PowerNamedBy é o poder geral que o benefício da origem dá pelo nome. O benefício só aponta: o texto e a página são os do
// poder.
//
//	power, named := book.PowerNamedBy(benefit) // o Sortudo, p131, no benefício "poder-sortudo" do Artista
func PowerNamedBy(benefit OriginBenefit) (GeneralPower, bool) {
	power, named := GeneralPowers()[generalPowerIDByUID()[benefit.PowerUID]]
	return power, named
}
