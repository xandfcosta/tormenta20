package picture

import "fmt"

// MiddleDollHeight é onde a altura começa: no meio da faixa do tamanho.
const MiddleDollHeight = 0.5

// CheckDollHeight recusa a altura que não é uma posição na faixa do tamanho. Nula é a peça com borda,
// que não tem altura. A comparação é escrita pelo que se aceita, para o NaN também ser recusado.
func CheckDollHeight(height *float64) error {
	if height == nil || *height >= 0 && *height <= 1 {
		return nil
	}
	return fmt.Errorf("a altura do boneco é %v, e ela vai de 0 (o mais baixo do tamanho) a 1 (o mais alto)", *height)
}
