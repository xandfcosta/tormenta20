package character

import (
	"context"
	"fmt"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// AS ESCRITAS DO ITEM ESCOLHIDO que ainda passam pela borda da rota: a melhoria, o encanto, a categoria maior.
// Os gestos da mochila já são comandos (`bag_commands.go`).

// FollowMaximumChange liga as condições que o PV pede depois de um gesto que moveu o
// máximo. Ver `sheet.FollowMaximumChange`.
func (p Plays) FollowMaximumChange(ctx context.Context, dto, projected sheet.CharacterDTO) error {
	return sheet.FollowMaximumChange(ctx, p.gestureTx.Queries(ctx), dto, projected)
}

// SaveItemOverlays grava a melhoria e o material escolhidos.
//
// A cena manda a LISTA e o nome do material, e o vazio é sem material. A escolha da
// melhoria que saiu, e as doses quando sai a Injeção Alquímica, vão no fato.
func (p Plays) SaveItemOverlays(
	ctx context.Context, itemID int64, improvements []string, material string,
) error {
	return p.inTx(ctx, "gravar as melhorias", func(ctx context.Context, q *sqlcgen.Queries) error {
		if err := sheet.ImproveItem(ctx, q, itemID, improvements, material); err != nil {
			return fmt.Errorf("gravar as melhorias do item %d: %w", itemID, err)
		}
		return nil
	})
}

// EnchantItem grava os encantos de UMA arma, e é a porta do MESTRE.
//
// Ela é separada do `SaveItemOverlays` porque quem chama é outra pessoa: a
// melhoria e o material o jogador escolhe na mochila dele; o encanto vem do
// mestre, que é quem entrega o saque (p333 — encanto não se compra, se acha ou
// se fabrica). Juntá-las num método só daria à cena do jogador um parâmetro que
// ela nunca pode preencher, e é assim que uma fronteira vira convenção.
//
// A REGRA É CONFERIDA AQUI e não na tela do mestre, pela razão de sempre:
// filtro de tela não recusa nada. `enchants` vazio limpa a arma. `choices` é a
// escolha que o encanto pede, por encanto: o tipo de criatura da Anticriatura
// (p335).
//
// @example plays.EnchantItem(ctx, itemID, []string{"encanto-formidavel"}, nil)
func (p Plays) EnchantItem(ctx context.Context, itemID int64, enchants []string, choices map[string]string) error {
	row, err := p.gestureTx.Queries(ctx).GetItem(ctx, itemID)
	if err != nil {
		return fmt.Errorf("ler o item %d para encantar: %w", itemID, err)
	}
	// Item CUSTOM não tem verbete — e o `FitsItemEnchants` recusa pelo nil, com
	// a frase do livro.
	var catalog *book.Item
	if row.Catalogid.Valid {
		catalog = book.ItemByID(row.Catalogid.String)
	}
	if err := book.FitsItemEnchants(catalog, enchants); err != nil {
		return err
	}
	if err := book.FitsEnchantChoices(enchants, choices); err != nil {
		return err
	}
	// GRAVAR É TROCAR O CONJUNTO: quem chama manda o conjunto inteiro, como manda
	// a lista de melhorias, e o fato leva o conjunto — um diff aqui não teria o
	// que ganhar sobre um conjunto de no máximo três (p334).
	return p.inTx(ctx, fmt.Sprintf("encantar o item %d", itemID), func(ctx context.Context, q *sqlcgen.Queries) error {
		return sheet.EnchantItem(ctx, q, itemID, enchants, choices)
	})
}

// ToggleOversizedWeapon marca ou desmarca a arma como feita para uma categoria de
// tamanho maior, e ajusta o espaço a mais que ela ocupa (p106, "mínimo meio espaço").
//
// Ela recebe o ITEM e não o estado desejado, como o `ToggleMemorized`: quem sabe o que
// está lá é o servidor, e é ele que inverte.
func (p Plays) ToggleOversizedWeapon(ctx context.Context, itemID int64) error {
	return p.inTx(ctx, fmt.Sprintf("marcar a arma %d", itemID), func(ctx context.Context, q *sqlcgen.Queries) error {
		row, err := q.GetItem(ctx, itemID)
		if err != nil {
			return err
		}
		var catalog *book.Item
		if row.Catalogid.Valid {
			catalog = book.ItemByID(row.Catalogid.String)
		}
		if catalog == nil || catalog.Weapon == nil {
			return fmt.Errorf("%s não é uma arma do livro, e só arma tem categoria de tamanho", row.Name)
		}
		return sheet.ToggleOversizedItem(ctx, q, itemID)
	})
}
