package combat

import (
	"errors"
	"testing"

	"t20engine/domain/engine"
)

// AS DECISÕES do gesto de atacar. A conta do d20 contra a Defesa é do
// `engine.ResolveAttack` e tem os casos do livro lá; o que se prende aqui é o
// que ESTA camada decide: quem pode, qual d20 vale, e — a que mais importa —
// contra QUEM a Defesa é medida.

// A DEFESA MEDIDA É A DO ALVO, e este é o caso que separa "funciona" de
// "funciona por acaso": quem ataca tem Defesa 30 e o alvo tem 10. Um código que
// lesse a Defesa do atacante erraria o ataque — e um que lesse qualquer uma das
// duas passaria se as duas fossem iguais.
func TestTheDefenseThatMattersIsTheTargetOne(t *testing.T) {
	guarded := swordsman()
	guarded.Defense = 30
	out := newDuel(guarded, Combatant{Defense: 10}).proposes(t, heroStrike(10))
	if !out.Hit {
		t.Errorf("15 contra a Defesa 10 do ALVO acerta; contra a 30 de quem ataca, erraria")
	}
	if out.TargetEntryID != "ogro" || out.AttackerEntryID != "heroi" {
		t.Errorf("o provisório saiu com atacante %q e alvo %q", out.AttackerEntryID, out.TargetEntryID)
	}
}

// QUEM NÃO É DONO NÃO ROLA pelo personagem alheio, e o mestre rola por
// qualquer um. A posse chega RESOLVIDA do gateway, contra o banco.
func TestOnlyTheOwnerOrTheGameMasterRollsTheAttack(t *testing.T) {
	d := newDuel(swordsman(), Combatant{Defense: 10})
	d.proposes(t, heroStrike(10)) // o dono

	req := heroStrike(10)
	req.OwnsAttacker = false
	d.refuses(t, req, "Arwen")
	if _, err := d.strike.Propose(t.Context(), gameMaster, "gm", req); err != nil {
		t.Errorf("o mestre rola por qualquer um, e veio %v", err)
	}
}

// SEM D20 O SERVIDOR ROLA, e é o caminho do gesto de menu, que não tem onde
// digitar.
func TestWithoutAD20TheServerRollsIt(t *testing.T) {
	req := heroStrike(0)
	req.D20 = nil
	out := newDuelOn(swordsman(), Combatant{Defense: 10}, boardWith{}, 19).proposes(t, req)
	if out.Roll != 19 {
		t.Errorf("o d20 = %d, e o dado desta mesa está cravado em 19", out.Roll)
	}
	if !out.Critical {
		t.Errorf("19 com margem 19 é crítico, e o provisório tem de dizer isso à mesa")
	}
}

// O QUE A PROPOSTA RECUSA, e a recusa não deixa provisório na mesa.
func TestTheProposalThatCannotHappenIsRefused(t *testing.T) {
	withD20 := func(d20 int) func(*Combatant, *Request) {
		return func(_ *Combatant, r *Request) { r.D20 = &d20 }
	}
	const divineStrike = "class.paladino.golpe-divino-1d8"
	for _, c := range []struct {
		name  string
		setUp func(*Combatant, *Request)
		says  []string
	}{
		// Um número fora da faixa não é um dado, é um pedido montado à mão.
		{"d20 zero", withD20(0), []string{"1 a 20"}},
		{"d20 negativo", withD20(-3), []string{"1 a 20"}},
		{"d20 vinte e um", withD20(21), []string{"1 a 20"}},
		{"o alvo é quem ataca", func(_ *Combatant, r *Request) { r.TargetEntryID = "heroi" }, []string{"a si mesmo"}},
		// A frase diz de quem: "não tem arma empunhada" sem sujeito manda procurar em nove fichas.
		{"sem arma", func(h *Combatant, _ *Request) { h.Weapons = nil }, []string{"Arwen", "arma empunhada"}},
		// "Não é possível fazer manobras de combate com ataques à distância" (p234). Quem diz ao
		// `ResolveManeuver` que a arma é de disparo é esta camada, lendo a perícia da carta.
		{"manobra de arco", func(h *Combatant, r *Request) {
			h.Weapons, r.Maneuver = []engine.WeaponCard{aLongbow()}, "derrubar"
		}, []string{"corpo a corpo"}},
		{"investida de arco", func(h *Combatant, r *Request) {
			h.Weapons, r.Charge = []engine.WeaponCard{aLongbow()}, ChargePlain
		}, []string{"corpo a corpo"}},
		{"Investida Imprudente sem o poder", func(_ *Combatant, r *Request) { r.Charge = ChargeReckless },
			[]string{"Investida Imprudente"}},
		{"impulso de quem não paga PM", func(_ *Combatant, r *Request) { r.Boost.PowerID = divineStrike }, []string{"Arwen", "PM"}},
		// A segunda arma custa 2 PM, e a primeira, 1: a recusa é pelo preço da escolhida.
		{"impulso que a ficha não paga", func(h *Combatant, r *Request) {
			h.Boost, h.ManaAvailable = harmonizedAndPlain, 1
			r.Weapon, r.Boost.PowerID = 1, divineStrike
		}, []string{"custa 2 PM", "tem 1"}},
		// O impulso vende bônus num ataque que fere (p65, p82), e a manobra não rola dano: o PM sairia por nada.
		{"impulso na manobra", func(h *Combatant, r *Request) {
			h.Boost, h.ManaAvailable = harmonizedAndPlain, 5
			r.Maneuver, r.Boost.PowerID = "derrubar", divineStrike
		}, []string{"não da manobra"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			hero, req := swordsman(), heroStrike(10)
			c.setUp(&hero, &req)
			newDuel(hero, Combatant{Defense: 10}).refuses(t, req, c.says...)
		})
	}
	// O CONTROLE do arco: a p234 proíbe a manobra, e não atirar.
	newDuel(Combatant{Weapons: []engine.WeaponCard{aLongbow()}}, Combatant{Defense: 10}).proposes(t, heroStrike(10))
}

