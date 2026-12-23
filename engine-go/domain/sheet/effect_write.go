package sheet

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// OS GESTOS DOS EFEITOS ATIVOS decidem aqui o fato, lendo a ficha pela transação do gesto, e a mudança de linha
// dele é a única escrita das tabelas dos efeitos.

// EffectLine é o efeito que um gesto põe na ficha: de onde vem, o verbete, a duração e os modificadores na grafia
// da coluna.
type EffectLine struct {
	Source, CatalogID, Scope, Modifiers string
}

// ErrEffectAlreadyOpen é o `OpenEffect` de um efeito que a ficha já tem, com o mesmo verbete e a mesma duração.
var ErrEffectAlreadyOpen = errors.New("a ficha já tem este efeito com esta duração")

// ApplyEffect põe o efeito na ficha, ou reescreve a fonte e os modificadores do que ela já tem com o mesmo verbete
// e a mesma duração — a chave única da tabela: reentrar na mesma Fúria reescreve a poça dela, em vez de abrir
// outra.
//
//	sheet.ApplyEffect(ctx, q, id, sheet.EffectLine{Source: "power", CatalogID: spec.ID, Scope: "scene", Modifiers: m})
func ApplyEffect(ctx context.Context, q *sqlcgen.Queries, characterID int64, line EffectLine) (EffectDTO, error) {
	return applyEffect(ctx, q, characterID, line, true)
}

// OpenEffect põe o efeito só se a ficha ainda não o tem com esta duração, e recusa com `ErrEffectAlreadyOpen`: a
// porção do dia não se toma duas vezes.
func OpenEffect(ctx context.Context, q *sqlcgen.Queries, characterID int64, line EffectLine) (EffectDTO, error) {
	return applyEffect(ctx, q, characterID, line, false)
}

func applyEffect(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, line EffectLine, rewrite bool,
) (EffectDTO, error) {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return EffectDTO{}, err
	}
	applied, err := appliedEffect(state, line, rewrite)
	if err != nil {
		return EffectDTO{}, err
	}
	applied, err = completeEffect(ctx, characterID, applied)
	if err != nil {
		return EffectDTO{}, err
	}
	if err := recordCharacterFacts(ctx, q, state, applied); err != nil {
		return EffectDTO{}, err
	}
	row := applied.Effect
	return EffectDTO{
		ID: row.ID, Source: row.Source, CatalogID: row.CatalogID, Scope: row.Scope,
		Modifiers: StoredModifiersOf(row.Modifiers), CreatedAt: row.CreatedAt,
	}, nil
}

// ApplyEffect é o mesmo efeito sobre a decisão do comando, sem gravar. O efeito novo ganha um id da decisão, e a
// gravação (`RecordDecision`) o troca pelo da tabela, que só se cunha dentro da transação.
func (d *Decision) ApplyEffect(line EffectLine) error {
	applied, err := appliedEffect(d.sheet, line, true)
	if err != nil {
		return err
	}
	if applied.Effect.ID == 0 {
		applied.Effect.ID, applied.Effect.CreatedAt = d.newID(), dbvalue.NowISO()
	}
	return d.add(applied)
}

// appliedEffect é o fato de pôr o efeito na ficha refeita: o que já está com o mesmo verbete e a mesma duração
// se reescreve, guardando o id e a hora dele, ou recusa quando `rewrite` é falso.
func appliedEffect(state *CharacterState, line EffectLine, rewrite bool) (EffectApplied, error) {
	effects, err := state.ActiveEffects()
	if err != nil {
		return EffectApplied{}, err
	}
	row := EffectRow{Source: line.Source, CatalogID: line.CatalogID, Scope: line.Scope, Modifiers: line.Modifiers}
	if at := slices.IndexFunc(effects, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool {
		return e.Catalogid == line.CatalogID && e.Scope == line.Scope
	}); at >= 0 {
		if !rewrite {
			return EffectApplied{}, ErrEffectAlreadyOpen
		}
		row.ID, row.CreatedAt = effects[at].ID, effects[at].Createdat
	}
	return EffectApplied{Effect: row}, nil
}

