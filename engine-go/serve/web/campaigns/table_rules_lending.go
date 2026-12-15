package campaigns

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"t20engine/app"
	"t20engine/domain/sheet"
)

// O PODER QUE A REGRA EMPRESTAVA SAI DA FICHA quando ela deixa de emprestar (decisão do dono). Só esse:
// o poder de outro deus que a ficha já guardava fica, porque não foi a regra que o deu. Por isso a cena
// fotografa o que cada ficha podia escolher ANTES do gesto, e compara com o depois.

// grantedOffers são, por ficha da mesa, os poderes concedidos que ela escolhe hoje sob o próprio deus.
func (s Scene) grantedOffers(ctx context.Context, campaignID int64) (map[int64][]string, error) {
	members, err := s.deps.GestureTx().Queries(ctx).ListMembers(ctx, campaignID)
	if err != nil {
		return nil, err
	}
	out := map[int64][]string{}
	for _, member := range members {
		row, err := s.deps.GestureTx().Queries(ctx).GetCharacter(ctx, member.Characterid)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		dto, err := sheet.Load(ctx, s.deps.GestureTx().Queries(ctx), s.deps.Catalogs(), row)
		if err != nil {
			return nil, err
		}
		if dto.God != nil && *dto.God != "" {
			out[member.Characterid] = sheet.GrantedPowerIDs(dto, *dto.God)
		}
	}
	return out, nil
}

// dropWhatIsNoLongerLent tira o que a ficha podia escolher antes e não pode mais. Roda dentro do gesto da
// regra, e a falha o desfaz inteiro: a regra mudada com o poder ainda na ficha deixaria a ficha mostrando
// um poder de outro deus.
func (s Scene) dropWhatIsNoLongerLent(ctx context.Context, who app.Caller, campaignID int64, before map[int64][]string) error {
	after, err := s.grantedOffers(ctx, campaignID)
	if err != nil {
		return fmt.Errorf("ler as fichas da mesa %d depois da regra: %w", campaignID, err)
	}
	lost := map[int64][]string{}
	for characterID, offered := range before {
		gone := slices.DeleteFunc(slices.Clone(offered), func(power string) bool { return slices.Contains(after[characterID], power) })
		if len(gone) > 0 {
			lost[characterID] = gone
		}
	}
	if len(lost) == 0 {
		return nil
	}
	if err := s.life.DropGrantedPowers(ctx, who, campaignID, lost); err != nil {
		return fmt.Errorf("tirar os poderes que a regra deixou de emprestar na mesa %d: %w", campaignID, err)
	}
	return nil
}

// grantedOffersOfTheOwner fotografa o antes, só para o dono da mesa: quem não é dono é recusado pelo
// próprio gesto logo depois, e não deve custar a leitura de todas as fichas.
func (s Scene) grantedOffersOfTheOwner(ctx context.Context, who app.Caller, campaignID int64) (map[int64][]string, error) {
	if _, err := s.access.OwnedCampaign(ctx, who, campaignID); err != nil {
		return nil, nil
	}
	return s.grantedOffers(ctx, campaignID)
}
