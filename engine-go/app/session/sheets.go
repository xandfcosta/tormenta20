package session

import (
	"context"

	"t20engine/app/character"
	"t20engine/domain/sheet"
)

// AS FICHAS QUE A SESSÃO ALCANÇA. O PV do rastreador É o PV da ficha: a linha do personagem é a fonte, e não um
// número no estado da sessão, porque com duas fontes a mesma tela mostra dois PV e a pancada da mesa pula os
// temporários que a da ficha drena.

// openSheets abre as fichas de um gesto, vazias: cada uma se refaz na primeira pergunta sobre ela. A decisão que se
// repete abre outras.
func (st *Store) openSheets() *character.OpenSheets {
	return character.NewOpenSheets(st.gestureTx, st.catalogs(), st.sheetChanged)
}

// poolsOf são os poços de cada personagem pedido, para desenhar a fila. Em lote porque roda a cada desenho da Mesa; a
// ficha apagada não aparece no mapa.
func (st *Store) poolsOf(ctx context.Context, characterIDs []int64) (map[int64]sheet.Pools, error) {
	return character.PoolsForCharacters(ctx, st.gestureTx.Queries(ctx), st.catalogs(), characterIDs)
}

// conditionsOf são as condições ligadas na ficha gravada.
func (st *Store) conditionsOf(ctx context.Context, characterID int64) ([]string, error) {
	return st.gestureTx.Queries(ctx).ListCharacterActiveConditions(ctx, characterID)
}