// RecordEffect grava o efeito aplicado como o gesto o decidiu, e devolve a linha como ficou. A linha sem id é
// nova, e ganha o próximo id da tabela; sem createdAt, ganha a hora de agora.
func RecordEffect(ctx context.Context, q *sqlcgen.Queries, characterID int64, applied EffectApplied) (EffectRow, error) {
	applied, err := completeEffect(ctx, characterID, applied)
	if err != nil {
		return EffectRow{}, err
	}
	return applied.Effect, recordCharacterFactsWithoutReading(ctx, q, characterID, applied)
}

// completeEffect dá ao efeito novo o id e a hora que ele ainda não tem.
func completeEffect(ctx context.Context, characterID int64, applied EffectApplied) (EffectApplied, error) {
	if applied.Effect.ID == 0 {
		next, err := nextSheetID(ctx, "active_effects",
			fmt.Sprintf("abrir o efeito %s na ficha %d", applied.Effect.CatalogID, characterID))
		if err != nil {
			return applied, err
		}
		applied.Effect.ID = next
	}
	if applied.Effect.CreatedAt == "" {
		applied.Effect.CreatedAt = dbvalue.NowISO()
	}
	return applied, nil
}

// SetEffectCharges grava as cargas que a magia em vigor ainda tem. O efeito tem de estar nesta ficha.
func SetEffectCharges(ctx context.Context, q *sqlcgen.Queries, characterID, effectID, remaining int64) error {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return err
	}
	present, err := effectsOfThisSheet(ctx, q, state, []int64{effectID})
	if err != nil {
		return err
	}
	if len(present) == 0 {
		return fmt.Errorf("o efeito %d não está na ficha %d, e as cargas dele não se gravam por ela", effectID,
			characterID)
	}
	return recordCharacterFacts(ctx, q, state, EffectChargesSet{EffectID: effectID, Remaining: remaining})
}

// SetEffectCharges decide as cargas que a magia em vigor ainda tem, e recusa o efeito que a ficha não tem: o id
// vem do endereço, e as cargas de outra ficha não se gravam por esta.
//
//	err := d.SetEffectCharges(41, 2)
func (d *Decision) SetEffectCharges(effectID, remaining int64) error {
	effects, err := d.sheet.ActiveEffects()
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(effects, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool { return e.ID == effectID }) {
		return fmt.Errorf("o efeito %d não está na ficha %d, e as cargas dele não se gravam por ela", effectID, d.sheet.ID)
	}
	return d.add(EffectChargesSet{EffectID: effectID, Remaining: remaining})
}

// EndEffects tira os efeitos da ficha. A montaria chamada por um deles vai junto, e o desmontar vira fato antes.
// O efeito que já saiu não sai de novo, e o de outra ficha é recusado: a mudança de linha apaga pela chave do
// efeito, e o fato sairia na linha do tempo errada.
func EndEffects(ctx context.Context, q *sqlcgen.Queries, characterID int64, ids ...int64) error {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return err
	}
	return endEffects(ctx, q, state, ids)
}

func endEffects(ctx context.Context, q *sqlcgen.Queries, state *CharacterState, ids []int64) error {
	present, err := effectsOfThisSheet(ctx, q, state, ids)
	if err != nil || len(present) == 0 {
		return err
	}
	return endingEffects(ctx, q, state, present, EffectsEnded{IDs: present})
}

// effectsOfThisSheet devolve os ids que estão na ficha refeita, na ordem pedida, sem os que já saíram; o id de
// outra ficha é erro, com o id e a dona dele. Saber de QUEM é o efeito que não está aqui é a única leitura das
// tabelas: a dona dele é outra linha do tempo, que esta ficha refeita não tem como saber.
func effectsOfThisSheet(ctx context.Context, q *sqlcgen.Queries, state *CharacterState, ids []int64) ([]int64, error) {
	effects, err := state.ActiveEffects()
	if err != nil {
		return nil, err
	}
	var present []int64
	for _, effectID := range ids {
		if slices.ContainsFunc(effects, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool { return e.ID == effectID }) {
			present = append(present, effectID)
			continue
		}
		owner, err := q.GetActiveEffectMeta(ctx, effectID)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("ler o efeito %d: %w", effectID, err)
		}
		return nil, fmt.Errorf("o efeito %d é da ficha %d, e não da %d", effectID, owner.Characterid, state.ID)
	}
	return present, nil
}

