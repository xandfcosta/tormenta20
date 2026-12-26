package sheetui

import (
	"fmt"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
)

// requirementsFor é o pré-requisito do poder por extenso, com quantos outros poderes da Tormenta faltam a esta ficha. Ele
// INFORMA e não barra: quem decide se o poder vale é o mestre. O espaço inseparável segura o número na linha a 390px.
//
//	requirementsFor(dto, "asas-insetoides") // "4 outros poderes da Tormenta (faltam 2)"
func requirementsFor(dto sheet.CharacterDTO, powerID string) string {
	written := book.PowerRequirements(powerID)
	needed := book.GeneralPowers()[powerID].RequiresOtherPowers
	if needed == 0 {
		return written
	}
	world, ch, err := sheet.EngineSheetOf(dto, "contar os poderes da Tormenta")
	if err != nil {
		// Sem o motor não há conta: a ficha diz só o que o livro pede, e nunca que falta o que talvez não falte.
		return written
	}
	switch missing := needed - world.TormentaPowersBesides(ch, powerID); {
	case missing <= 0:
		return written
	case missing == 1:
		return written + " (falta\u00a01)"
	default:
		return fmt.Sprintf("%s (faltam\u00a0%d)", written, missing)
	}
}
