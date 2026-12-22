package sheetui

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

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

// useItem gasta uma unidade do consumível. Ver `character.Commands.UseItem`. Os números rolados vêm por sinal
// porque quem rola é a MESA, e o campo vazio é a média.
func useItem(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	itemID, err := pathItemID(r)
	if err != nil {
		return err
	}
	return s.commands.UseItem(r.Context(), s.caller(r), row.ID, itemID, signals.ItemHPRoll, signals.ItemMPRoll)
}

// applyOverlays troca as melhorias e o material do item pelo pedido do diálogo. A regra de quem cabe em quem é
// do `character.Commands.ImproveItem`: o filtro do diálogo é UX, e quem postar na mão passa por cima dele.
//
// O ENCANTO NÃO PASSA POR AQUI: quem encanta é o MESTRE, pelo gesto próprio (`enchantsTheItem`). Este gesto não
// lê o `ItemEnchants`, então um pedido de melhorias montado à mão com encantos não grava nenhum.
func applyOverlays(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	itemID, err := pathItemID(r)
	if err != nil {
		return err
	}
	return s.commands.ImproveItem(r.Context(), s.caller(r), row.ID, itemID, signals.ItemImprovements, signals.ItemMaterial)
}

// toggleOversizedWeapon liga ou desliga a marca de arma de categoria maior. Ver
// `character.Commands.ToggleOversizedWeapon`.
func toggleOversizedWeapon(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	itemID, err := pathItemID(r)
	if err != nil {
		return err
	}
	return s.commands.ToggleOversizedWeapon(r.Context(), s.caller(r), row.ID, itemID)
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
