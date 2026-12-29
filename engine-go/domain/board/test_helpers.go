package board

// Andaime dos testes deste pacote (ALE-254).
//
// Mesma razão do irmão em `api/`: teste não exporta para o vizinho, e andaime
// compartilhado entre pacotes é dependência que ninguém declarou. Duplicar
// ANDAIME é barato; duplicar REGRA não seria.

import "t20engine/domain/live"

func npc(label string, init int) live.InitiativeEntry {
	return live.InitiativeEntry{Label: label, Initiative: init, Type: "npc"}
}

// unmeasured é o `measureOf` de quem não testa tamanho nem deslocamento.
func unmeasured(live.InitiativeEntry) TokenMeasure { return TokenMeasure{} }
