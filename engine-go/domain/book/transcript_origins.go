package book

import (
	"slices"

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
			origin.Benefits[j] = OriginBenefit{ID: b.ID, Name: b.Name, Description: b.Description, PowerPick: b.PowerPick}
		}
		out[i] = origin
	}
	return out
}
