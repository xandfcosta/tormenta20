// Package picture é a imagem que alguém envia: o que se aceita, e o id que ela ganha.
package picture

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// O teto do que se guarda. A tela aceita um arquivo bem maior (`MaxUploadMB`) e manda só a imagem reduzida: o que passa
// daqui não veio dela. O mapa se vê ampliado na tela inteira, e por isso guarda mais.
const (
	MaxCharacterBytes = 1 << 20
	MaxMapBytes       = 6 << 20
)

// MaxSide é o maior lado do que se guarda, em pontos: 42 casas no zoom máximo, e o maior quadrado que o canvas do iPhone
// desenha.
const MaxSide = 4096

// VersionWidths são as larguras em que cada imagem da conta também se guarda, para a tela baixar só o que o zoom mostra: a
// da lista, a do mapa afastado e a do zoom comum. Só as menores que a original existem.
var VersionWidths = []int{256, 1024, 2048}

// ThumbnailWidth é a versão que uma lista mostra.
const ThumbnailWidth = 256

// WebP é o formato em que tudo se guarda.
const WebP = "image/webp"

// MaxUploadMB é o maior arquivo que a tela deixa escolher.
const MaxUploadMB = 10

// ErrNotAPicture é o arquivo que não é de um dos formatos aceitos, seja qual for o nome ou o tipo que ele diz ter.
var ErrNotAPicture = errors.New("o arquivo não é uma imagem, ou veio quebrado: escolha outro")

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
//	portrait, err := picture.Check(uploaded, picture.MaxCharacterBytes)
func Check(content []byte, ceiling int) (Picture, error) {
	if len(content) > ceiling {
		return Picture{}, fmt.Errorf("a imagem tem %d KB depois de reduzida, e o máximo são %d KB", len(content)>>10, ceiling>>10)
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
		return WebP, true
	}
	return "", false
}

// Decode lê a imagem do endereço de dados (`data:image/webp;base64,…`) em que o navegador a manda.
func Decode(dataURL string) ([]byte, error) {
	_, encoded, found := strings.Cut(dataURL, ";base64,")
	if !found {
		return nil, errors.New("a imagem não chegou: escolha o arquivo de novo")
	}
	content, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("a imagem chegou cortada, escolha o arquivo de novo: %w", err)
	}
	return content, nil
}
