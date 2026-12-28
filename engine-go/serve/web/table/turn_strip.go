package table

import "t20engine/domain/live"

// A FAIXA DE QUEM VEM DEPOIS: a vez de agora e quem vem a seguir, na ordem da
// mesa, dando a volta.
//
// Ler a lista não responde "chamo quem depois?" no ÚLTIMO da rodada — ali o
// próximo está no TOPO, e é justamente o turno em que a pergunta mais importa.
//
// Ela não substitui o "Próximo: Arwen" do botão, e a repetição é deliberada: a
// faixa é onde se LÊ a ordem, o botão é o que o CLIQUE vai fazer.

// turnAhead é um lugar na faixa.
type turnAhead struct {
	Label string
	// Mine é o meu personagem, e é o que faz a faixa responder "quanto falta para
	// mim?" — a pergunta do JOGADOR, que é quem mais precisa dela.
	Mine bool
	// Now é a vez em curso. Sempre a primeira, e escrito mesmo assim: o
	// desenho não deve depender da posição no laço para saber o que destacar.
	Now bool
	// NewRound é o número da rodada que começa nesta posição, e zero onde nenhuma
	// começa. Sem ele a faixa mentiria por omissão: "Zumbi 2 › Ogro" parece a mesma
	// rodada, e não é.
	NewRound int
	// SaysYou troca o nome pela palavra, e ela é uma decisão da faixa INTEIRA e
	// não desta linha: a palavra só desambigua enquanto for UMA. Com dois
	// personagens meus na faixa, "você › Fulano › ⟲ você" deixa de responder
	// quanto falta para mim.
	SaysYou bool
}

// endlessStripOf é a faixa SEM FIM: a fila inteira a partir de quem joga
// agora, e mais `endlessTail` da rodada seguinte, com cada volta marcada pela
// rodada que começa. Ela anda uma casa a cada turno porque é refeita a cada
// tique do stream a partir da vez.
//
// A fila que chega aqui é a que o `StateForRole` já redigiu: um segundo caminho
// até os nomes seria um segundo lugar por onde vazar o que a mesa não vê.
//
// "VOCÊ" vale em toda volta quando o jogador tem UM personagem na fila — é o
// mesmo, repetido; com dois, o nome volta, pela razão do `SaysYou`.
func endlessStripOf(st *live.SessionRuntimeState, mine map[int64]bool) []turnAhead {
	size := len(st.Initiative)
	if st.TurnIndex < 0 || size == 0 {
		return nil
	}
	strip := make([]turnAhead, 0, size+endlessTail)
	minePresent := map[int64]bool{}
	for step := 0; step < size+endlessTail; step++ {
		position := st.TurnIndex + step
		entry := st.Initiative[position%size]
		ahead := turnAhead{Label: entry.Label, Now: step == 0}
		if entry.CharacterID != nil && mine[*entry.CharacterID] {
			ahead.Mine = true
			minePresent[*entry.CharacterID] = true
		}
		if step > 0 && position%size == 0 {
			ahead.NewRound = st.Round + position/size
		}
		strip = append(strip, ahead)
	}
	if len(minePresent) == 1 {
		for i := range strip {
			strip[i].SaysYou = strip[i].Mine
		}
	}
	return strip
}

// endlessTail é quanto da rodada seguinte a faixa sem fim mostra depois da
// fila inteira: o bastante para a volta aparecer, mesmo no último da rodada.
const endlessTail = 3
