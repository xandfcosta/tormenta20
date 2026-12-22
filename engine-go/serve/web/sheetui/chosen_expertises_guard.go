package sheetui

import (
	"net/http"

	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// keepsChosenExpertises recusa o gesto que tiraria a ficha de uma escolha que nomeia perícia, pela regra do
// `sheet.KeepsChosenExpertises`. Passam por aqui os gestos que ainda decidem na tela e mexem no N ou no treino: o
// item vestido e o atributo de raça. Usar item, melhoria e material não mudam a Inteligência permanente — a poção é
// efeito aplicado, que já não conta.
func (s Scene) keepsChosenExpertises(r *http.Request, row sqlcgen.Character, change func(*sheet.CharacterDTO)) error {
	dto, err := s.deps.LoadRebuilt(r.Context(), row)
	if err != nil {
		return err
	}
	return sheet.KeepsChosenExpertises(dto, change)
}

// withoutItem tira o item da cópia; equippedAs o põe no lugar pedido.
func withoutItem(itemID int64) func(*sheet.CharacterDTO) {
	return func(dto *sheet.CharacterDTO) {
		kept := dto.Items[:0]
		for _, it := range dto.Items {
			if it.ID != itemID {
				kept = append(kept, it)
			}
		}
		dto.Items = kept
	}
}

func equippedAs(itemID int64, place *string) func(*sheet.CharacterDTO) {
	return func(dto *sheet.CharacterDTO) {
		for i := range dto.Items {
			if dto.Items[i].ID == itemID {
				dto.Items[i].Equipped = place
			}
		}
	}
}
