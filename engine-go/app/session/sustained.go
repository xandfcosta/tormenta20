package session

import (
	"context"
	"fmt"

	"t20engine/app/character"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
)

// A MANUTENÇÃO DO TURNO: quem entra na vez paga 1 PM por habilidade sustentada,
// e a que não for paga termina (T20 p227).
//
// Ela é AÇÃO LIVRE, então não toca no orçamento do turno — quem sustenta
// Velocidade entra na vez com a padrão e a de movimento inteiras (p233).

// payUpkeep cobra as sustentadas de quem acabou de entrar na vez.
//
// TODO ERRO DO BANCO SOBE — ler e escrever, sem distinção (ALE-373).
//
// Aqui o erro era engolido, com uma razão que parecia boa: "uma mesa travada no
// turno de alguém é pior que uma manutenção não cobrada". Ela cai por cima:
// quem não consegue LER a ficha não sabe o que cobrar, e seguir é afirmar que
// não havia nada a cobrar. O banco é a fonte da verdade — sem ele não temos
// certeza de nada, e uma mesa que segue jogando sobre uma incerteza é pior que
// uma mesa parada, porque ninguém fica sabendo (decisão do dono).
func payUpkeep(ctx context.Context, s *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, error) {
	if !s.Scene.CountsRounds() {
		return nil, nil
	}
	entry := s.EntryOnTurn()
	if entry == nil || entry.CharacterID == nil {
		return nil, nil
	}
	decision, dto, err := sheets.Sheet(ctx, *entry.CharacterID)
	if err != nil {
		return nil, fmt.Errorf("ler as sustentadas de %s: %w", entry.Label, err)
	}
	effects := sheet.SustainedBy(dto)
	if len(effects) == 0 {
		return nil, nil
	}
	ids := make([]string, 0, len(effects))
	name := make(map[string]string, len(effects))
	for _, e := range effects {
		ids = append(ids, e.CatalogID)
		name[e.CatalogID] = spellLabel(e.CatalogID)
	}
	// O MANA DISPONÍVEL, e não só o poço: a poça temporária paga a manutenção
	// como paga qualquer gasto (p106), e lê-la de fora faria o conjurador
	// derrubar uma sustentada que ele tinha como pagar.
	mana := int(dto.ManaAvailable())
	// O INSTANTE é a vez de quem entrou, e PODER AGIR é ter PV: a 0 "você cai
	// inconsciente" (p236), e o poço do app tem piso em zero, então é aqui que
	// morrer e sangrar se encontram. O que uma ação LIVRE exige do instante
	// quem sabe é o motor.
	upkeep := engine.PaySustained(ids, mana, engine.MomentFor(true, dto.HpCurrent, nil))
	for _, id := range upkeep.Dropped {
		if err := decision.EndEffectsOf(id); err != nil {
			return nil, fmt.Errorf("derrubar %s de %s: %w", name[id], entry.Label, err)
		}
	}
	extract := live.TurnUpkeep{
		Paid: labelsOf(upkeep.Paid, name), Dropped: labelsOf(upkeep.Dropped, name), Cost: upkeep.Cost,
		MpBefore: mana, MpAfter: mana - upkeep.Cost, Unconscious: upkeep.Unconscious,
	}
	// O MANA SAI DA FICHA DO GESTO, que se grava no mesmo commit da vez. PELO `SpendMana` e não por um `ShiftVitals`
	// negativo: manutenção é GASTO, e gasto come a poça temporária antes do poço. O `ShiftVitals` é a correção.
	if upkeep.Cost > 0 {
		// A ficha DEPOIS das que caíram: o efeito derrubado pode ter sido o que dava a poça.
		after, err := decision.Sheet()
		if err != nil {
			return nil, fmt.Errorf("remontar a ficha de %s: %w", entry.Label, err)
		}
		if _, _, err := decision.SpendMana(&after, upkeep.Cost); err != nil {
			return nil, fmt.Errorf("cobrar a manutenção de %s: %w", entry.Label, err)
		}
	}
	return live.PayUpkeep(s, entry.ID, extract)
}

// spellLabel é o nome que a MESA lê. Sem verbete, o id serve: um extrato que diz "velocidade" ainda responde qual
// efeito caiu, e um extrato vazio não.
func spellLabel(catalogID string) string {
	if spell, known := book.SpellByID(catalogID); known && spell.Name != "" {
		return spell.Name
	}
	return catalogID
}

