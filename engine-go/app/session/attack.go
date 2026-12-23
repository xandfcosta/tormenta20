package session

import (
	"context"

	"t20engine/domain/live"
	"t20engine/infra/events"
)

// AS MUTAÇÕES DO ATAQUE PROPOSTO (ALE-364).
//
// Elas moram fora do `store.go` porque têm outra razão para mudar: o resto do
// store é a fila e os vitais, e isto é o ciclo propor-confirmar-cancelar de um
// gesto de combate. O que as junta a ele é o mesmo estado de sessão, e não o
// mesmo assunto. O pagamento da proposta mora em `attack_payment.go`.

// RecordRoll guarda uma rolagem que a mesa só informa — o teste (p220-221), o disparo do encanto ou a magia
// conjurada (ver GLOSSARY, **rolagem informada**) — no lugar da última do mesmo tipo.
//
// Ele mora neste arquivo e não num irmão porque é a MESMA pergunta que as
// mutações do ataque respondem — "o que a mesa acabou de rolar?" —, e a
// diferença é que este não tem ciclo: não há propor, confirmar nem cancelar.
//
// O EVENTO é o do ataque rolado, e isso é deliberado: o que ele diz à mesa é
// "alguém rolou um dado, redesenhe", e inventar um segundo evento para a mesma
// frase faria todo ouvinte assinar os dois.
//
// O disparo que COBRA (a vez, a ação e o PM) não passa por aqui, e sim pelo `FireBlast`, que grava na mesma
// transação da cobrança.
func (st *Store) RecordRoll(
	ctx context.Context, sessionID int64, roll live.InformedRoll,
) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) { return live.RecordRoll(s, roll) })
}

// RecordRollAcross põe a mesma rolagem informada em cada sessão de `sessionIDs`, numa transação só. Quem rola pela
// ficha aparece em toda sessão em curso das campanhas dele, e uma campanha pode ter mais de uma: gravada uma por
// vez, a recusa da segunda deixaria a rolagem na primeira (tudo-ou-nada, ADR 0002).
//
//	err := st.RecordRollAcross(ctx, []int64{4, 9}, live.SkillTestRoll{Who: "Kael", Skill: "Percepção", Total: 17})
func (st *Store) RecordRollAcross(ctx context.Context, sessionIDs []int64, roll live.InformedRoll) error {
	if len(sessionIDs) == 0 {
		return nil
	}
	return st.gestureTx.Do(ctx, "pôr a rolagem nas sessões", func(ctx context.Context) error {
		for _, sessionID := range sessionIDs {
			if _, err := st.RecordRoll(ctx, sessionID, roll); err != nil {
				return err
			}
		}
		return nil
	})
}

