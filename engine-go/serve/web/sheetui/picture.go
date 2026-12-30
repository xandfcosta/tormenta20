package sheetui

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"t20engine/domain/picture"
	"t20engine/infra/db/sqlcgen"
)

// A IMAGEM DO PERSONAGEM: quem a recorta é o navegador (`lib/picture-crop.ts`), que manda só o quadrado reduzido num
// sinal. A foto inteira da câmera, com o lugar onde foi tirada nos metadados, não sai do aparelho.

// pictureDialogID é o diálogo de trocar a imagem.
const pictureDialogID = "sheet-picture"

// maxPictureRequest é o teto do corpo do pedido: a imagem no teto, em base64, com os outros sinais da ficha.
const maxPictureRequest = 2 * picture.MaxStoredBytes

// limitPictureRequest corta o corpo ANTES de os sinais serem lidos: depois, ele já está inteiro na memória.
func limitPictureRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxPictureRequest)
		next.ServeHTTP(w, r)
	})
}

func setsPicture(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	_, encoded, found := strings.Cut(signals.PictureData, ";base64,")
	if !found {
		return errors.New("a imagem não chegou: escolha o arquivo de novo")
	}
	content, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return fmt.Errorf("a imagem chegou cortada, escolha o arquivo de novo: %w", err)
	}
	return s.commands.SetPicture(r.Context(), s.caller(r), row.ID, content)
}

func removesPicture(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.RemovePicture(r.Context(), s.caller(r), row.ID)
}

// opensPicture põe no recorte a imagem que a ficha mostra agora; quem abre o diálogo é o `command` do botão.
func opensPicture(v View) string {
	return fmt.Sprintf("window.cena.framePicture('%s')", v.Face.Picture)
}

// keepsPicture manda o recorte. O sinal só carrega a imagem durante este pedido: ele vai junto de todo gesto da ficha.
func keepsPicture(v View) string {
	return "$picture_data = window.cena.croppedPicture(); " + sheetPost(v, "/imagem") + "; $picture_data = ''"
}

// pictureLabel é o nome do botão do rosto.
func pictureLabel(v View) string {
	if v.Face.Picture == "" {
		return "Pôr uma imagem em " + v.Name
	}
	return "Trocar a imagem de " + v.Name
}
