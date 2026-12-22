package sheetui

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/sheet"

	"github.com/go-chi/chi/v5"

	"t20engine/infra/db/sqlcgen"
)

// OS COMANDOS DA ABA MOCHILA.

// addCatalogItem põe na mochila um item do Capítulo 3. Ver `character.Commands.AddCatalogItem`.
func addCatalogItem(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	_, err := s.commands.AddCatalogItem(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "catalogo"))
	return err
}

// addCustomItem cria o item que o livro não tem. Ver `character.Commands.AddCustomItem`.
func addCustomItem(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	name, amount, spaces := customItemAsked(signals)
	_, err := s.commands.AddCustomItem(r.Context(), s.caller(r), row.ID, name, amount, spaces)
	return err
}

// editItem grava nome, quantidade e espaços do item. Ver `character.Commands.EditItem`.
func editItem(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	itemID, err := pathItemID(r)
	if err != nil {
		return err
	}
	name, amount, spaces := customItemAsked(signals)
	return s.commands.EditItem(r.Context(), s.caller(r), row.ID, itemID, name, amount, spaces)
}

// removeItemFromSheet tira o item da ficha. Ver `character.Commands.RemoveItem`.
func removeItemFromSheet(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	itemID, err := pathItemID(r)
	if err != nil {
		return err
	}
	return s.commands.RemoveItem(r.Context(), s.caller(r), row.ID, itemID)
}

// itemGesture faz um gesto que muda o que a ficha carrega, com a recusa das perícias
// escolhidas e as condições que o PV pede, sobre UMA carga só: as duas perguntas leem a
// mesma simulação. O item pode dar PV (os anéis, p342) ou Constituição, então guardá-lo
// com pouca vida pode derrubar.
func (s Scene) itemGesture(
	r *http.Request, row sqlcgen.Character, change func(*sheet.CharacterDTO), persist func() error,
) error {
	dto, err := s.deps.LoadRebuilt(r.Context(), row)
	if err != nil {
		return err
	}
	if err := sheet.KeepsChosenExpertises(dto, change); err != nil {
		return err
	}
	projected := dto
	projected.Items = slices.Clone(dto.Items)
	change(&projected)
	if err := persist(); err != nil {
		return err
	}
	return s.plays.FollowMaximumChange(r.Context(), dto, projected)
}

// useItem gasta uma unidade do consumível. Ver `character.Commands.UseItem`. Os números rolados vêm por sinal
// porque quem rola é a MESA, e o campo vazio é a média.
func useItem(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	itemID, err := pathItemID(r)
	if err != nil {
		return err
	}
	return s.commands.UseItem(r.Context(), s.caller(r), row.ID, itemID, signals.ItemHPRoll, signals.ItemMPRoll)
}

// applyOverlays grava as melhorias e o material escolhidos.
//
// A COMPATIBILIDADE é conferida AQUI (`fitsItemImprovement`), no servidor, e não
// só pelo filtro do diálogo: filtro é UX, e quem postar na mão passa por cima.
func applyOverlays(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	item, err := s.sheetItem(r, row.ID)
	if err != nil {
		return err
	}
	catalog := book.ItemByID(itemCatalog(item))
	if twice := book.RepeatedImprovement(signals.ItemImprovements); twice != "" {
		return fmt.Errorf("a melhoria %q veio duas vezes: cada melhoria entra uma vez no item", twice)
	}
	if err := fitsTheImprovementRules(catalog, signals); err != nil {
		return err
	}
	fromBook, fromTable := splitImprovementIDs(signals.ItemImprovements)
	if err := fitsItemImprovement(catalog, fromBook, "improvement"); err != nil {
		return err
	}
	if err := tableImprovementsFit(s, r, row, item, catalog, fromTable); err != nil {
		return err
	}
	materials := []string{}
	if signals.ItemMaterial != "" {
		materials = append(materials, signals.ItemMaterial)
	}
	if err := fitsItemImprovement(catalog, materials, "material"); err != nil {
		return err
	}
	// O ENCANTO NÃO PASSA POR AQUI: quem encanta é o MESTRE, pelo gesto
	// próprio (`enchantsTheItem`), que confere quem pede. Este gesto não lê o
	// `ItemEnchants`, então um pedido de melhorias montado à mão com encantos
	// não grava nenhum.
	// Pelo `itemGesture`: a melhoria pode dar PV, e tirá-la com pouca vida derruba como guardar o item.
	withOverlays := func(dto *sheet.CharacterDTO) {
		for i := range dto.Items {
			if dto.Items[i].ID == item.ID {
				dto.Items[i].Improvements = sheet.MarshalStrings(&signals.ItemImprovements)
				dto.Items[i].Material = nil
				if signals.ItemMaterial != "" {
					dto.Items[i].Material = &signals.ItemMaterial
				}
			}
		}
	}
	return s.itemGesture(r, row, withOverlays, func() error {
		return s.plays.SaveItemOverlays(r.Context(), item.ID, signals.ItemImprovements, signals.ItemMaterial)
	})
}

