package campaign

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"t20engine/app"
	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// O PODER QUE A REGRA EMPRESTAVA SAI DA FICHA quando ela deixa de emprestar (decisão do dono). Só esse: o
// poder de outro deus que a ficha já guardava fica, porque não foi a regra que o deu. Por isso o gesto da regra
// fotografa o que cada ficha podia escolher ANTES da mudança, dentro da mesma transação, e compara com o
// depois.

// grantedOffers são, por ficha da mesa, os poderes concedidos que ela escolhe hoje sob o próprio deus.
func (rb Rulebook) grantedOffers(ctx context.Context, campaignID int64) (map[int64][]string, error) {
	q := rb.gestureTx.Queries(ctx)
	members, err := q.ListMembers(ctx, campaignID)
	if err != nil {
		return nil, fmt.Errorf("ler a mesa %d: %w", campaignID, err)
	}
	out := map[int64][]string{}
	for _, member := range members {
		row, err := q.GetCharacter(ctx, member.Characterid)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("ler a ficha %d da mesa %d: %w", member.Characterid, campaignID, err)
		}
		dto, err := sheet.Load(ctx, q, rb.catalogs(), row)
		if err != nil {
			return nil, fmt.Errorf("carregar a ficha %d da mesa %d: %w", member.Characterid, campaignID, err)
		}
		if dto.God != nil && *dto.God != "" {
			out[member.Characterid] = sheet.GrantedPowerIDs(dto, *dto.God)
		}
	}
	return out, nil
}

// settleTableSheets faz as fichas da mesa acompanharem a regra que mudou: tira o que cada uma podia escolher
// antes e não pode mais, e carimba todas. Devolve as carimbadas.
func (rb Rulebook) settleTableSheets(
	ctx context.Context, who app.Caller, campaignID int64, before map[int64][]string,
) ([]int64, error) {
	after, err := rb.grantedOffers(ctx, campaignID)
	if err != nil {
		return nil, err
	}
	lost := map[int64][]string{}
	for characterID, offered := range before {
		gone := slices.DeleteFunc(slices.Clone(offered), func(power string) bool { return slices.Contains(after[characterID], power) })
		if len(gone) > 0 {
			lost[characterID] = gone
		}
	}
	if err := rb.dropGrantedPowers(ctx, who, campaignID, lost); err != nil {
		return nil, fmt.Errorf("tirar os poderes que a regra deixou de emprestar na mesa %d: %w", campaignID, err)
	}
	return rb.stampTableSheets(ctx, campaignID)
}

// stampTableSheets carimba as fichas da mesa e diz quais são. A regra muda a conta delas sem tocar na
// linha, e o carimbo é a versão que a mesa compara para reler a ficha aberta.
func (rb Rulebook) stampTableSheets(ctx context.Context, campaignID int64) ([]int64, error) {
	members, err := rb.gestureTx.Queries(ctx).ListMembers(ctx, campaignID)
	if err != nil {
		return nil, fmt.Errorf("ler a mesa %d: %w", campaignID, err)
	}
	stamp := dbvalue.NowISO()
	stamped := make([]int64, 0, len(members))
	for _, member := range members {
		if err := rb.gestureTx.Queries(ctx).TouchCharacter(ctx, sqlcgen.TouchCharacterParams{UpdatedAt: stamp, ID: member.Characterid}); err != nil {
			return stamped, fmt.Errorf("carimbar a ficha %d: %w", member.Characterid, err)
		}
		stamped = append(stamped, member.Characterid)
	}
	return stamped, nil
}

// dropGrantedPowers tira das fichas da mesa os poderes concedidos que uma regra deixou de emprestar,
// depois de conferir o dono da mesa e o assento de cada ficha.
func (rb Rulebook) dropGrantedPowers(ctx context.Context, who app.Caller, campaignID int64, lost map[int64][]string) error {
	if _, err := rb.access.OwnedCampaign(ctx, who, campaignID); err != nil {
		return err
	}
	for characterID, powers := range lost {
		if err := rb.characterSitsAt(ctx, campaignID, characterID); err != nil {
			return err
		}
		held, err := rb.gestureTx.Queries(ctx).ListCharacterGrantedPowers(ctx, characterID)
		if err != nil {
			return fmt.Errorf("ler os poderes concedidos da ficha %d: %w", characterID, err)
		}
		kept := slices.DeleteFunc(slices.Clone(held), func(power string) bool { return slices.Contains(powers, power) })
		if len(kept) == len(held) {
			continue
		}
		if err := sheet.SaveTableChoices(ctx, rb.gestureTx.Queries(ctx), characterID, sheet.TableChoices{GrantedPowers: &kept}); err != nil {
			return fmt.Errorf("tirar os poderes %v da ficha %d: %w", powers, characterID, err)
		}
	}
	return nil
}
