package table

import "testing"

func TestThePhoneSaysTheDuelOnceAndKeepsTheReason(t *testing.T) {
	against := duelView{Roll: 29, AgainstLabel: "Defesa", Against: 13}
	for _, c := range []struct {
		name   string
		attack attackProposal
		want   string
	}{
		{"o número decide", attackProposal{Duel: against, Hint: "O livro sugere acerto: 29 contra Defesa 13."}, "contra Defesa 13. O livro sugere acerto."},
		{"outra coisa decide", attackProposal{Duel: against, Hint: "O livro sugere erro: a camuflagem desfez o acerto (p239)."}, "contra Defesa 13. O livro sugere erro: a camuflagem desfez o acerto (p239)."},
		{"o mestre já decidiu", attackProposal{Duel: duelView{Roll: 29, AgainstLabel: "Defesa", Against: 13, Seal: "Acertou"}}, "contra Defesa 13. Acertou."},
		{"manobra", attackProposal{Maneuver: true, Duel: duelView{Roll: 18, AgainstLabel: "Resiste", Against: 12, Seal: "Sucesso"}}, "contra 12 de quem resiste. Sucesso."},
	} {
		if got := duelSaid(&c.attack); got != c.want {
			t.Errorf("%s: disse %q, e devia dizer %q", c.name, got, c.want)
		}
	}
}
