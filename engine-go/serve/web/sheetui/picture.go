package sheetui

import (
	"fmt"
	"net/http"

	"t20engine/domain/engine"
	"t20engine/domain/picture"
	"t20engine/infra/db/sqlcgen"
	"t20engine/serve/web/ds"
	"t20engine/serve/web/routes"
)

// A IMAGEM DO PERSONAGEM: quem a recorta é o navegador (`lib/picture-crop.ts`), que manda só o quadrado reduzido num
// sinal. A foto inteira da câmera, com o lugar onde foi tirada nos metadados, não sai do aparelho.

// pictureDialogID é o diálogo de trocar a imagem.
const pictureDialogID = "sheet-picture"

// maxPictureRequest é o teto do corpo do pedido: a imagem no teto, em base64, com os outros sinais da ficha.
const maxPictureRequest = 2 * picture.MaxCharacterBytes

func setsPicture(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	content, err := picture.Decode(signals.PictureData)
	if err != nil {
		return err
	}
	return s.commands.SetPicture(r.Context(), s.caller(r), row.ID, content)
}

func removesPicture(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.RemovePicture(r.Context(), s.caller(r), row.ID)
}

// setsPiecePicture guarda a imagem da peça. Sem imagem no pedido, fica a que está.
func setsPiecePicture(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	var content []byte
	if signals.PictureData != "" {
		var err error
		if content, err = picture.Decode(signals.PictureData); err != nil {
			return err
		}
	}
	var height *float64
	if signals.PieceBorderless {
		height = &signals.PieceHeight
	}
	return s.commands.SetPiecePicture(r.Context(), s.caller(r), row.ID, content, height)
}

func removesPiecePicture(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.RemovePiecePicture(r.Context(), s.caller(r), row.ID)
}

// Os dois recortes do diálogo: o da ficha e o da peça.
const (
	sheetCrop = "sheet"
	pieceCrop = "piece"
)

const pictureSignals = "{picture_tab: 'sheet', piece_own: false, piece_borderless: true, piece_height: 0.5}"

// opensPicture põe no diálogo o que a ficha e a peça mostram agora; quem o abre é o `command` do botão. A peça sem imagem própria
// começa em pé, no meio da faixa.
func opensPicture(v View) string {
	own, borderless, height, address := v.Piece != nil, true, picture.MiddleDollHeight, ""
	if own {
		address, borderless = routes.Picture(v.Piece.PictureID), v.Piece.Height != nil
		if borderless {
			height = *v.Piece.Height
		}
	}
	return fmt.Sprintf("$picture_tab = 'sheet'; $piece_own = %t; $piece_borderless = %t; $piece_height = %v; "+
		"window.cena.framePicture('%s', '%s'); window.cena.framePicture('%s', '%s')",
		own, borderless, height, sheetCrop, v.Face.Picture, pieceCrop, address)
}

// keepsPicture manda o recorte. O sinal só carrega a imagem durante este pedido: ele vai junto de todo gesto da ficha.
func keepsPicture(v View) string {
	return sendsPicture("window.cena.croppedPicture('"+sheetCrop+"')", sheetPost(v, "/imagem"))
}

// keepsPiecePicture manda a imagem da peça, inteira no boneco e recortada na borda, e vazia quando só a altura mudou.
func keepsPiecePicture(v View) string {
	return sendsPicture("window.cena.pieceToKeep($piece_borderless)", sheetPost(v, "/imagem/peca"))
}

func sendsPicture(written, posts string) string {
	return "$picture_data = " + written + "; " + posts + "; $picture_data = ''"
}

// pictureLabel é o nome do botão do rosto.
func pictureLabel(v View) string {
	if v.Face.Picture == "" {
		return "Pôr uma imagem em " + v.Name
	}
	return "Trocar a imagem de " + v.Name
}

// DollStageFor é o palco da altura de uma peça do tamanho `size`, ligado ao sinal `heightSignal`.
func DollStageFor(size, heightSignal string) ds.DollStage {
	heights := engine.HeightRangeForSize(size)
	return ds.DollStage{
		Shortest: heights.Shortest, Tallest: heights.Tallest,
		TallestOnMap: engine.DollScale(size, 1), HeightSignal: heightSignal,
	}
}
