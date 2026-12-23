// Package rest são os gestos do painel de RECUPERAÇÃO, e os dois não fazem a
// mesma coisa.
//
// O glossário já brigou com essa confusão e ganhou (ALE-233): **`rest` é o
// PAINEL**, e dentro dele mora UMA ação de descanso — o **descanso de dia**, que
// é a palavra do livro (T20 p106) e devolve PV e PM. A outra, **expirar efeitos
// de cena**, não devolve ponto nenhum: ela encerra a duração "cena". Os nomes
// daqui seguem essa divisão, e nenhum chama a primeira de descanso.
//
// # A REGRA não está aqui
//
// O que a cena, o dia e a noite fazem com a ficha são passos da decisão dela
// (`domain/sheet/rest_decisions.go`). O que este pacote faz é autorizar,
// escolher as fichas, gravá-las num commit e espelhar os vitais na fila.
package rest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"t20engine/app"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// Access é a porta de entrada de UM personagem: o dono passa, o mestre de uma
// campanha dele passa, o administrador passa, e mais ninguém.
//
// O admin entra pela mesma porta do dono e do mestre: uma mesa que ele
// administra inclui as fichas que estão nela (ALE-120).
type Access struct {
	gestureTx journal.GestureTx
}

func NewAccess(gestureTx journal.GestureTx) Access { return Access{gestureTx: gestureTx} }

// Character carrega a ficha e cobra a trava.
func (a Access) Character(ctx context.Context, who app.Caller, id int64) (sqlcgen.Character, error) {
	row, err := a.gestureTx.Queries(ctx).GetCharacter(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return row, fmt.Errorf("o personagem %d não existe: %w", id, app.ErrNotFound)
	}
	if err != nil {
		return row, fmt.Errorf("carregar o personagem %d: %w", id, err)
	}
	if row.Ownerid == who.ID || who.IsAdmin {
		return row, nil
	}
	gm, err := a.gestureTx.Queries(ctx).IsCampaignGmForCharacter(ctx, sqlcgen.IsCampaignGmForCharacterParams{
		Characterid: id, Ownerid: who.ID,
	})
	if err != nil {
		return row, fmt.Errorf("conferir se %d mestra o personagem %d: %w", who.ID, id, err)
	}
	if !gm {
		return row, fmt.Errorf("o personagem %d é de outra pessoa: %w", id, app.ErrForbidden)
	}
	return row, nil
}
