package table

import (
	"context"
	"log"

	"t20engine/domain/live"
	"t20engine/serve/web/routes"
)

// piecePictures é o endereço da imagem de cada personagem da fila, pelo id da LINHA; quem não tem imagem não está nele.
//
// O mapa e a faixa de turnos o consultam só para o que já desenham: a peça escondida saiu do quadro do jogador antes
// (`BoardForRole`), e o quadro dele não a mostra pela imagem. A leitura que falha deixa os
// monogramas em vez de derrubar a Mesa.
func (s Scene) piecePictures(ctx context.Context, st *live.SessionRuntimeState) map[string]string {
	var ids []int64
	for _, entry := range st.Initiative {
		if entry.CharacterID != nil {
			ids = append(ids, *entry.CharacterID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := s.deps.GestureTx().Queries(ctx).ListPicturesByCharacters(ctx, ids)
	if err != nil {
		log.Printf("mesa: ler as imagens dos personagens falhou (%v)", err)
		return nil
	}
	ofCharacter := make(map[int64]string, len(rows))
	for _, row := range rows {
		ofCharacter[row.Characterid] = routes.Picture(row.Pictureid)
	}
	pictures := make(map[string]string, len(rows))
	for _, entry := range st.Initiative {
		if entry.CharacterID != nil && ofCharacter[*entry.CharacterID] != "" {
			pictures[entry.ID] = ofCharacter[*entry.CharacterID]
		}
	}
	return pictures
}

// showPictures põe a imagem de cada personagem na peça dele.
func (v *BoardView) showPictures(pictures map[string]string) {
	for i := range v.Tokens {
		v.Tokens[i].Picture = pictures[v.Tokens[i].EntryID]
	}
	if v.Ghost != nil {
		v.Ghost.Picture = pictures[v.Ghost.EntryID]
	}
}
