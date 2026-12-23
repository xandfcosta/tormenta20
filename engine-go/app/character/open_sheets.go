package character

import (
	"context"
	"fmt"
	"slices"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/journal"
)

// OpenSheets são as FICHAS DO GESTO (ver GLOSSARY): uma decisão por ficha que um gesto da mesa muda, aberta na
// primeira pergunta, fora da transação, e gravada com as outras no commit dele. A decisão que se repete abre outras.
//
//	sheets := character.NewOpenSheets(gestureTx, catalogs, sheetChanged)
//	decision, err := sheets.Decision(ctx, 7)
//	err = decision.EndScene(catalogs)
//	err = gestureTx.Do(ctx, "encerrar a cena", sheets.Record)
type OpenSheets struct {
	gestureTx journal.GestureTx
	catalogs  *engine.Catalogs
	// sheetChanged avisa a ficha que mudou, depois do commit. Nil quando quem chama avisa.
	sheetChanged func(context.Context, int64)
	opened       map[int64]*sheet.Decision
}

func NewOpenSheets(
	gestureTx journal.GestureTx, catalogs *engine.Catalogs, sheetChanged func(context.Context, int64),
) *OpenSheets {
	return &OpenSheets{
		gestureTx: gestureTx, catalogs: catalogs, sheetChanged: sheetChanged, opened: map[int64]*sheet.Decision{},
	}
}

// Decision é a decisão aberta sobre a ficha, com o que os passos anteriores já decidiram nela.
func (o *OpenSheets) Decision(ctx context.Context, characterID int64) (*sheet.Decision, error) {
	if decision, found := o.opened[characterID]; found {
		return decision, nil
	}
	decision, _, err := sheet.DecideOnSheet(ctx, o.gestureTx.Queries(ctx), o.catalogs, characterID)
	if err != nil {
		return nil, fmt.Errorf("abrir a ficha %d: %w", characterID, err)
	}
	o.opened[characterID] = decision
	return decision, nil
}

// Sheet é a decisão e o agregado da ficha como ela está no gesto. O agregado se remonta a cada pergunta, porque o
// efeito que o passo anterior derrubou pode mudar o máximo de PV e de PM.
func (o *OpenSheets) Sheet(ctx context.Context, characterID int64) (*sheet.Decision, sheet.CharacterDTO, error) {
	decision, err := o.Decision(ctx, characterID)
	if err != nil {
		return nil, sheet.CharacterDTO{}, err
	}
	dto, err := decision.Sheet()
	return decision, dto, err
}

// Record grava as fichas que mudaram, dentro da transação do gesto, e avisa cada uma. Em ordem de id, para o erro ser
// sempre o da mesma ficha.
func (o *OpenSheets) Record(ctx context.Context) error {
	ids := make([]int64, 0, len(o.opened))
	for id := range o.opened {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		decision := o.opened[id]
		if !decision.Changes() {
			continue
		}
		if err := sheet.RecordDecision(ctx, o.gestureTx.Queries(ctx), decision); err != nil {
			return fmt.Errorf("gravar a ficha %d: %w", id, err)
		}
		if o.sheetChanged != nil {
			o.sheetChanged(ctx, id)
		}
	}
	return nil
}
