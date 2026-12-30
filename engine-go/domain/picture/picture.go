// Package picture é a imagem que alguém envia: o que se aceita, e o id que ela ganha.
package picture

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

// MaxStoredBytes é o teto do que se guarda. A tela aceita um arquivo bem maior (`MaxUploadMB`), e manda só o recorte
// reduzido: o que passa daqui não veio dela.
const MaxStoredBytes = 1 << 20

// MaxUploadMB é o maior arquivo que a tela deixa escolher.
const MaxUploadMB = 10

// ErrNotAPicture é o arquivo que não é de um dos formatos aceitos, seja qual for o nome ou o tipo que ele diz ter.
var ErrNotAPicture = errors.New("o arquivo não é uma imagem: envie JPG, PNG ou WebP")

// Picture é uma imagem conferida, pronta para guardar.
type Picture struct {
	// ID é o SHA-256 do conteúdo: a mesma imagem tem sempre o mesmo, e o endereço dela nunca muda de conteúdo.
	ID        string
	MediaType string
	Content   []byte
}

// Check confere uma imagem recebida e lhe dá o id. O tipo sai dos BYTES, e não do que o navegador declarou: ele volta
// como `Content-Type`, e um HTML guardado como imagem rodaria no nosso endereço.
//
//	portrait, err := picture.Check(uploaded)
func Check(content []byte) (Picture, error) {
	if len(content) > MaxStoredBytes {
		return Picture{}, fmt.Errorf("a imagem tem %d KB depois do recorte, e o máximo são %d KB", len(content)>>10, MaxStoredBytes>>10)
	}
	mediaType, known := mediaTypeOf(content)
	if !known {
		return Picture{}, ErrNotAPicture
	}
	sum := sha256.Sum256(content)
	return Picture{ID: hex.EncodeToString(sum[:]), MediaType: mediaType, Content: content}, nil
}

func mediaTypeOf(content []byte) (string, bool) {
	switch {
	case bytes.HasPrefix(content, []byte("\xff\xd8\xff")):
		return "image/jpeg", true
	case bytes.HasPrefix(content, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png", true
	case len(content) >= 12 && string(content[:4]) == "RIFF" && string(content[8:12]) == "WEBP":
		return "image/webp", true
	}
	return "", false
}
