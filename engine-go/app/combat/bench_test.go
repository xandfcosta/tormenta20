package combat

import (
	"context"
	"errors"
	"strings"
	"testing"

	"t20engine/app"
	"t20engine/domain/board"
	"t20engine/domain/engine"
	"t20engine/domain/live"
)

// A BANCADA DO GOLPE: um herói, da conta 7, contra um ogro, com a fila e o tabuleiro de mentira. O caso diz só os
// números que ele quer de cada lado.

var (
	heroOwner  = app.Caller{ID: 7}
	gameMaster = app.Caller{ID: 1}
)

// duel é o golpe de um lado no outro.
type duel struct {
	strike Strike
	table  *queueDouble
}

// newDuel é o duelo sem mapa, com o dado do app cravado em 4.
//
//	d := newDuel(Combatant{Weapons: []engine.WeaponCard{aLongsword()}}, Combatant{Defense: 10})
//	out := d.proposes(t, heroStrike(10))
func newDuel(hero, ogre Combatant) duel { return newDuelOn(hero, ogre, boardWith{}, 4) }

func newDuelOn(hero, ogre Combatant, situations Situations, die int) duel {
	hero.EntryID, hero.Label = "heroi", "Arwen"
	ogre.EntryID, ogre.Label = "ogro", "Ogro"
	state := live.EmptyRuntimeState()
	state.Initiative = []live.InitiativeEntry{
		{ID: "heroi", Label: "Arwen", Type: "character"},
		{ID: "ogro", Label: "Ogro", Type: "npc"},
	}
	table := &queueDouble{state: state}
	rollDie := func(int) (int, error) { return die, nil }
	return duel{strike: NewStrike(sheetDouble{"heroi": hero, "ogro": ogre}, table, situations, rollDie), table: table}
}

// heroStrike é o golpe do herói no ogro com este d20 na mão.
func heroStrike(d20 int) Request {
	return Request{SessionID: 1, AttackerEntryID: "heroi", TargetEntryID: "ogro", D20: &d20, OwnsAttacker: true}
}

// proposes propõe numa mesa sem golpe à espera, e cobra que a proposta passe e fique guardada.
func (d duel) proposes(t *testing.T, req Request) live.PendingAttack {
	t.Helper()
	d.table.state.PendingAttack, d.table.stored = nil, nil
	out, err := d.strike.Propose(t.Context(), heroOwner, "player", req)
	if err != nil {
		t.Fatalf("propor o golpe: %v", err)
	}
	if d.table.stored == nil || d.table.stored.ByUserID != heroOwner.ID {
		t.Fatalf("a mesa guardou %+v; a proposta fica nela, com quem rolou", d.table.stored)
	}
	return out
}

// refuses cobra que a proposta seja recusada dizendo cada pedaço de `says`, e que nada dela fique na mesa.
func (d duel) refuses(t *testing.T, req Request, says ...string) {
	t.Helper()
	d.table.state.PendingAttack, d.table.stored = nil, nil
	_, err := d.strike.Propose(t.Context(), heroOwner, "player", req)
	wantRefusal(t, "a proposta", err, says...)
	if d.table.stored != nil {
		t.Errorf("a proposta recusada ficou na mesa: %+v", d.table.stored)
	}
}

func wantRefusal(t *testing.T, what string, err error, says ...string) {
	t.Helper()
	if !errors.Is(err, app.ErrRefused) {
		t.Errorf("%s: err = %v, want a recusa da regra", what, err)
		return
	}
	for _, chunk := range says {
		if !strings.Contains(err.Error(), chunk) {
			t.Errorf("%s: a recusa diz %q, e falta %q", what, err, chunk)
		}
	}
}

// hits é a palavra do mestre: acertou.
func (d duel) hits(t *testing.T) {
	t.Helper()
	if _, err := d.strike.Rule(t.Context(), gameMaster, "gm", 1, live.RulingHit); err != nil {
		t.Fatalf("o mestre dizer acerto: %v", err)
	}
}

// rollsDamage é quem atacou rolando o dano: `hand` é o que rolou na mão, e vazio rola no app.
func (d duel) rollsDamage(t *testing.T, hand ...int) live.PendingAttack {
	t.Helper()
	out, err := d.strike.RollDamage(t.Context(), heroOwner, "player", 1, hand)
	if err != nil {
		t.Fatalf("rolar o dano: %v", err)
	}
	return out
}

