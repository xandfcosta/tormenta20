package table

import (
	"context"
	"log"

	"t20engine/domain/board"
	"t20engine/domain/library"
	"t20engine/domain/live"
	"t20engine/serve/web/routes"
	"t20engine/serve/web/ui"
)

// A CARA DE UMA PEÇA: a imagem escolhida para ela, a da ficha do personagem, a silhueta de quem tem o nome dela ou, sem
// nenhuma, o monograma. O mapa, o rascunho, a Tela da mesa e a faixa de turnos perguntam aqui, para a mesma criatura não ter
// duas caras.

// pieceFace é o endereço da imagem, vazio com o monograma. Glyph diz que ela é uma silhueta branca, que se desenha sobre a cor
// da peça em vez de cobri-la.
type pieceFace struct {
	Address string
	Glyph   bool
	// OtherSide é a silhueta do que abre e fecha, vista do outro lado, e nil em quem não abre; Open diz de que lado ela está.
	OtherSide *library.Entry
	Open      bool
}

// pieceImageWidth é a versão da imagem da conta que a peça mostra: a de uma criatura Colossal, com a mesa ampliada.
const pieceImageWidth = 1024

// pieceFaces responde pela cara de cada peça de uma sessão.
type pieceFaces struct {
	asset func(file string) string
	// ofCharacter é o endereço da imagem de cada personagem que tem uma.
	ofCharacter map[int64]string
	// characterOf é o personagem de cada linha da fila que tem um: a peça posta pela linha pode não trazer o id dele.
	characterOf map[string]int64
}

// pieceFacesOf lê as imagens dos personagens da fila. A leitura que falha deixa os monogramas em vez de derrubar a Mesa.
func (s Scene) pieceFacesOf(ctx context.Context, st *live.SessionRuntimeState) pieceFaces {
	faces := pieceFaces{asset: s.deps.Asset, characterOf: map[string]int64{}}
	var ids []int64
	for _, entry := range st.Initiative {
		if entry.CharacterID != nil {
			ids = append(ids, *entry.CharacterID)
			faces.characterOf[entry.ID] = *entry.CharacterID
		}
	}
	if len(ids) == 0 {
		return faces
	}
	rows, err := s.deps.GestureTx().Queries(ctx).ListPicturesByCharacters(ctx, ids)
	if err != nil {
		log.Printf("mesa: ler as imagens dos personagens falhou (%v)", err)
		return faces
	}
	faces.ofCharacter = make(map[int64]string, len(rows))
	for _, row := range rows {
		faces.ofCharacter[row.Characterid] = routes.Picture(row.Pictureid)
	}
	return faces
}

func (f pieceFaces) ofToken(token boardToken) pieceFace {
	character, seated := f.characterOf[token.EntryID]
	if token.CharacterID != nil {
		character, seated = *token.CharacterID, true
	}
	if seated {
		return pieceFace{Address: f.ofCharacter[character]}
	}
	return f.ofCreature(token.Label, token.Chosen)
}

// ofCreature é a cara de quem não é personagem: a imagem escolhida, ou a silhueta de quem se chama `label`.
func (f pieceFaces) ofCreature(label string, chosen *board.TokenImage) pieceFace {
	if chosen != nil && chosen.PictureID != "" {
		return pieceFace{Address: routes.PictureVersion(chosen.PictureID, pieceImageWidth)}
	}
	silhouette := silhouetteOf(label, chosen)
	if silhouette == nil {
		return pieceFace{}
	}
	other := silhouette.OtherSide()
	return pieceFace{Address: f.asset(silhouette.File()), Glyph: true, OtherSide: other, Open: other != nil && silhouette.OpensInto == ""}
}

// silhouetteOf é a silhueta escolhida para a peça, ou a de quem tem o nome dela; nil quando nenhuma serve.
func silhouetteOf(label string, chosen *board.TokenImage) *library.Entry {
	if chosen != nil {
		if entry := library.Find(chosen.SilhouetteID); entry != nil {
			return entry
		}
	}
	species, _ := live.Species(label)
	return library.Named(species)
}

// showOn põe a cara em cada peça do tabuleiro e no fantasma da que anda.
func (f pieceFaces) showOn(v *BoardView) {
	for i := range v.Tokens {
		v.Tokens[i].Face = f.ofToken(v.Tokens[i])
	}
	if v.Ghost != nil {
		v.Ghost.Face = f.ofToken(*v.Ghost)
	}
}

// showOnStrip põe na faixa de turnos a mesma cara da peça no mapa. Quem não está no mapa de quem olha ganha a do nome.
func (f pieceFaces) showOnStrip(strip []turnAhead, st *live.SessionRuntimeState, tokens []boardToken) {
	faces := make(map[string]pieceFace, len(st.Initiative))
	for _, entry := range st.Initiative {
		faces[entry.ID] = f.ofToken(boardToken{EntryID: entry.ID, Label: entry.Label})
	}
	for _, token := range tokens {
		if token.EntryID != "" {
			faces[token.EntryID] = token.Face
		}
	}
	for i := range strip {
		strip[i].Face = faces[strip[i].EntryID]
	}
}

// stripFace é a cara na moldura da faixa.
func (p turnAhead) stripFace() ui.CharacterFace {
	return ui.CharacterFace{Initials: p.Piece.Monogram, Picture: p.Face.Address, Glyph: p.Face.Glyph}
}
