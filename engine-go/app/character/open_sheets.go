package character

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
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
	// sheetChanged avisa a ficha que mudou, depois do commit. Sem outro aviso: quem abre as fichas não avisa por fora.
	sheetChanged func(context.Context, int64)
	opened       map[int64]*OpenedSheet
	// touched são as fichas que o gesto manda redesenhar mesmo sem decidir nada sobre elas.
	touched map[int64]bool
}

func NewOpenSheets(
	gestureTx journal.GestureTx, catalogs *engine.Catalogs, sheetChanged func(context.Context, int64),
) *OpenSheets {
	return &OpenSheets{
		gestureTx: gestureTx, catalogs: catalogs, sheetChanged: sheetChanged,
		opened: map[int64]*OpenedSheet{}, touched: map[int64]bool{},
	}
}

// Decision é a decisão aberta sobre a ficha, com o que os passos anteriores já decidiram nela.
func (o *OpenSheets) Decision(ctx context.Context, characterID int64) (*sheet.Decision, error) {
	if decision, found := o.opened[characterID]; found {
		return decision.Decision, nil
	}
	opened, _, err := DecideOnSheet(ctx, o.gestureTx.Queries(ctx), o.catalogs, characterID)
	if err != nil {
		return nil, fmt.Errorf("abrir a ficha %d: %w", characterID, err)
	}
	o.opened[characterID] = opened
	return opened.Decision, nil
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

// IsGone diz que a ficha foi apagada: ela não tem mais linha do tempo de onde se refazer.
func (o *OpenSheets) IsGone(ctx context.Context, characterID int64) (bool, error) {
	_, err := o.Decision(ctx, characterID)
	if errors.Is(err, journal.ErrNoTimeline) {
		return true, nil
	}
	return false, err
}

// Touch carimba e avisa a ficha na gravação, mesmo que o gesto não decida nada sobre ela: quem a tem aberta a repede
// quando o carimbo muda.
func (o *OpenSheets) Touch(characterID int64) { o.touched[characterID] = true }

// Record grava as fichas que mudaram, dentro da transação do gesto, e avisa cada uma. Em ordem de id, para o erro ser
// sempre o da mesma ficha.
func (o *OpenSheets) Record(ctx context.Context) error {
	ids := slices.Collect(maps.Keys(o.opened))
	for id := range o.touched {
		if _, found := o.opened[id]; !found {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	for _, id := range ids {
		changed, err := o.recordOne(ctx, id)
		if err != nil {
			return fmt.Errorf("gravar a ficha %d: %w", id, err)
		}
		if changed {
			o.sheetChanged(ctx, id)
		}
		if opened := o.opened[id]; opened != nil {
			if err := tellTheAllies(ctx, o.gestureTx.Queries(ctx), opened, o.sheetChanged); err != nil {
				return err
			}
		}
	}
	return nil
}

// recordOne grava uma ficha e diz se ela mudou. O fato já leva o carimbo; a que só foi marcada o ganha aqui.
func (o *OpenSheets) recordOne(ctx context.Context, characterID int64) (bool, error) {
	q := o.gestureTx.Queries(ctx)
	if opened := o.opened[characterID]; opened != nil && opened.Changes() {
		return true, RecordDecision(ctx, q, opened)
	}
	if !o.touched[characterID] {
		return false, nil
	}
	return true, q.TouchCharacter(ctx, sqlcgen.TouchCharacterParams{UpdatedAt: dbvalue.NowISO(), ID: characterID})
}
