package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// O ✓ E O ROLAR DE NOVO SÃO TUDO-OU-NADA (ADR 0002): o dano, o que o golpe deixa em cada ficha e a mesa entram num
// commit só, e o PM do rolar de novo sai junto do dado novo.
//
// A sabotagem é um GATILHO que recusa uma gravação do meio do gesto: a decisão passa inteira, e só o banco recusa.

// refusesTheUpdateOf arma o gatilho que recusa gravar `table` quando `when` vale, e devolve quem o desarma.
func refusesTheUpdateOf(t *testing.T, s *Server, table, when string) (disarm func()) {
	t.Helper()
	if _, err := s.pools.Writes.Exec(fmt.Sprintf(`CREATE TRIGGER o_disco_recusa BEFORE UPDATE ON %s WHEN %s
		BEGIN SELECT RAISE(ABORT, 'o disco recusou a gravação'); END;`, table, when)); err != nil {
		t.Fatalf("armar o gatilho em %s: %v", table, err)
	}
	return func() {
		t.Helper()
		if _, err := s.pools.Writes.Exec("DROP TRIGGER o_disco_recusa"); err != nil {
			t.Fatalf("desarmar o gatilho: %v", err)
		}
	}
}

func TestAConfirmedStrikeWhoseSecondSheetIsRefusedLeavesNoDamage(t *testing.T) {
	f, _ := thiefAtTheTable(t, true)
	colleague, guerreira := colleagueAtTheTable(t, f)
	proposesASneakAttack(t, f, guerreira, 4)
	before, mana, facts := hitPointsOfSheet(t, f.s, colleague), mpOf(t, f.s, colleague), recordedFacts(t, f.s)
	confirm := func() string {
		return tableRefusal(t, f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/ataque/confirmar", "").Body.String())
	}

	// Recusada a ÚLTIMA das duas fichas a gravar, a outra já entrou na transação quando o banco diz não.
	disarm := refusesTheUpdateOf(t, f.s, "characters", fmt.Sprintf("NEW.id = %d", max(f.charID, colleague)))
	if refusal := confirm(); !strings.Contains(refusal, "o disco recusou") {
		t.Errorf("o mestre não soube que o ✓ falhou: %q", refusal)
	}
	if hp, mp := hitPointsOfSheet(t, f.s, colleague), mpOf(t, f.s, colleague); hp != before || mp != mana {
		t.Errorf("o ✓ recusado levou a Guerreira de %d a %d PV e de %d a %d PM", before, hp, mana, mp)
	}
	if got := tempMpOf(t, f, f.charID); got != 0 {
		t.Errorf("o ✓ recusado deu %d PM temporários ao ladino", got)
	}
	if recordedFacts(t, f.s) != facts || pendingOf(t, f) == nil {
		t.Error("o ✓ recusado gravou fatos, ou tirou o golpe da mesa: o mestre não teria o que confirmar de novo")
	}

	// O CONTROLE: sem o gatilho, o mesmo ✓ pousa inteiro, e uma vez só.
	disarm()
	if refusal := confirm(); refusal != "" {
		t.Fatalf("o ✓ sem o gatilho foi recusado: %q", refusal)
	}
	if hp := hitPointsOfSheet(t, f.s, colleague); hp != before-12 {
		t.Errorf("o ✓ levou a Guerreira de %d a %d PV, e o golpe causou 12", before, hp)
	}
	if got := tempMpOf(t, f, f.charID); got != 4 {
		t.Errorf("o ✓ deu %d PM temporários ao ladino, e o roubo de 4d6 dá 4 (p74)", got)
	}
}

func TestASkillRerollTheTableRefusesCostsNoMana(t *testing.T) {
	f, id := spenderAtTheTable(t, "Cavaleiro", 5, 0)
	choiceCom(t, f, id, `["class.cavaleiro.etiqueta"]`, "[]")
	if refusal := rollsWith(t, f, id, "Diplomacia", `{"expertise_d20":4}`); refusal != "" {
		t.Fatalf("rolar Diplomacia: %q", refusal)
	}
	before := pm(t, f, id)

	disarm := refusesTheUpdateOf(t, f.s, "sessions", fmt.Sprintf("NEW.id = %d", f.sessionID))
	rerollsOnTheTable(t, f, f.player, "etiqueta", `{"reroll_d20":15}`)
	if after := pm(t, f, id); after != before {
		t.Errorf("o teste não entrou na mesa, e a Etiqueta cobrou assim mesmo: %d PM viraram %d", before, after)
	}

	// O CONTROLE: sem o gatilho, o mesmo gesto rola e cobra.
	disarm()
	rerollsOnTheTable(t, f, f.player, "etiqueta", `{"reroll_d20":15}`)
	if got := stateOf(t, f.s.sessions, f.sessionID).LastSkillTest; got.Roll != 15 || pm(t, f, id) != before-1 {
		t.Errorf("sem o gatilho o d20 ficou em %d e a ficha com %d PM; queria 15 e %d", got.Roll, pm(t, f, id), before-1)
	}
}