// EndEffectsOf tira da ficha os efeitos do verbete, em qualquer duração.
func EndEffectsOf(ctx context.Context, q *sqlcgen.Queries, characterID int64, catalogID string) error {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return err
	}
	ids, err := effectIDsWhere(state, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool { return e.Catalogid == catalogID })
	if err != nil {
		return err
	}
	return endEffects(ctx, q, state, ids)
}

// EndEffectsOf é o mesmo fim sobre a decisão do comando: os efeitos dos verbetes saem, num fato só, sem gravar.
func (d *Decision) EndEffectsOf(catalogIDs ...string) error {
	ids, err := effectIDsWhere(d.sheet, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool {
		return slices.Contains(catalogIDs, e.Catalogid)
	})
	if err != nil {
		return err
	}
	return d.endEffects(ids)
}

// EndEffects tira da ficha os efeitos `ids`, e recusa o que ela não tem: o id vem do endereço, que se escreve à
// mão, e o efeito de outra ficha não sai por esta. O efeito já encerrado também é recusado, pela mesma frase —
// daqui não se distingue um do outro sem ler a tabela, e ler a tabela é o que a decisão não faz.
func (d *Decision) EndEffects(ids ...int64) error {
	effects, err := d.sheet.ActiveEffects()
	if err != nil {
		return err
	}
	for _, id := range ids {
		if !slices.ContainsFunc(effects, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool { return e.ID == id }) {
			return fmt.Errorf("o efeito %d não é desta ficha", id)
		}
	}
	return d.endEffects(ids)
}

// endEffects acrescenta o fim dos efeitos `ids`, que estão na ficha, com a montaria que um deles mantinha.
func (d *Decision) endEffects(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	facts, err := endingFacts(d.sheet, ids, EffectsEnded{IDs: ids})
	if err != nil {
		return err
	}
	return d.add(facts...)
}

// ExpireEffects tira da ficha os efeitos cuja duração acabou: a vez, a cena, o dia.
//
//	sheet.ExpireEffects(ctx, q, id, "scene", "day") // o descanso
func ExpireEffects(ctx context.Context, q *sqlcgen.Queries, characterID int64, scopes ...string) error {
	return decideAndRecord(ctx, q, characterID, func(d *Decision) error { return d.ExpireEffects(scopes...) })
}

// ExpireEffects é a mesma regra sobre a decisão do comando: os efeitos destas durações saem, num fato só, com a
// montaria que um deles mantinha, sem gravar.
//
//	err := decision.ExpireEffects("scene", "day") // o descanso
func (d *Decision) ExpireEffects(scopes ...string) error {
	ids, err := effectIDsWhere(d.sheet, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool {
		return slices.Contains(scopes, e.Scope)
	})
	if err != nil || len(ids) == 0 {
		return err
	}
	facts, err := endingFacts(d.sheet, ids, EffectsExpired{Scopes: scopes, IDs: ids})
	if err != nil {
		return err
	}
	return d.add(facts...)
}

func effectIDsWhere(state *CharacterState, keep func(sqlcgen.ListActiveEffectsByCharacterRow) bool) ([]int64, error) {
	effects, err := state.ActiveEffects()
	if err != nil {
		return nil, err
	}
	var ids []int64
	for _, e := range effects {
		if keep(e) {
			ids = append(ids, e.ID)
		}
	}
	return ids, nil
}

func endingEffects(ctx context.Context, q *sqlcgen.Queries, state *CharacterState, ids []int64, gone characterFact) error {
	facts, err := endingFacts(state, ids, gone)
	if err != nil {
		return err
	}
	return recordCharacterFacts(ctx, q, state, facts...)
}

// endingFacts são os fatos de tirar os efeitos `ids`: o fim deles e, se um deles mantinha a montaria chamada, a
// descida dela antes.
func endingFacts(state *CharacterState, ids []int64, gone characterFact) ([]characterFact, error) {
	riding, err := state.Riding()
	if err != nil {
		return nil, err
	}
	if len(riding) > 0 && riding[0].Presenceeffectid.Valid && slices.Contains(ids, riding[0].Presenceeffectid.Int64) {
		return []characterFact{Dismounted{}, gone}, nil
	}
	return []characterFact{gone}, nil
}