// CommitAttack aplica o dano do provisório e o tira da mesa.
//
// O DANO PASSA PELO `DeltaVitals`, e é aí que mora a razão de este método
// existir em vez de o regime aplicar sozinho: quando há FICHA atrás da linha,
// quem manda é a ficha — o dano drena PV temporário e a fila espelha o
// resultado; quando é NPC, o rastreador é o registro. O regime não alcança a
// porta da ficha, então aplicar lá daria o caso do NPC certo e o do PC errado
// em silêncio (ALE-364).
//
// São DUAS mutações, e a ordem importa: o dano primeiro, o provisório depois.
// Invertida, uma falha ao gravar o PV deixaria a mesa sem o provisório e sem o
// dano — e ninguém saberia que o ataque existiu.
func (st *Store) CommitAttack(ctx context.Context, sessionID int64, who live.Attacker) (*live.SessionRuntimeState, error) {
	state, err := st.State(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	attack, err := live.AttackToCommit(state, who)
	if err != nil {
		return nil, err
	}
	// O ALVO-PEÇA NÃO PASSA POR AQUI, e não é esquecimento: o PV de um objeto
	// mora no TABULEIRO, que é outro agregado com trava própria. Quem o escreve
	// é a cena, antes de chamar este método — aqui o provisório só é liquidado.
	// Deixar o `DeltaVitals` rodar com um `TargetEntryID` vazio tiraria PV de
	// uma linha que não existe, ou de nenhuma, em silêncio.
	if attack.Damage > 0 && attack.TargetTokenID == "" {
		loss := int64(-attack.Damage)
		// O NÃO LETAL VIAJA COM A PANCADA: a arma Piedosa (p336) causa dano que
		// derruba e não mata, e é aqui que a parcela entra na ficha. O `min` é
		// a rede: a RD pode ter comido parte do dano, e a parcela não pode
		// passar do que o alvo de fato perdeu.
		if _, err := st.DeltaVitals(ctx, sessionID, attack.TargetEntryID, &loss, nil,
			int64(min(attack.NonLethal, attack.Damage))); err != nil {
			return nil, err
		}
	}
	// A CONDIÇÃO DA MANOBRA NÃO POUSA AQUI, e a ausência é a regra e não um
	// esquecimento: o sistema INFORMA, o mestre DECIDE (ver o `CLAUDE.md` da
	// raiz). Este bloco aplicava `m.Imposes` sozinho — um embate de dados em que
	// o motor anunciava o vencedor e punha a condição no alvo.
	//
	// O que o livro prevê continua chegando à mesa: o provisório leva o
	// `ConditionOnAWin`, a faixa o mostra, e o mestre marca a condição no gesto
	// que já existe para isso. O conhecimento não sumiu; mudou de dono.
	return st.record(ctx, sessionID, events.AttackSettled{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			// Conferido DE NOVO sob a trava: entre a leitura lá em cima e esta
			// linha, outro pedido pode ter cancelado o mesmo provisório.
			return decidedWithWhatItOpens(s, func(draft *live.SessionRuntimeState) ([]live.SessionFact, error) {
				return live.ClearCommittedAttack(draft, who)
			})
		})
}

// RuleAttack guarda a decisão do mestre sobre o golpe.
//
// O ERRO É UM DESFECHO, e a ação e o PM que a proposta pagou ficam pagos: agredir é ação
// padrão (p233) e errar não a devolve. O acerto tira a dose da arma.
//
// O provisório do erro FICA, com a decisão, para o jogador ler "o mestre disse:
// errou"; o próximo ataque o substitui, e quem atacou pode tirá-lo da mesa.
func (st *Store) RuleAttack(
	ctx context.Context, sessionID int64, who live.Attacker, ruling string, toRoll *live.DamageToRoll,
) (*live.SessionRuntimeState, error) {
	if ruling != live.RulingMiss {
		return st.withTheDoseSpent(ctx, sessionID, who, ruling, toRoll)
	}
	return st.record(ctx, sessionID, events.AttackSettled{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return decidedWithWhatItOpens(s, func(draft *live.SessionRuntimeState) ([]live.SessionFact, error) {
				return live.RuleAttack(draft, who, ruling, nil)
			})
		})
}

// RecordAttackDamage guarda o dano rolado depois da decisão. Ninguém perde PV
// aqui: o dano pousa no ✓ do mestre.
func (st *Store) RecordAttackDamage(
	ctx context.Context, sessionID int64, who live.Attacker, rolled live.PendingAttack,
) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.RecordAttackDamage(s, who, rolled)
		})
}

// ChooseDamageLine marca a linha do dano que quem atacou vai rolar (a Arma Improvisada, a Chave, p76).
func (st *Store) ChooseDamageLine(
	ctx context.Context, sessionID int64, who live.Attacker, line string,
) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.ChooseDamageLine(s, who, line)
		})
}

// RerollAttackDamage troca o dano rolado pelo rolado de novo (o Destruidor, p41, p65). Também não tira PV.
func (st *Store) RerollAttackDamage(
	ctx context.Context, sessionID int64, who live.Attacker, rerolled live.PendingAttack,
) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.RerollAttackDamage(s, who, rerolled)
		})
}

// RuleManeuver guarda o Sucesso ou a Falha da manobra e a encerra: ela não rola dano, e a decisão é o fim dela.
// A Falha mantém a ação gasta, como o erro do golpe. A manobra decidida FICA na mesa para quem a propôs ler a
// decisão (decisão do dono), como o erro do golpe: ela está encerrada (`Settled`), não trava o próximo ataque, e
// sai quando a vez muda ou quando quem a propôs a fecha. O ✕ do mestre é o cancelamento ANTES da decisão.
func (st *Store) RuleManeuver(ctx context.Context, sessionID int64, who live.Attacker, ruling string) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.AttackSettled{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return decidedWithWhatItOpens(s, func(draft *live.SessionRuntimeState) ([]live.SessionFact, error) {
				return live.RuleManeuver(draft, who, ruling)
			})
		})
}

// decidedWithWhatItOpens decide numa cópia o gesto que encerra a decisão sobre o golpe — o erro, o Sucesso ou a
// Falha da manobra, o ✓ — e, em seguida, o que essa decisão abre na vez (`live.WhatTheRulingOpens`). As três portas
// passam por aqui para nenhuma esquecer a segunda metade. O ✓ tira o golpe da mesa: o que ele abre se lê do golpe
// que estava lá.
func decidedWithWhatItOpens(
	s *live.SessionRuntimeState, decide func(*live.SessionRuntimeState) ([]live.SessionFact, error),
) ([]live.SessionFact, error) {
	d := draftOf(s)
	if err := d.take(decide(d.draft)); err != nil {
		return nil, err
	}
	decided := d.draft.PendingAttack
	if decided == nil {
		decided = s.PendingAttack
	}
	if err := d.take(live.WhatTheRulingOpens(d.draft, *decided)); err != nil {
		return nil, err
	}
	return d.facts, nil
}