// OS DOIS LADOS DA MANOBRA. Quem se defende rola LUTA, e não a Defesa: "mesmo que ela esteja usando uma arma de
// ataque à distância, deve fazer o teste usando seu valor de Luta" (p234). O ogro tem Defesa 30 em todo caso: lida no
// lugar da Luta, ela daria um total plausível na faixa, e a manobra nunca venceria. E o bônus de manobra de cada lado
// entra no lado dele: o do defensor somado no ataque faria a manobra vencer sempre.
func TestEachSideOfTheManeuverRollsItsOwnNumbers(t *testing.T) {
	for _, c := range []struct {
		name, kind     string
		offense        map[string]int
		melee          int
		defense        map[string]int
		total, opposed int
	}{
		{"o defensor soma a Luta", "derrubar", nil, 2, nil, 10 + 5, 11 + 2},
		{"cada bônus no seu lado", "agarrar", map[string]int{"agarrar": 2}, 0, map[string]int{"agarrar": 5}, 10 + 5 + 2, 11 + 0 + 5},
	} {
		t.Run(c.name, func(t *testing.T) {
			hero := swordsman()
			hero.ManeuverOffense = c.offense
			req := heroStrike(10)
			req.Maneuver = c.kind
			// O d20 do defensor é o do servidor: 11.
			out := newDuelOn(hero, Combatant{Defense: 30, Melee: c.melee, ManeuverDefense: c.defense}, boardWith{}, 11).proposes(t, req)
			if out.Maneuver == nil {
				t.Fatal("o provisório saiu sem a conta da manobra")
			}
			if out.Total != c.total || out.Maneuver.Opposed != c.opposed || out.Maneuver.Margin != c.total-c.opposed {
				t.Errorf("a manobra deu %d contra %d (diferença %d); want %d contra %d",
					out.Total, out.Maneuver.Opposed, out.Maneuver.Margin, c.total, c.opposed)
			}
			if out.Damage != 0 {
				t.Errorf("a manobra causou %d de dano, e a p234 diz que ela faz algo DIFERENTE de causar dano", out.Damage)
			}
		})
	}
}

// A SITUAÇÃO DO TABULEIRO CHEGA AO d20, e ela chega pela PORTA. O caso das rotas prende o trajeto inteiro; este
// prende a junta: que o `Propose` PERGUNTA ao tabuleiro e passa a resposta adiante.
func TestTheBoardSituationReachesTheRoll(t *testing.T) {
	covered := boardWith{situations: []engine.SpecialSituation{engine.TargetUnderLightCover}}
	if out := newDuelOn(swordsman(), Combatant{Defense: 10}, covered, 4).proposes(t, heroStrike(10)); out.Defense != 15 {
		t.Errorf("com a cobertura leve o ataque enfrentou Defesa %d; want 10 + 5 (p239)", out.Defense)
	}
}

// E O ERRO DO TABULEIRO SOBE, em vez de virar uma cobertura que some: o ataque aconteceria com 5 a menos de Defesa e
// ninguém saberia que faltou.
func TestABoardThatCannotBeReadRefusesTheAttack(t *testing.T) {
	broken := errors.New("o disco sumiu")
	_, err := newDuelOn(swordsman(), Combatant{Defense: 10}, boardWith{err: broken}, 4).
		strike.Propose(t.Context(), heroOwner, "player", heroStrike(10))
	if !errors.Is(err, broken) {
		t.Errorf("o ataque sobre um tabuleiro que não pôde ser lido deu %v; want a causa", err)
	}
}

// A TROCA DO TIPO DE DANO CUSTA 5 AO GOLPE, E NADA À MANOBRA: ela não causa dano, e uma penalidade sobre um teste sem
// dano é um número que ninguém consegue explicar na mesa.
func TestSwitchingTheDamageTypeCostsTheStrikeAndNotTheManeuver(t *testing.T) {
	for _, c := range []struct {
		what, maneuver string
		want           int
	}{
		{"o golpe", "", 10 + 5 - 5},
		{"a manobra", "derrubar", 10 + 5},
	} {
		req := heroStrike(10)
		req.Maneuver, req.SwitchesDamageType = c.maneuver, true
		if out := newDuel(swordsman(), Combatant{Defense: 10}).proposes(t, req); out.Total != c.want {
			t.Errorf("%s trocando o tipo do dano somou %d; want %d (p236)", c.what, out.Total, c.want)
		}
	}
}
