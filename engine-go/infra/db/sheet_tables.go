package db

import "strings"

// IsSheetTable diz se a tabela é da FICHA: `characters`, toda `character_*` e as dos efeitos ativos. A ficha não
// é um JSON numa coluna, e sim as linhas destas tabelas, e são elas que o guarda do diário cobra.
//
// Pelo PREFIXO, e não por lista: uma tabela nova `character_*` cai no guarda do diário sem ninguém lembrar dela.
func IsSheetTable(name string) bool {
	switch name {
	case "characters", "active_effects", "effect_charges", "effect_cast_augments":
		return true
	}
	return strings.HasPrefix(name, "character_")
}
