package character

import (
	"context"
	"fmt"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// AS ESCRITAS DA MOCHILA. Aqui mora a regra do livro — o que cabe em qual item, o que soma na
// pilha —, e a escrita é o fato que os decisores do `domain/sheet/item_write.go` gravam.

// AddCatalogItem põe na mochila um item do Capítulo 3.
//
// O NOME e os ESPAÇOS saem do catálogo e não de quem chama, e isso é a regra e
// não zelo: são dado transcrito do livro, e deixar o navegador mandá-los abriria
// a porta para uma "Espada longa" de 0 espaços. Quem chama diz QUAL item, e
// mais nada: cada gesto põe um, e a quantidade maior é do Editar do item.
//
// O item que só o mestre entrega (`book.Item.MasterOnly`) não entra por aqui, e a recusa é deste caso de
// uso e não do diálogo, que já não o mostra: o pedido se monta à mão. A porta dele é o `DeliverItem`.
func (p Plays) AddCatalogItem(ctx context.Context, characterID int64, catalogID string) error {
	catalog := book.ItemByID(catalogID)
	if catalog == nil {
		return fmt.Errorf("o item %q não existe no livro", catalogID)
	}
	if catalog.MasterOnly() {
		return fmt.Errorf("%s só entra na mochila pela entrega do mestre, na sessão (p333, p346)", catalog.Name)
	}
	return p.inTx(ctx, "pôr "+catalog.Name+" na mochila", func(ctx context.Context, q *sqlcgen.Queries) error {
		if catalog.StacksInTheBag() {
			summed, err := addOneToPlainLine(ctx, q, characterID, *catalog)
			if err != nil || summed {
				return err
			}
		}
		if _, err := sheet.AddItem(ctx, q, characterID, sheet.ItemRow{
			CatalogID: &catalog.ID, Name: catalog.Name, Quantity: 1, Slots: catalog.Slots,
		}); err != nil {
			return fmt.Errorf("pôr %q na mochila de %d: %w", catalog.Name, characterID, err)
		}
		return nil
	})
}

// stackPastCeiling é a pilha que passaria do teto: é recusa de regra, e não falha, e quem a mostra como
// frase precisa distingui-la do erro do banco.
type stackPastCeiling struct {
	name  string
	total int64
}

func (e stackPastCeiling) Error() string {
	return fmt.Sprintf("%s somaria %d, e o máximo são %d", e.name, e.total, sheet.MaxItemQuantity)
}

// addOneToPlainLine soma um na primeira linha que ainda é só este item do livro, e diz
// se achou uma. Linha no corpo, melhorada ou editada não recebe a soma: a peça
// nova ganharia o lugar, as melhorias ou o nome da outra.
func addOneToPlainLine(ctx context.Context, q *sqlcgen.Queries, characterID int64, catalog book.Item) (bool, error) {
	lines, err := q.ListItemsByCharacter(ctx, characterID)
	if err != nil {
		return false, fmt.Errorf("ler a mochila de %d: %w", characterID, err)
	}
	for _, line := range lines {
		plain := !line.Equipped.Valid && !line.Material.Valid && line.Improvements == "[]"
		sameEntry := line.Catalogid.String == catalog.ID && line.Name == catalog.Name && line.Slots == catalog.Slots
		if !plain || !sameEntry {
			continue
		}
		total := line.Quantity + 1
		if total > sheet.MaxItemQuantity {
			return false, stackPastCeiling{name: catalog.Name, total: total}
		}
		if err := sheet.SetItemQuantity(ctx, q, line.ID, total); err != nil {
			return false, fmt.Errorf("somar %q na linha %d: %w", catalog.Name, line.ID, err)
		}
		return true, nil
	}
	return false, nil
}

// AddCustomItem cria o item que o livro não tem — a lembrança de um NPC, a
// chave de um cofre. Ele nunca soma: dois itens caseiros são diferentes,
// mesmo com o mesmo nome.
func (p Plays) AddCustomItem(
	ctx context.Context, characterID int64, name string, amount int64, spaces float64,
) error {
	if _, err := sheet.AddItem(ctx, p.gestureTx.Queries(ctx), characterID, sheet.ItemRow{
		Name: name, Quantity: amount, Slots: spaces,
	}); err != nil {
		return fmt.Errorf("criar %q na mochila de %d: %w", name, characterID, err)
	}
	return nil
}

// RemoveItem tira o item da ficha.
//
// A POSSE não é conferida aqui, e é a mesma decisão do resto do `Plays`: quem
// chama já leu a linha e sabe de quem ela é. Ver o `doc.go`.
func (p Plays) RemoveItem(ctx context.Context, itemID int64) error {
	if err := sheet.RemoveItem(ctx, p.gestureTx.Queries(ctx), itemID); err != nil {
		return fmt.Errorf("tirar o item %d da ficha: %w", itemID, err)
	}
	return nil
}

// FollowMaximumChange liga as condições que o PV pede depois de um gesto que moveu o
// máximo. Ver `sheet.FollowMaximumChange`.
func (p Plays) FollowMaximumChange(ctx context.Context, dto, projected sheet.CharacterDTO) error {
	return sheet.FollowMaximumChange(ctx, p.gestureTx.Queries(ctx), dto, projected)
}

// SaveCustomItem grava nome, quantidade e espaços de um item da mochila.
//
// `spaces` é `float64` porque a coluna `slots` é REAL: a carga do livro conta
// de meio em meio (uma adaga ocupa 1, um bálsamo 0,5, p141).
func (p Plays) SaveCustomItem(
	ctx context.Context, itemID int64, name string, amount int64, spaces float64,
) error {
	if err := sheet.EditItem(ctx, p.gestureTx.Queries(ctx), itemID, name, amount, spaces); err != nil {
		return fmt.Errorf("gravar o item %d (%q): %w", itemID, name, err)
	}
	return nil
}

// SaveEquipped põe o item num lugar do corpo, e o VAZIO o tira da mão.
//
// O lugar atravessa como `string` e não como `sql.NullString`: o que é NULL na
// coluna é detalhe do banco, e os três lugares do livro — `vested`, `wielded`,
// `wielded2` — nunca são a string vazia, então "" só pode querer dizer uma
// coisa. Enquanto isto morava no adaptador, a porta da cena pedia um
// `sql.NullString` — um tipo do `database/sql` viajando por uma fronteira que
// existe justamente para o banco não atravessar.
func (p Plays) SaveEquipped(ctx context.Context, itemID int64, place string) error {
	if err := sheet.EquipItem(ctx, p.gestureTx.Queries(ctx), itemID, place); err != nil {
		return fmt.Errorf("gravar o lugar %q do item %d: %w", place, itemID, err)
	}
	return nil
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
