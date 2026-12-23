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
	// campaign é o que a ficha lê da campanha, para remontar o agregado da cópia (`Sheet`). A decisão aberta sem
	// ele — a dos gravadores antigos, que não recebem o catálogo — não remonta.
	campaign *sheetCampaign
	// minted é quantos ids da decisão ela já deu (`newID`).
	minted int64
	// recorded são os ids que a gravação cunhou, pelo id da decisão que cada um trocou (`RecordedID`).
	recorded map[int64]int64
}

// DecideOn abre a decisão sobre a ficha refeita `state`, que fica como foi refeita até a gravação.
func DecideOn(state *CharacterState) *Decision {
	working := &CharacterState{ID: state.ID, RowState: state.Clone(), Seen: state.Seen}
	return &Decision{decidedOn: state, sheet: working}
}

// DecideOnSheet refaz a ficha `characterID` e abre a decisão sobre ela, com o agregado montado. Fora de uma
// transação, tudo se lê pelo pool de leitura.
//
//	decision, dto, err := sheet.DecideOnSheet(ctx, gestureTx.Queries(ctx), catalogs, characterID)
func DecideOnSheet(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, characterID int64,
) (*Decision, CharacterDTO, error) {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return nil, CharacterDTO{}, err
	}
	rows, err := state.sheetRows()
	if err != nil {
		return nil, CharacterDTO{}, err
	}
	campaign, err := campaignOfTheSheet(ctx, q, cat, rows.Character)
	if err != nil {
		return nil, CharacterDTO{}, err
	}
	dto, err := assembledWith(rows, campaign)
	if err != nil {
		return nil, CharacterDTO{}, err
	}
	decision := DecideOn(state)
	decision.campaign = &campaign
	return decision, dto, nil
}

// Sheet é o agregado da ficha como ela fica com o que a decisão já decidiu, para o passo seguinte decidir sobre ele.
func (d *Decision) Sheet() (CharacterDTO, error) {
	if d.campaign == nil {
		return CharacterDTO{}, fmt.Errorf("a decisão sobre a ficha %d foi aberta sem a campanha, e não remonta o "+
			"agregado: abra-a pelo `DecideOnSheet`", d.decidedOn.ID)
	}
	rows, err := d.sheet.sheetRows()
	if err != nil {
		return CharacterDTO{}, err
	}
	return assembledWith(rows, *d.campaign)
}

// Changes diz se a decisão tem o que gravar: a que não decidiu nada não muda a ficha, e quem avisa as telas abertas
// não tem o que avisar.
func (d *Decision) Changes() bool { return len(d.facts) > 0 }

// newID é o id da decisão para a linha nova que ela cria; a gravação o troca pelo da tabela (`withMintedIDs`).
func (d *Decision) newID() int64 {
	d.minted++
	return decisionIDBase + d.minted - 1
}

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
// refeita, recusa com `journal.ErrTimelineMoved` sem gravar nada, e o comando decide de novo. A linha nova ganha
// aqui o id de verdade, que só se cunha dentro da transação.
//
//	err := gestureTx.Do(ctx, "gravar o atributo", func(ctx context.Context) error {
//		return sheet.RecordDecision(ctx, gestureTx.Queries(ctx), decision)
//	})
func RecordDecision(ctx context.Context, q *sqlcgen.Queries, d *Decision) error {
	if len(d.facts) == 0 {
		return nil
	}
	facts, recorded, err := withMintedIDs(ctx, d.decidedOn.ID, d.facts)
	if err != nil {
		return err
	}
	if err := recordCharacterFacts(ctx, q, d.decidedOn, facts...); err != nil {
		return err
	}
	d.recorded = recorded
	return nil
}

// RecordedID é o id que a gravação deu à linha que a decisão criou com o id da decisão `id`: o comando que cria
// devolve o id (ADR 0016), e o da decisão não vale fora dela. Antes da gravação, ou com um id que não é da
// decisão, devolve o próprio `id`.
//
//	learned, _ := decision.LearnSpell("bola-de-fogo")
//	// … a gravação …
//	spellID := decision.RecordedID(learned)
func (d *Decision) RecordedID(id int64) int64 {
	if real, found := d.recorded[id]; found {
		return real
	}
	return id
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
