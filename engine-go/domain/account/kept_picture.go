package account

import (
	"strings"
)

// KeptPicture é uma imagem que o mestre guardou na conta: vale em todas as campanhas dele, e só ele a vê na lista.
type KeptPicture struct {
	ID   string
	Name string
	// DollHeight é a altura do boneco, ou nula na imagem com borda (ver `picture.CheckDollHeight`).
	DollHeight *float64
}

// longestPictureName é o maior nome de imagem, em letras: cabe na lista sem empurrar a miniatura.
const longestPictureName = 60

// PictureName é o nome da imagem a partir do arquivo dela, sem a extensão. O longo se corta, e o vazio vira "Imagem":
// recusar um mapa por causa do nome do arquivo custaria mais do que o nome vale.
//
//	PictureName("casa-do-moinho.png") // "casa-do-moinho"
func PictureName(file string) string {
	name := strings.TrimSpace(file)
	if dot := strings.LastIndex(name, "."); dot > 0 {
		name = strings.TrimSpace(name[:dot])
	}
	if letters := []rune(name); len(letters) > longestPictureName {
		name = strings.TrimSpace(string(letters[:longestPictureName]))
	}
	if name == "" {
		return "Imagem"
	}
	return name
}
