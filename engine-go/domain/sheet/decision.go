package sheet

import (
	"context"
	"fmt"

	"t20engine/domain/engine"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// A DECISÃO DO COMANDO DA FICHA: a ficha refeita sobre a qual ele decide, e os fatos que ele tira dela, sem gravar
// nada. A regra do domínio decide sobre a `Decision` e acrescenta fatos; quem grava é o comando, de uma vez, no fim
// (`RecordDecision`), e é isso que deixa o comando refazer, validar e decidir ANTES de abrir a transação, que só
// grava (ADR 0014). A gravação confere que a ficha não andou desde a decisão (ADR 0015).
//
// Os passos de uma decisão decidem sobre o que os anteriores já decidiram: a regra que derruba o PV a zero e a que
// liga a Inconsciente olham a mesma ficha, com o dano já aplicado. Por isso a decisão guarda uma CÓPIA da ficha, que
// segue cada fato acrescentado, e deixa a ficha refeita como foi refeita, para a gravação conferir a posição dela.
//
// Por que não gravar a cada passo, como os gravadores antigos: gravar é abrir a transação, e a transação aberta no
// primeiro passo seguraria a trava de escrita pelo tempo de todas as decisões seguintes.

// Decision é a decisão de um comando sobre uma ficha refeita: a ficha, os fatos decididos e a cópia que os segue.
type Decision struct {
	decidedOn *CharacterState
	sheet     *CharacterState
	facts     []characterFact
}

// DecideOn abre a decisão sobre a ficha refeita `state`, que fica como foi refeita até a gravação.
//
//	state, dto, err := sheet.Rebuilt(ctx, q, catalogs, characterID)
//	decision := sheet.DecideOn(state)
func DecideOn(state *CharacterState) *Decision {
	working := &CharacterState{ID: state.ID, RowState: state.Clone(), Seen: state.Seen}
	return &Decision{decidedOn: state, sheet: working}
}

// CharacterID é a ficha sobre a qual a decisão decide.
func (d *Decision) CharacterID() int64 { return d.decidedOn.ID }

// add acrescenta os fatos decididos, e a cópia da ficha os segue para o próximo passo decidir sobre ela.
func (d *Decision) add(facts ...characterFact) error {
	now := dbvalue.NowISO()
	for _, fact := range facts {
		if err := ApplyCharacterFact(d.sheet, fact, now); err != nil {
			return fmt.Errorf("decidir sobre a ficha %d: %w", d.decidedOn.ID, err)
		}
	}
	d.facts = append(d.facts, facts...)
	return nil
}

// RecordDecision grava os fatos da decisão, numa transação aberta pelo comando. Se a ficha andou desde que ela foi
// refeita, recusa com `journal.ErrTimelineMoved` sem gravar nada, e o comando decide de novo. O efeito novo ganha
// aqui o id, que só se cunha dentro da transação.
//
//	err := gestureTx.Do(ctx, "gravar o atributo", func(ctx context.Context) error {
//		return sheet.RecordDecision(ctx, gestureTx.Queries(ctx), decision)
//	})
func RecordDecision(ctx context.Context, q *sqlcgen.Queries, d *Decision) error {
	if len(d.facts) == 0 {
		return nil
	}
	if err := d.completeNewEffects(ctx); err != nil {
		return err
	}
	return recordCharacterFacts(ctx, q, d.decidedOn, d.facts...)
}

// completeNewEffects cunha os ids dos efeitos novos, em sequência: o `NextID` lê o maior id da tabela, e dois efeitos
// novos na mesma decisão receberiam o mesmo.
func (d *Decision) completeNewEffects(ctx context.Context) error {
	var next int64
	for i, fact := range d.facts {
		applied, isEffect := fact.(EffectApplied)
		if !isEffect || applied.Effect.ID != 0 {
			continue
		}
		if next == 0 {
			minted, err := nextSheetID(ctx, "active_effects",
				fmt.Sprintf("abrir o efeito %s na ficha %d", applied.Effect.CatalogID, d.decidedOn.ID))
			if err != nil {
				return err
			}
			next = minted
		}
		applied.Effect.ID = next
		next++
		completed, err := completeEffect(ctx, d.decidedOn.ID, applied)
		if err != nil {
			return err
		}
		d.facts[i] = completed
	}
	return nil
}

// decideAndRecord é o gravador que decide e grava no mesmo passo, dentro da transação de quem o chama: a forma dos
// gravadores de antes da decisão, que os comandos que ainda abrem a transação na rota usam. A regra é a mesma da
// `Decision`, e mora uma vez só.
func decideAndRecord(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, decide func(*Decision) error,
) error {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return err
	}
	decision := DecideOn(state)
	if err := decide(decision); err != nil {
		return err
	}
	return RecordDecision(ctx, q, decision)
}

// Rebuilt é a ficha refeita da linha do tempo e o agregado montado dela, para o comando decidir antes de abrir a
// transação: fora de uma, as duas leituras vão pelo pool de leitura.
//
//	state, dto, err := sheet.Rebuilt(ctx, gestureTx.Queries(ctx), catalogs, characterID)
func Rebuilt(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, characterID int64,
) (*CharacterState, CharacterDTO, error) {
	return rebuiltSheetOf(ctx, q, cat, characterID)
}