// toggleOversizedWeapon liga ou desliga a marca de arma de categoria maior. Marcar
// passa pelo teto de carga, porque a arma ocupa um espaço a mais (p106).
func toggleOversizedWeapon(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	item, err := s.sheetItem(r, row.ID)
	if err != nil {
		return err
	}
	dto, err := s.deps.LoadRebuilt(r.Context(), row)
	if err != nil {
		return err
	}
	marked := slices.ContainsFunc(dto.Items, func(i sheet.ItemDTO) bool { return i.ID == item.ID && i.Oversized })
	if !marked {
		if err := sheet.RefusesPastTheDouble(dto, float64(item.Quantity)); err != nil {
			return err
		}
	}
	return s.plays.ToggleOversizedWeapon(r.Context(), item.ID)
}

// customItemAsked lê nome, quantidade e espaços do formulário: o vazio da quantidade é um, e o dos espaços é um. As
// bordas de cada um são do `sheet.Decision`, que recusa com a frase que a tela mostra.
func customItemAsked(signals Signals) (string, int64, float64) {
	name, amount, spaces := "", int64(1), 1.0
	if signals.ItemName != nil {
		name = strings.TrimSpace(*signals.ItemName)
	}
	if signals.ItemQtd != nil {
		amount = *signals.ItemQtd
	}
	if signals.ItemSlots != nil {
		spaces = *signals.ItemSlots
	}
	return name, amount, spaces
}

// stowItem tira o item da mão ou do corpo e o devolve à mochila.
func stowItem(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	itemID, err := pathItemID(r)
	if err != nil {
		return err
	}
	return s.commands.EquipItem(r.Context(), s.caller(r), row.ID, itemID, "")
}

// equipItemFromSheet põe o item na mão, no corpo ou na pata. Ver `character.Commands.EquipItem`.
func equipItemFromSheet(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	itemID, err := pathItemID(r)
	if err != nil {
		return err
	}
	return s.commands.EquipItem(r.Context(), s.caller(r), row.ID, itemID, chi.URLParam(r, "slot"))
}

// sheetItem lê o item do caminho e CONFERE que ele é desta ficha.
//
// A posse do personagem já foi conferida pelo `sheetCommand`; o que falta é a
// do item, e sem ela um id de outra ficha passaria — a consulta é por id e o
// `characterId` só entraria no `UPDATE`, que não acusaria nada por afetar zero
// linhas.
func (s Scene) sheetItem(r *http.Request, characterID int64) (sqlcgen.GetItemRow, error) {
	id, err := pathItemID(r)
	if err != nil {
		return sqlcgen.GetItemRow{}, err
	}
	item, err := s.deps.GestureTx().Queries(r.Context()).GetItem(r.Context(), id)
	if err != nil || item.Characterid != characterID {
		return sqlcgen.GetItemRow{}, fmt.Errorf("o item %d não é desta ficha", id)
	}
	return item, nil
}

// pathItemID é o id do item no caminho. De que ficha ele é, o comando confere.
func pathItemID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "item"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("o item %q não é um número", chi.URLParam(r, "item"))
	}
	return id, nil
}

// changeMoney recebe, gasta ou corrige o dinheiro.
//
// Os TRÊS modos existem porque são três gestos diferentes na mesa: "achamos 350
// no baú", "paguei 80 pela estalagem", e escrever o total — que é o gesto da
// forja (Tabela 3-1, p140) e o de consertar um erro de digitação.
func changeMoney(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	if signals.TibarValue == nil {
		return fmt.Errorf("informe um valor a partir de 0")
	}
	return s.commands.ChangeMoney(r.Context(), s.caller(r), row.ID, signals.TibarMode, *signals.TibarValue)
}
