package table

import (
	"context"
	"fmt"
	"log"

	"t20engine/domain/board"
	"t20engine/domain/engine"
	"t20engine/domain/library"
	"t20engine/domain/live"
	"t20engine/serve/web/routes"
	"t20engine/serve/web/ui"
)

// A CARA DE UMA PEÇA: a imagem escolhida para ela, a da ficha do personagem, a imagem pronta de quem tem o nome dela ou, sem
// nenhuma, o monograma. O mapa, o rascunho, a Tela da mesa e a faixa de turnos perguntam aqui, para a mesma criatura não ter
// duas caras.

// pieceFace é o endereço da imagem, vazio com o monograma. Pose é como a imagem pronta se desenha, e vazia nas enviadas.
type pieceFace struct {
	Address string
	Pose    library.Pose
	// OtherSide é a imagem do que abre e fecha, vista do outro lado, e nil em quem não abre; Open diz de que lado ela está.
	OtherSide *library.Entry
	Open      bool
	// Doll é quanto do espaço dela a imagem sem borda tem de altura, e zero na peça com borda.
	Doll float64
}

// stands é a cara em pé, na posição `height` da faixa do tamanho.
func (f pieceFace) stands(size string, height float64) pieceFace {
	f.Doll = engine.DollScale(size, height)
	return f
}

// pieceImageWidth é a versão da imagem da conta que a peça mostra: a de uma criatura Colossal, com a mesa ampliada.
const pieceImageWidth = 1024

// pieceFaces responde pela cara de cada peça de uma sessão.
type pieceFaces struct {
	asset func(file string) string
	// ofCharacter é o endereço da imagem de cada personagem que tem uma.
	ofCharacter map[int64]characterFace
	// dolls são as imagens do mestre que ficam em pé, com a altura de cada uma.
	dolls map[string]float64
	// characterOf é o personagem de cada linha da fila que tem um: a peça posta pela linha pode não trazer o id dele.
	characterOf map[string]int64
}

// characterFace é a imagem que a peça de um personagem mostra, e a altura quando ela é um boneco.
type characterFace struct {
	address string
	height  *float64
}

// pieceFacesOf lê as imagens dos personagens da fila e os bonecos do mestre. A leitura que falha deixa os monogramas em vez de derrubar a Mesa.
func (s Scene) pieceFacesOf(ctx context.Context, campaignID int64, st *live.SessionRuntimeState) pieceFaces {
	faces := s.creatureFaces(ctx, campaignID)
	faces.characterOf = map[string]int64{}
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
	q := s.deps.GestureTx().Queries(ctx)
	onSheets, err := q.ListPicturesByCharacters(ctx, ids)
	if err != nil {
		log.Printf("mesa: ler as imagens dos personagens falhou (%v)", err)
		return faces
	}
	onPieces, err := q.ListPiecePicturesByCharacters(ctx, ids)
	if err != nil {
		log.Printf("mesa: ler as imagens das peças dos personagens falhou (%v)", err)
	}
	faces.ofCharacter = make(map[int64]characterFace, len(onSheets)+len(onPieces))
	for _, row := range onSheets {
		faces.ofCharacter[row.Characterid] = characterFace{address: routes.Picture(row.Pictureid)}
	}
	// A imagem só da peça vence a da ficha.
	for _, row := range onPieces {
		face := characterFace{address: routes.Picture(row.Pictureid)}
		if row.Height.Valid {
			face.height = &row.Height.Float64
		}
		faces.ofCharacter[row.Characterid] = face
	}
	return faces
}

// creatureFaces são as caras de um mapa sem personagem nenhum, que é o do rascunho. A leitura que falha devolve as bordas em vez de
// derrubar a tela.
func (s Scene) creatureFaces(ctx context.Context, campaignID int64) pieceFaces {
	dolls, err := s.accountReads.DollsOfCampaign(ctx, campaignID)
	if err != nil {
		log.Printf("mesa: ler os bonecos do mestre falhou (%v)", err)
	}
	return pieceFaces{asset: s.deps.Asset, dolls: dolls}
}

func (f pieceFaces) ofToken(token boardToken) pieceFace {
	character, seated := f.characterOf[token.EntryID]
	if token.CharacterID != nil {
		character, seated = *token.CharacterID, true
	}
	if seated {
		shown := f.ofCharacter[character]
		face := pieceFace{Address: shown.address}
		if shown.height != nil {
			return face.stands(token.SizeName, *shown.height)
		}
		return face
	}
	return f.ofCreature(token)
}

// ofCreature é a cara de quem não é personagem: a imagem escolhida, ou a pronta do nome dela.
func (f pieceFaces) ofCreature(token boardToken) pieceFace {
	chosen := token.Chosen
	if chosen != nil && chosen.PictureID != "" {
		face := pieceFace{Address: routes.PictureVersion(chosen.PictureID, pieceImageWidth)}
		if height, standing := f.dolls[chosen.PictureID]; standing {
			return face.stands(token.SizeName, height)
		}
		return face
	}
	ready := readyPictureOf(token.Label, chosen)
	if ready == nil {
		return pieceFace{}
	}
	other := ready.OtherSide()
	face := pieceFace{Address: f.asset(ready.File()), Pose: ready.Pose, OtherSide: other, Open: other != nil && ready.OpensInto == ""}
	switch ready.Pose {
	case library.Standing:
		return face.stands(token.SizeName, ready.Height)
	case library.Loose:
		face.Doll = 1
	}
	return face
}

// readyPictureOf é a imagem pronta escolhida para a peça, ou a de quem tem o nome dela; nil quando nenhuma serve.
func readyPictureOf(label string, chosen *board.TokenImage) *library.Entry {
	if chosen != nil {
		if entry := library.Find(chosen.ReadyID); entry != nil {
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

// stripFace é a cara na moldura da faixa. De quem tem corpo ela mostra a cabeça e o tronco.
func (p turnAhead) stripFace() ui.CharacterFace {
	standing := p.Face.Doll > 0 && p.Face.Pose != library.Loose
	return ui.CharacterFace{
		Initials: p.Piece.Monogram, Picture: p.Face.Address,
		Glyph: p.Face.Pose == library.Glyph, Doll: standing || p.Face.Pose == library.Bordered,
	}
}

// dollStyle é a altura do boneco para a folha, vazia na peça com borda.
func dollStyle(face pieceFace) string {
	if face.Doll == 0 {
		return ""
	}
	return fmt.Sprintf("--doll:%.3f;", face.Doll)
}
