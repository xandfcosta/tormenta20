package engine

import "encoding/json"

// effectModifiers lê os modificadores de uma linha de efeito escritos como a coluna do banco os guarda, para o
// caso de teste se ler como o dado de verdade.
func effectModifiers(column string) []Modifier {
	var mods []Modifier
	if err := json.Unmarshal([]byte(column), &mods); err != nil {
		panic("modificadores de teste ilegíveis: " + column + ": " + err.Error())
	}
	return mods
}
