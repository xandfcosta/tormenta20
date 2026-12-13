package board

// EntrySelection nomeia as linhas da iniciativa que o mestre escolheu trazer para o mapa.
//
// Nil é TODAS, e o vazio não é nil: "não escolhi" não é "escolhi ninguém". Quem lê a escolha do pedido (o
// `escolhidosDosSinais` da Mesa) recusa o vazio antes de chegar aqui, para um sinal perdido não virar "traz todo
// mundo".
type EntrySelection map[string]bool

func (s EntrySelection) wants(entryID string) bool { return s == nil || s[entryID] }
