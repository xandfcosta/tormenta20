package sheet

import (
	"fmt"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// MELHORIA E MATERIAL: a regra de quem cabe em quem, que a `Decision.ImproveItem` cobra. A lista do diálogo da
// tela filtra pela MESMA função (`OverlayFits`): a lista mostra o que cabe, e quem recusa o resto é a decisão —
// pré-validação de tela não é fronteira, e um pedido montado à mão põe corda de arco num escudo.

// OverlayFits diz se a melhoria (ou o material) `overlay` serve ao item `item`: à família dele e ao que o
// verbete dela exige do item (`book.ImprovementFitsItem`).
//
// Sobreposição SEM `appliesTo` serve a qualquer família: o catálogo usa o campo para restringir, e a ausência
// dele é "não restringe" — não "não serve a ninguém", que faria uma melhoria nova nascer inalcançável.
func OverlayFits(overlay, item book.Item) bool {
	family := book.ItemFamily(item)
	if len(overlay.AppliesTo) > 0 && !contains(overlay.AppliesTo, family) {
		return false
	}
	return book.ImprovementFitsItem(overlay.ID, item)
}

// itemTakesOverlays é a recusa do ITEM, antes de olhar o que se pede: o item próprio não tem família no catálogo,
// e o que o livro não deixa melhorar (o consumível) só aceita o pedido vazio, que tira o que houver.
func itemTakesOverlays(catalog *book.Item, requested bool) error {
	if catalog == nil {
		return fmt.Errorf("um item custom não recebe melhoria: ele não tem família no catálogo")
	}
	if requested && !catalog.TakesImprovements() {
		return fmt.Errorf("%q não recebe melhoria nem material", catalog.Name)
	}
	return nil
}

// overlaysFitItem confere cada id do pedido: que ele existe no catálogo, que é da categoria certa (melhoria
// não entra no campo do material e vice-versa) e que serve ao item (`OverlayFits`). O item já passou pelo
// `itemTakesOverlays`.
func overlaysFitItem(catalog book.Item, ids []string, category string) error {
	for _, id := range ids {
		overlay := book.ItemByID(id)
		if overlay == nil || overlay.Category != category {
			return fmt.Errorf("%q não é uma %s do livro", id, overlayCategoryName(category))
		}
		if !OverlayFits(*overlay, catalog) {
			return fmt.Errorf("%q não cabe em %q", overlay.Name, catalog.Name)
		}
	}
	return nil
}

// improvementCountProblem confere o pedido contra as regras do livro, contando o que o verbete já traz. Quem
// não pede nada passa: tirar é sempre possível, mesmo do item com as vagas estouradas.
func improvementCountProblem(catalog *book.Item, improvements []string, material string) error {
	if len(improvements) == 0 && material == "" {
		return nil
	}
	builtIn, builtInMaterial := book.BuiltInOverlays(catalog)
	if material != "" && builtInMaterial != "" {
		return fmt.Errorf("este item já é de %s, e o material é um só", book.ItemByID(builtInMaterial).Name)
	}
	withMaterial := material != "" || builtInMaterial != ""
	if err := book.FitsImprovementCount(len(improvements)+len(builtIn), withMaterial); err != nil {
		return err
	}
	return book.ImprovementSetProblem(improvements, builtIn, withMaterial)
}

// splitImprovementIDs separa as melhorias do livro das da mesa, que o mestre escreve e que respondem a outra
// regra (`tableImprovementsFit`).
func splitImprovementIDs(ids []string) (fromBook, fromTable []string) {
	for _, id := range ids {
		if strings.HasPrefix(id, engine.TableImprovementPrefix) {
			fromTable = append(fromTable, id)
		} else {
			fromBook = append(fromBook, id)
		}
	}
	return fromBook, fromTable
}

// tableImprovementsFit é a recusa da melhoria da mesa: ela tem de ser desta mesa, de quem pede, e caber no
// item. A que JÁ ESTÁ no item passa: o gesto regrava a lista inteira, e o mestre mudar quem pode usar não pode
// travar as outras melhorias daquele item. O item já passou pelo `itemTakesOverlays`.
func tableImprovementsFit(
	world *engine.Ruleset, characterID int64, catalog book.Item, applied, ids []string,
) error {
	var table []engine.TableImprovement
	if world != nil {
		table = world.TableImprovements()
	}
	for _, id := range ids {
		if contains(applied, id) {
			continue
		}
		if err := book.TableImprovementOfferProblem(table, id, characterID, catalog); err != nil {
			return err
		}
	}
	return nil
}

func overlayCategoryName(category string) string {
	if category == "material" {
		return "material"
	}
	return "melhoria"
}