// queueDouble é a fila de mentira dos casos: guarda a proposta e aplica as regras da sessão sem banco.
type queueDouble struct {
	state  *live.SessionRuntimeState
	stored *live.PendingAttack
}

func (f *queueDouble) State(context.Context, int64) (*live.SessionRuntimeState, error) {
	return f.state, nil
}

func (f *queueDouble) ProposeAttack(_ context.Context, _ int64, a live.PendingAttack) (*live.SessionRuntimeState, error) {
	f.stored = &a
	return f.state, live.AppliedTo(f.state)(live.ProposeAttack(f.state, a))
}

func (f *queueDouble) RuleAttack(
	_ context.Context, _ int64, who live.Attacker, ruling string, toRoll *live.DamageToRoll,
) (*live.SessionRuntimeState, error) {
	return f.state, live.AppliedTo(f.state)(live.RuleAttack(f.state, who, ruling, toRoll))
}

func (f *queueDouble) RerollAttack(_ context.Context, _ int64, a live.PendingAttack) (*live.SessionRuntimeState, error) {
	return f.state, live.AppliedTo(f.state)(live.ReplaceAttackRoll(f.state, a))
}

func (f *queueDouble) RecordAttackDamage(
	_ context.Context, _ int64, who live.Attacker, rolled live.PendingAttack,
) (*live.SessionRuntimeState, error) {
	if err := live.AppliedTo(f.state)(live.RecordAttackDamage(f.state, who, rolled)); err != nil {
		return f.state, err
	}
	f.stored = f.state.PendingAttack
	return f.state, nil
}

func (f *queueDouble) ChooseDamageLine(
	_ context.Context, _ int64, who live.Attacker, line string,
) (*live.SessionRuntimeState, error) {
	return f.state, live.AppliedTo(f.state)(live.ChooseDamageLine(f.state, who, line))
}

func (f *queueDouble) RerollAttackDamage(
	_ context.Context, _ int64, who live.Attacker, rerolled live.PendingAttack,
) (*live.SessionRuntimeState, error) {
	if err := live.AppliedTo(f.state)(live.RerollAttackDamage(f.state, who, rerolled)); err != nil {
		return f.state, err
	}
	f.stored = f.state.PendingAttack
	return f.state, nil
}

// TurnChargeFits deixa agir: a economia de ação é prendida pela rota, na mesa de verdade
// (`serve/api/table_attack_test.go`).
func (f *queueDouble) TurnChargeFits(context.Context, int64, engine.TurnCharge) error {
	return nil
}

// sheetDouble é a porta das fichas traduzida à mão: cada linha da fila é um combatente com os números do caso.
type sheetDouble map[string]Combatant

func (f sheetDouble) Of(_ context.Context, _ int64, e live.InitiativeEntry) (Combatant, error) {
	c, ok := f[e.ID]
	if !ok {
		return Combatant{}, errors.New("combatente fora do caso")
	}
	return c, nil
}

// boardWith é o tabuleiro que devolve estas situações, ou este erro, sem olhar quem pergunta. Vazio é a mesa que não
// abriu mapa.
type boardWith struct {
	situations []engine.SpecialSituation
	err        error
}

func (b boardWith) Between(context.Context, int64, string, board.AttackTargetOnTheBoard) ([]engine.SpecialSituation, error) {
	return b.situations, b.err
}

// O `Skill` entra porque a MANOBRA o lê: ela é ataque corpo a corpo (p234), e
// uma carta sem perícia é recusada — a regra falha no que não reconhece, que é a
// direção segura. Toda carta de verdade sai do `ComputeWeaponCards` com "Luta" ou "Pontaria".
func aLongsword() engine.WeaponCard {
	return engine.WeaponCard{Name: "Espada longa", Skill: "Luta", Damage: "1d8", DamageBonus: 3, Attack: 5, CritRange: 19, CritMult: 2}
}

func aLongbow() engine.WeaponCard {
	return engine.WeaponCard{Name: "Arco longo", Skill: "Pontaria", Damage: "1d8", Attack: 5, CritRange: 20, CritMult: 3}
}

// swordsman é quem empunha a espada longa.
func swordsman() Combatant { return Combatant{Weapons: []engine.WeaponCard{aLongsword()}} }
