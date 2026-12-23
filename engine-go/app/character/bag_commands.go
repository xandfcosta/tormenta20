package character

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/domain/sheet"
)

// OS GESTOS DA MOCHILA, como comandos da ficha: o dinheiro, o item que entra, o que se edita, o que sai, o que se
// veste ou empunha, o que se usa e a dose que se carrega. A regra de cada um é do `domain/sheet` (`bag_decisions.go`
// e `bag_consume.go`); aqui mora quem pede e a gravação.

// ChangeMoney recebe, gasta ou corrige o dinheiro da ficha. `mode` é o do `sheet.BalanceAfterMoneyGesture`.
//
//	err := cmds.ChangeMoney(ctx, who, 7, "gastar", 12.5)
func (cmds Commands) ChangeMoney(ctx context.Context, who app.Caller, characterID int64, mode string, value float64) error {
	return cmds.decideOnSheet(ctx, who, characterID, "mexer no dinheiro",
		func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.ChangeMoney(mode, value) })
}

// AddCatalogItem põe na mochila um item do livro, e devolve o id da linha: a nova, ou a pilha em que ele somou.
//
//	itemID, err := cmds.AddCatalogItem(ctx, who, 7, "espada-longa")
func (cmds Commands) AddCatalogItem(ctx context.Context, who app.Caller, characterID int64, catalogID string) (int64, error) {
	return cmds.createOnSheet(ctx, who, characterID, "pôr o item na mochila",
		func(d *sheet.Decision, _ *sheet.CharacterDTO) (int64, error) { return d.AddCatalogItem(catalogID) })
}

// AddCustomItem cria na mochila o item que o livro não tem, e devolve o id da linha.
//
//	itemID, err := cmds.AddCustomItem(ctx, who, 7, "Chave do cofre", 1, 0.5)
func (cmds Commands) AddCustomItem(
	ctx context.Context, who app.Caller, characterID int64, name string, amount int64, spaces float64,
) (int64, error) {
	return cmds.createOnSheet(ctx, who, characterID, "criar o item",
		func(d *sheet.Decision, _ *sheet.CharacterDTO) (int64, error) {
			return d.AddCustomItem(name, amount, spaces)
		})
}

// EditItem grava nome, quantidade e espaços de um item da mochila.
func (cmds Commands) EditItem(
	ctx context.Context, who app.Caller, characterID, itemID int64, name string, amount int64, spaces float64,
) error {
	return cmds.decideOnSheet(ctx, who, characterID, "editar o item",
		func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.EditItem(itemID, name, amount, spaces) })
}

// RemoveItem tira o item da ficha, com o que pende dele.
func (cmds Commands) RemoveItem(ctx context.Context, who app.Caller, characterID, itemID int64) error {
	return cmds.decideOnSheet(ctx, who, characterID, "tirar o item",
		func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.RemoveItem(itemID) })
}

// EquipItem põe o item num lugar do corpo ou na pata, e o vazio o guarda na mochila.
//
//	err := cmds.EquipItem(ctx, who, 7, 40, "wielded")
func (cmds Commands) EquipItem(ctx context.Context, who app.Caller, characterID, itemID int64, place string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "equipar o item",
		func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.EquipItem(itemID, place) })
}

// UseItem gasta uma unidade do consumível. `hpRolled` e `mpRolled` são o dado que a mesa rolou, e o nil é a média;
// a segunda porção do dia recusa com `sheet.ErrDailyPortion`.
func (cmds Commands) UseItem(
	ctx context.Context, who app.Caller, characterID, itemID int64, hpRolled, mpRolled *int64,
) error {
	return cmds.decideOnSheet(ctx, who, characterID, "usar o item",
		func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.UseItem(itemID, hpRolled, mpRolled) })
}

// LoadDose carrega o preparado `doseItemID` na Injeção alquímica da arma `weaponItemID`, as duas da ficha.
//
// QUEM TEM UM ATAQUE NA MESA não carrega: RPG é jogo de turno, e quem propôs um ataque não faz outra coisa até ele
// acabar (decisão do dono). Sem isso, a dose devolvida por um cancelamento acharia a arma recarregada, e ela
// ficaria com mais do que cabe.
func (cmds Commands) LoadDose(ctx context.Context, who app.Caller, characterID, doseItemID, weaponItemID int64) error {
	return cmds.decideOnSheet(ctx, who, characterID, "carregar a dose",
		func(d *sheet.Decision, dto *sheet.CharacterDTO) error {
			attacking, err := cmds.turn.CharacterHasAttackInProgress(ctx, characterID)
			if err != nil {
				return err
			}
			if attacking {
				return fmt.Errorf("%s tem um ataque na mesa: carregue depois de ele acabar", dto.Name)
			}
			return d.LoadDose(doseItemID, weaponItemID)
		})
}
