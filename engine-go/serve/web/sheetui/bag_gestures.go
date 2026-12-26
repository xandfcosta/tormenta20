package sheetui

import (
	"strconv"

	"t20engine/domain/book"
)

// Os gestos e as frases dos diálogos da Mochila (`tempestade_bag_dialogs.templ`).

// writtenWeight é "2 × 0,5 espaço = 1", que é o que a carga conta.
func writtenWeight(sheet itemSheet) string {
	return strconv.FormatInt(sheet.Quantity, 10) + " × " + sheet.Slots + " espaço = " + sheet.Total
}

// equipCommand escreve o `@post` do lugar escolhido — guardar tem rota
// própria, porque guardar não passa por teto nenhum.
func equipCommand(v View, sheet itemSheet, place equipChoice) string {
	if place.Slot == "" {
		return sheetPost(v, "/itens/"+sheet.Command+"/guarda")
	}
	return sheetPost(v, "/itens/"+sheet.Command+"/equipa/"+place.Slot)
}

// improvementSignal é a expressão que diz se a melhoria está escolhida AGORA.
func improvementSignal(choice overlayChoice) string {
	return "$item_improvements.includes('" + choice.ID + "')"
}

// thatTogglesImprovementGesture liga ou desliga uma melhoria na lista do sinal.
//
// A lista é COPIADA antes de ser mexida (`[...$item_improvements]`): o sinal é um
// proxy, e escrever dentro dele item a item é a armadilha que o guia do Go
// registra — ler um índice que não existe o CRIA.
func thatTogglesImprovementGesture(choice overlayChoice) string {
	return "const escolhidas = [...$item_improvements]; const onde = escolhidas.indexOf('" + choice.ID + "'); " +
		"if (onde >= 0) { escolhidas.splice(onde, 1) } else { escolhidas.push('" + choice.ID + "') }; " +
		"$item_improvements = escolhidas"
}

// activeImprovements são as melhorias que o item tem gravadas.
func activeImprovements(sheet itemSheet) []string {
	ids := []string{}
	for _, choice := range sheet.Improvements {
		if choice.Active {
			ids = append(ids, choice.ID)
		}
	}
	return ids
}

func chosenMaterial(sheet itemSheet) string {
	for _, choice := range sheet.Materials {
		if choice.Active {
			return choice.ID
		}
	}
	return ""
}

// improvementsOfMax é o fim do "3 de 4 melhorias". Só fala do material em
// quem pode recebê-lo, e diz quando parte da conta veio no item.
func improvementsOfMax(sheet itemSheet) string {
	written := " de " + strconv.Itoa(book.MaxItemImprovements) + " melhorias"
	if sheet.BuiltInSlots > 0 {
		written += " · " + strconv.Itoa(sheet.BuiltInSlots) + " já no item"
	}
	if len(sheet.Materials) > 0 {
		written += " · o material conta como uma"
	}
	return written
}

// improvementLocked trava o interruptor DESLIGADO quando as vagas acabaram. O
// ligado não trava: ele precisa poder sair.
func improvementLocked(choice overlayChoice) string {
	return "!" + improvementSignal(choice) + " && $improvement_full"
}

// materialLocked trava o material quando não há material e as quatro vagas
// são de melhorias. Trocar um material por outro não muda a conta.
const materialLocked = "$item_material === '' && $improvement_full"
