package sheet

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"t20engine/infra/db"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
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
	effects, err := q.ListActiveEffectsByCharacter(ctx, characterID)
	if err != nil {
		return EffectDTO{}, fmt.Errorf("ler os efeitos da ficha %d: %w", characterID, err)
	}
	row := EffectRow{Source: line.Source, CatalogID: line.CatalogID, Scope: line.Scope, Modifiers: line.Modifiers}
	if at := slices.IndexFunc(effects, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool {
		return e.Catalogid == line.CatalogID && e.Scope == line.Scope
	}); at >= 0 {
		if !rewrite {
			return EffectDTO{}, ErrEffectAlreadyOpen
		}
		row.ID, row.CreatedAt = effects[at].ID, effects[at].Createdat
	}
	row, err = RecordEffect(ctx, q, characterID, EffectApplied{Effect: row})
	if err != nil {
		return EffectDTO{}, err
	}
	return EffectDTO{
		ID: row.ID, Source: row.Source, CatalogID: row.CatalogID, Scope: row.Scope,
		Modifiers: StoredModifiersOf(row.Modifiers), CreatedAt: row.CreatedAt,
	}, nil
}

// RecordEffect grava o efeito aplicado como o gesto o decidiu, e devolve a linha como ficou. A linha sem id é
// nova, e ganha o próximo id da tabela; sem createdAt, ganha a hora de agora.
func RecordEffect(ctx context.Context, q *sqlcgen.Queries, characterID int64, applied EffectApplied) (EffectRow, error) {
	if applied.Effect.ID == 0 {
		conn, open := journal.OpenTx(ctx)
		if !open {
			return EffectRow{}, fmt.Errorf("abrir o efeito %s na ficha %d pede um gesto aberto", applied.Effect.CatalogID,
				characterID)
		}
		next, err := db.NextID(ctx, conn, "active_effects")
		if err != nil {
			return EffectRow{}, err
		}
		applied.Effect.ID = next
	}
	if applied.Effect.CreatedAt == "" {
		applied.Effect.CreatedAt = dbvalue.NowISO()
	}
	return applied.Effect, recordCharacterFacts(ctx, q, characterID, applied)
}

// SetEffectCharges grava as cargas que a magia em vigor ainda tem. O efeito tem de estar nesta ficha.
func SetEffectCharges(ctx context.Context, q *sqlcgen.Queries, characterID, effectID, remaining int64) error {
	present, err := effectsOfThisSheet(ctx, q, characterID, []int64{effectID})
	if err != nil {
		return err
	}
	if len(present) == 0 {
		return fmt.Errorf("o efeito %d não está na ficha %d, e as cargas dele não se gravam por ela", effectID,
			characterID)
	}
	return recordCharacterFacts(ctx, q, characterID, EffectChargesSet{EffectID: effectID, Remaining: remaining})
}

// EndEffects tira os efeitos da ficha. A montaria chamada por um deles vai junto, e o desmontar vira fato antes.
// O efeito que já saiu não sai de novo, e o de outra ficha é recusado: a mudança de linha apaga pela chave do
// efeito, e o fato sairia na linha do tempo errada.
func EndEffects(ctx context.Context, q *sqlcgen.Queries, characterID int64, ids ...int64) error {
	present, err := effectsOfThisSheet(ctx, q, characterID, ids)
	if err != nil || len(present) == 0 {
		return err
	}
	return endingEffects(ctx, q, characterID, present, EffectsEnded{IDs: present})
}

// effectsOfThisSheet devolve os ids que estão na ficha, na ordem pedida, sem os que já saíram; o id de outra
// ficha é erro, com o id e a dona dele.
func effectsOfThisSheet(ctx context.Context, q *sqlcgen.Queries, characterID int64, ids []int64) ([]int64, error) {
	var present []int64
	for _, effectID := range ids {
		owner, err := q.GetActiveEffectMeta(ctx, effectID)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("ler o efeito %d: %w", effectID, err)
		}
		if owner.Characterid != characterID {
			return nil, fmt.Errorf("o efeito %d é da ficha %d, e não da %d", effectID, owner.Characterid, characterID)
		}
		present = append(present, effectID)
	}
	return present, nil
}

// EndEffectsOf tira da ficha os efeitos do verbete, em qualquer duração.
func EndEffectsOf(ctx context.Context, q *sqlcgen.Queries, characterID int64, catalogID string) error {
	ids, err := effectIDsWhere(ctx, q, characterID, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool {
		return e.Catalogid == catalogID
	})
	if err != nil {
		return err
	}
	return EndEffects(ctx, q, characterID, ids...)
}

// ExpireEffects tira da ficha os efeitos cuja duração acabou: a vez, a cena, o dia.
//
//	sheet.ExpireEffects(ctx, q, id, "scene", "day") // o descanso
func ExpireEffects(ctx context.Context, q *sqlcgen.Queries, characterID int64, scopes ...string) error {
	ids, err := effectIDsWhere(ctx, q, characterID, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool {
		return slices.Contains(scopes, e.Scope)
	})
	if err != nil || len(ids) == 0 {
		return err
	}
	return endingEffects(ctx, q, characterID, ids, EffectsExpired{Scopes: scopes, IDs: ids})
}

func effectIDsWhere(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, keep func(sqlcgen.ListActiveEffectsByCharacterRow) bool,
) ([]int64, error) {
	effects, err := q.ListActiveEffectsByCharacter(ctx, characterID)
	if err != nil {
		return nil, fmt.Errorf("ler os efeitos da ficha %d: %w", characterID, err)
	}
	var ids []int64
	for _, e := range effects {
		if keep(e) {
			ids = append(ids, e.ID)
		}
	}
	return ids, nil
}

func endingEffects(ctx context.Context, q *sqlcgen.Queries, characterID int64, ids []int64, gone characterFact) error {
	presences, err := q.GetCharacterMountPresence(ctx, characterID)
	if err != nil {
		return fmt.Errorf("ler a montaria da ficha %d: %w", characterID, err)
	}
	facts := []characterFact{gone}
	if len(presences) > 0 && slices.Contains(ids, presences[0].Int64) {
		facts = []characterFact{Dismounted{}, gone}
	}
	return recordCharacterFacts(ctx, q, characterID, facts...)
}

// Mount põe o personagem no parceiro; `presence` é o efeito que mantém a montaria chamada, nil na que está
// sempre lá.
func Mount(ctx context.Context, q *sqlcgen.Queries, characterID int64, partner string, presence *int64) error {
	return recordCharacterFacts(ctx, q, characterID, Mounted{Partner: partner, PresenceEffectID: presence})
}

// Dismount põe o personagem a pé. A pé, não há o que desfazer, e não há fato.
func Dismount(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	mounts, err := q.GetCharacterMount(ctx, characterID)
	if err != nil {
		return fmt.Errorf("ler a montaria da ficha %d: %w", characterID, err)
	}
	if len(mounts) == 0 {
		return nil
	}
	return recordCharacterFacts(ctx, q, characterID, Dismounted{})
}
