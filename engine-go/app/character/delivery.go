package character

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// A ENTREGA: o mestre põe um item do LIVRO na mochila de um personagem, com as melhorias da mesa que
// cabem nele e que aquele personagem pode usar. É a porta do item que muda a ficha — o caseiro do
// jogador não muda nada — e é a única do item que só o mestre entrega (`book.Item.MasterOnly`).
//
// A recusa é DAQUI e não do diálogo: o pedido se monta à mão, e quem confere que a melhoria é desta
// mesa, deste personagem e cabe neste item é o servidor. QUEM pede também: o dono alcança a própria ficha, e a
// entrega é só do mestre da campanha dela.

// Delivery é o que o mestre entrega: QUAL item do livro, o nome na ficha (vazio é o do livro) e as
// melhorias da mesa.
type Delivery struct {
	CatalogID    string
	Name         string
	Improvements []string
}

// DeliveryRefusal é o pedido que a regra recusa: a frase vai para o diálogo do mestre. O erro que não é
// dela — o banco — não é recusa, e a cena o trata como falha.
type DeliveryRefusal struct{ Reason string }

func (r DeliveryRefusal) Error() string { return r.Reason }

func refuseDelivery(format string, args ...any) error {
	return DeliveryRefusal{Reason: fmt.Sprintf(format, args...)}
}

// DeliverItem põe o item na mochila, GUARDADO — quem o empunha ou veste é o jogador —, e devolve o
// nome com que ele entrou.
//
//	name, err := cmds.DeliverItem(ctx, who, 7, character.Delivery{CatalogID: "espada-longa", Name: "Espada do Barão"})
func (cmds Commands) DeliverItem(ctx context.Context, who app.Caller, characterID int64, d Delivery) (string, error) {
	if strings.TrimSpace(d.CatalogID) == "" {
		return "", refuseDelivery("escolha o item do livro que vai para a mochila")
	}
	catalog := book.ItemByID(d.CatalogID)
	if catalog == nil {
		return "", refuseDelivery("o item %q não existe no livro", d.CatalogID)
	}
	name := strings.TrimSpace(d.Name)
	if name == "" {
		name = catalog.Name
	}
	if letters := len([]rune(name)); letters > sheet.MaxItemNameLength {
		return "", refuseDelivery("o nome tem %d letras, e o máximo são %d", letters, sheet.MaxItemNameLength)
	}
	// O espólio do livro sem nome nem melhoria é a mesma linha que o jogador poria, e soma na que já
	// existe como a dele soma; o renomeado ou melhorado é uma peça só.
	plain := name == catalog.Name && len(d.Improvements) == 0 && catalog.StacksInTheBag()
	err := cmds.decideOnSheet(ctx, who, characterID, "entregar "+name, func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
		masters, err := mastersCampaign(ctx, cmds.gestureTx.Queries(ctx), who, dto.CampaignID)
		if err != nil {
			return fmt.Errorf("conferir quem mestra a ficha %d: %w", characterID, err)
		}
		if !masters {
			return fmt.Errorf("quem entrega é o mestre da mesa: %w", app.ErrForbidden)
		}
		if err := cmds.deliveryImprovementsFit(ctx, characterID, *catalog, d.Improvements); err != nil {
			return err
		}
		_, err = decision.PutItem(sheet.ItemRow{
			CatalogID: &catalog.ID, Name: name, Quantity: 1, Slots: catalog.Slots,
			Improvements: append([]string{}, d.Improvements...),
		}, plain)
		return err
	})
	var full sheet.StackPastCeiling
	if errors.As(err, &full) {
		return "", refuseDelivery("%s", full)
	}
	return name, err
}

// DeliveryImprovements são as melhorias da mesa que o diálogo da entrega oferece para este item: as que
// cabem nele e que este personagem pode usar. É a mesma pergunta que a recusa faz.
func (reads Reads) DeliveryImprovements(ctx context.Context, characterID int64, catalogID string) ([]engine.TableImprovement, error) {
	catalog := book.ItemByID(catalogID)
	offered := []engine.TableImprovement{}
	if catalog == nil || !catalog.TakesImprovements() {
		return offered, nil
	}
	world, err := characterRuleset(ctx, reads.gestureTx.Queries(ctx), reads.catalogs, characterID)
	if err != nil {
		return nil, err
	}
	for _, improvement := range world.TableImprovements() {
		if book.TableImprovementOffered(improvement, characterID, *catalog) {
			offered = append(offered, improvement)
		}
	}
	return offered, nil
}

// deliveryImprovementsFit é a recusa das melhorias. Na entrega entram só as da MESA: as do livro o
// jogador aplica pela ficha, e a entrega existe para o que o livro não tem.
func (cmds Commands) deliveryImprovementsFit(ctx context.Context, characterID int64, catalog book.Item, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	if !catalog.TakesImprovements() {
		return refuseDelivery("%s não recebe melhoria", catalog.Name)
	}
	if twice := book.RepeatedImprovement(ids); twice != "" {
		return refuseDelivery("a melhoria %q veio duas vezes, e cada uma entra uma vez no item", twice)
	}
	world, err := characterRuleset(ctx, cmds.gestureTx.Queries(ctx), cmds.catalogs, characterID)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if !strings.HasPrefix(id, engine.TableImprovementPrefix) {
			return refuseDelivery("%q é melhoria do livro: na entrega entram só as melhorias da mesa, e as do livro o jogador aplica pela ficha", id)
		}
		if err := book.TableImprovementOfferProblem(world.TableImprovements(), id, characterID, catalog); err != nil {
			return refuseDelivery("%s", err)
		}
	}
	builtIn, material := book.BuiltInOverlays(&catalog)
	if err := book.FitsImprovementCount(len(ids)+len(builtIn), material != ""); err != nil {
		return refuseDelivery("%s", err)
	}
	if err := book.ImprovementSetProblem(ids, builtIn, material != ""); err != nil {
		return refuseDelivery("%s", err)
	}
	return nil
}

// characterRuleset é o livro com as emendas da mesa do personagem: é nele que moram as melhorias da mesa.
func characterRuleset(
	ctx context.Context, q *sqlcgen.Queries, catalogs *engine.Catalogs, characterID int64,
) (*engine.Ruleset, error) {
	row, err := q.GetCharacter(ctx, characterID)
	if err != nil {
		return nil, fmt.Errorf("ler o personagem %d: %w", characterID, err)
	}
	return RulesetFor(ctx, q, catalogs, nullableID(row.CampaignId))
}