// labelsOf troca os ids pelos nomes que a mesa lê.
func labelsOf(ids []string, name map[string]string) []string {
	if len(ids) == 0 {
		return nil
	}
	labels := make([]string, 0, len(ids))
	for _, id := range ids {
		labels = append(labels, name[id])
	}
	return labels
}

// expireTurnEffects derruba, de TODA a fila, os efeitos que duravam a vez que
// está acabando.
//
// A VEZ É A EM CURSO, e não a de quem carrega o efeito. Uma duração de "1
// turno" chega por REAÇÃO — o Escudo da Fé é o único caso do catálogo (p192) —,
// e "uma reação pode ocorrer mesmo fora do seu turno" (p233): ancorá-la em quem
// a recebeu daria a um alvo que ainda não jogou uma rodada inteira de escudo.
// Por isso a varredura é da fila toda e não do combatente que entra.
//
// O erro SOBE e desfaz a vez (ALE-373): um efeito que devia ter acabado e
// continua ligado na ficha é pior que um clique recusado, porque a mesa segue
// jogando sem saber.
func expireTurnEffects(
	ctx context.Context, s *live.SessionRuntimeState, sheets *character.OpenSheets, catalogs *engine.Catalogs,
) error {
	if !s.Scene.CountsRounds() {
		return nil
	}
	for _, entry := range s.Initiative {
		if entry.CharacterID == nil {
			continue
		}
		decision, err := sheets.Decision(ctx, *entry.CharacterID)
		if err != nil {
			return fmt.Errorf("expirar os efeitos de vez de %s: %w", entry.Label, err)
		}
		if err := decision.EndTurn(catalogs); err != nil {
			return fmt.Errorf("expirar os efeitos de vez de %s: %w", entry.Label, err)
		}
	}
	return nil
}

// expireOwnTurnEffects derruba, de quem ACABOU DE ENTRAR na vez, o que durava
// "até o seu próximo turno" — a guarda aberta da investida (p235, ALE-499).
//
// Só dele, e é a diferença para o `expireTurnEffects`: a penalidade da
// investida tem de valer nas vezes dos outros, que é quando eles atacam.
func expireOwnTurnEffects(
	ctx context.Context, s *live.SessionRuntimeState, sheets *character.OpenSheets, catalogs *engine.Catalogs,
) error {
	if !s.Scene.CountsRounds() {
		return nil
	}
	entry := s.EntryOnTurn()
	if entry == nil || entry.CharacterID == nil {
		return nil
	}
	decision, err := sheets.Decision(ctx, *entry.CharacterID)
	if err != nil {
		return fmt.Errorf("expirar o que durava até a vez de %s: %w", entry.Label, err)
	}
	if err := decision.BeginOwnTurn(catalogs); err != nil {
		return fmt.Errorf("expirar o que durava até a vez de %s: %w", entry.Label, err)
	}
	return nil
}

// grantFirstTurnMovement dá a ação de movimento extra a quem entra no primeiro turno
// do combate com Reflexos de Combate (p129). A pergunta sobre o poder vai à ficha,
// e a fila só guarda a resposta deste turno.
func grantFirstTurnMovement(ctx context.Context, s *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, error) {
	if !s.Scene.CountsRounds() {
		return nil, nil
	}
	entry := s.EntryOnTurn()
	if entry == nil || entry.CharacterID == nil || !s.Scene.IsFirstTurn(entry.ID, s.Round) {
		return nil, nil
	}
	_, dto, err := sheets.Sheet(ctx, *entry.CharacterID)
	if err != nil {
		return nil, fmt.Errorf("ler o primeiro turno de %s: %w", entry.Label, err)
	}
	return live.BeginFirstTurn(s, sheet.GainsFirstTurnMovement(dto))
}

// limitsTheSickenedTurn lê as condições de quem ACABOU DE ENTRAR na vez e marca o turno de uma ação só
// do enjoado (p394). Da ficha para o personagem, e da linha da fila para o NPC, que ficha não tem. Lida
// ao entrar e não a cada cobrança: o livro conta "por rodada", e marcar no meio do turno vale no próximo.
func limitsTheSickenedTurn(ctx context.Context, s *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, error) {
	entry := s.EntryOnTurn()
	if !s.Scene.CountsRounds() || entry == nil {
		return nil, nil
	}
	conditions := entry.Conditions
	if entry.CharacterID != nil {
		_, dto, err := sheets.Sheet(ctx, *entry.CharacterID)
		if err != nil {
			return nil, fmt.Errorf("ler as condições de %s: %w", entry.Label, err)
		}
		conditions = dto.ActiveConditions
	}
	return live.SetOneActionTurn(s, engine.OneActionTurn(conditions))
}
