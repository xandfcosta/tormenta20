package character

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/domain/sheet"
)

// OS GESTOS DO ITEM ESCOLHIDO são comandos da ficha. A regra do livro é da decisão (`chosen_item_decisions.go` e
// `item_choice_decisions.go`, no domínio); aqui mora só QUEM pede: o alcance da ficha, e o mestre no encanto.

// ImproveItem troca as melhorias e o material do item pelo pedido inteiro. Ver `sheet.Decision.ImproveItem`.
func (cmds Commands) ImproveItem(
	ctx context.Context, who app.Caller, characterID, itemID int64, improvements []string, material string,
) error {
	return cmds.decideOnSheet(ctx, who, characterID, "melhorar o item",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.ImproveItem(itemID, improvements, material)
		})
}

// EnchantItem troca os encantos do item pelo conjunto inteiro, e é o gesto do MESTRE da campanha da ficha: encanto
// não se compra, se acha ou se fabrica (p333), e quem entrega o saque é ele — na ficha de um jogador ou na dele.
// A ficha fora de campanha não tem mestre, e ninguém a encanta por aqui. Ver `sheet.Decision.EnchantItem`.
//
//	cmds.EnchantItem(ctx, mestre, ficha, espada, []string{"encanto-formidavel"}, nil)
func (cmds Commands) EnchantItem(
	ctx context.Context, who app.Caller, characterID, itemID int64, enchants []string, choices map[string]string,
) error {
	return cmds.decideOnSheet(ctx, who, characterID, "encantar o item",
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			master, err := masterOf(ctx, cmds.gestureTx.Queries(ctx), dto.CampaignID)
			if err != nil {
				return fmt.Errorf("conferir quem mestra a ficha %d: %w", characterID, err)
			}
			if master == 0 || master != who.ID {
				return fmt.Errorf("quem encanta é o mestre da mesa: encanto não se compra, se acha ou se fabrica (p333): %w",
					app.ErrForbidden)
			}
			return decision.EnchantItem(itemID, enchants, choices)
		})
}

// ToggleOversizedWeapon marca ou desmarca a arma de categoria de tamanho maior. Ver
// `sheet.Decision.ToggleOversizedWeapon`.
func (cmds Commands) ToggleOversizedWeapon(ctx context.Context, who app.Caller, characterID, itemID int64) error {
	return cmds.decideOnSheet(ctx, who, characterID, "marcar a categoria maior",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.ToggleOversizedWeapon(itemID)
		})
}

// ToggleItemMadeByOwner liga ou desliga a marca "feita por mim" do item. Ver `sheet.Decision.ToggleItemMadeByOwner`.
func (cmds Commands) ToggleItemMadeByOwner(ctx context.Context, who app.Caller, characterID, itemID int64) error {
	return cmds.decideOnSheet(ctx, who, characterID, "marcar o item como feito por quem o tem",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.ToggleItemMadeByOwner(itemID)
		})
}

// ChooseItemSchool escolhe a escola do tomo. Ver `sheet.Decision.ChooseItemSchool`.
func (cmds Commands) ChooseItemSchool(ctx context.Context, who app.Caller, characterID, itemID int64, school string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "escolher a escola do item",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.ChooseItemSchool(itemID, school)
		})
}

// ChooseItemGod escolhe o deus do símbolo. Ver `sheet.Decision.ChooseItemGod`.
func (cmds Commands) ChooseItemGod(ctx context.Context, who app.Caller, characterID, itemID int64, god string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "escolher o deus do item",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.ChooseItemGod(itemID, god)
		})
}

// ChooseItemPartner escolhe o tipo do animal comprado. Ver `sheet.Decision.ChooseItemPartner`.
func (cmds Commands) ChooseItemPartner(ctx context.Context, who app.Caller, characterID, itemID int64, kind string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "escolher o tipo de parceiro do item",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.ChooseItemPartner(itemID, kind)
		})
}

// ChooseImprovementSpell escolhe a magia que a melhoria pede. Ver `sheet.Decision.ChooseImprovementSpell`.
func (cmds Commands) ChooseImprovementSpell(
	ctx context.Context, who app.Caller, characterID, itemID int64, improvement, spell string,
) error {
	return cmds.decideOnSheet(ctx, who, characterID, "escolher a magia da melhoria",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.ChooseImprovementSpell(itemID, improvement, spell)
		})
}

// ChooseImprovementAbility escolhe a habilidade que a melhoria corta. Ver `sheet.Decision.ChooseImprovementAbility`.
func (cmds Commands) ChooseImprovementAbility(
	ctx context.Context, who app.Caller, characterID, itemID int64, improvement, power string,
) error {
	return cmds.decideOnSheet(ctx, who, characterID, "escolher a habilidade da melhoria",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.ChooseImprovementAbility(itemID, improvement, power)
		})
}
