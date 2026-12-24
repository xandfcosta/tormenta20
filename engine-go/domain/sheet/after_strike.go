package sheet

import (
	"fmt"
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// O QUE O GOLPE ENCERRADO DEIXA NA FICHA: a guarda aberta da investida e do Golpe Imprudente, o bônus cumulativo de
// cena, o PM que o Panache devolve e o Roubo de Mana. Quem diz que o golpe acabou é o mestre; aqui só se decide o que
// a ficha ganha ou perde com isso.

// ManaTheftPowerID é o Roubo de Mana do ladino (p74).
const ManaTheftPowerID = "class.ladino.roubo-de-mana"

// OpenTheGuards decide a penalidade na Defesa que o golpe confirmado deixa em quem o deu: a da investida, –2, ou –5
// na Imprudente, "até o seu próximo turno" (p235, p42), e a do Golpe Imprudente, –5 "até o início de seu próximo
// turno" (p77), quando `impulsive`. Quem as expira é a virada da vez dele, ou o fim da cena.
//
// Chave única por ficha (`engine.ChargeEffectID`): investir de novo reescreve a linha, e duas guardas abertas não
// somam — é a mesma guarda. A do Golpe Imprudente tem a chave dele: são guardas diferentes, e o livro não diz que uma
// cobre a outra.
//
//	err := d.OpenTheGuards(attack.Charge, attack.ImpulsiveGuard)
func (d *Decision) OpenTheGuards(charge string, impulsive bool) error {
	if mods := engine.ChargeGuardModifiers(charge); len(mods) > 0 {
		if err := d.openGuard(engine.ChargeEffectID, mods); err != nil {
			return err
		}
	}
	if !impulsive {
		return nil
	}
	return d.openGuard(engine.ImpulsiveStrikeEffectID, engine.ImpulsiveStrikeGuardModifiers())
}

// openGuard decide uma guarda aberta, que a volta da vez de quem a abriu expira.
func (d *Decision) openGuard(effectID string, mods []engine.Modifier) error {
	return d.ApplyEffect(EffectLine{
		Source: "rule", CatalogID: effectID, Scope: engine.OwnTurnScope(), Modifiers: ModifiersColumn(mods),
	})
}

// FireTriggers dá à ficha o que os poderes dela ganham com o que aconteceu no golpe: o bônus cumulativo de cena e o PM
// que volta. `atProposal` são as posturas que ela tinha quando o golpe foi proposto.
//
//	err := d.FireTriggers(attack.TargetStances, "attacked")
func (d *Decision) FireTriggers(atProposal []string, triggers ...string) error {
	if err := d.RaiseCumulatives(atProposal, triggers...); err != nil {
		return err
	}
	return d.RecoverMana(triggers...)
}

// RaiseCumulatives sobe o BÔNUS CUMULATIVO DE CENA (p42) dos poderes desta ficha cujos gatilhos acabaram de acontecer.
// `atProposal` são as posturas que ela tinha quando o golpe foi proposto (ver `CumulativesInTheAir`).
//
// O catálogo declara a REGRA de crescimento (`book.CumulativeBonus`); o valor de agora é estado de jogo e mora num
// EFEITO ATIVO de escopo `scene`, e não numa coluna: o efeito já leva o +N ao ataque e ao dano, a chave dele faz do
// incremento uma reescrita, a aba Efeitos já o desenha e o fim da cena já o varre.
//
// SILENCIOSA quando não há o que subir: ela corre em toda confirmação da mesa, e quase nenhuma envolve um poder
// cumulativo. O gatilho que o motor não conhece também passa calado, porque quem recusa o desconhecido é o guarda do
// catálogo, e recusar de novo no meio do jogo derrubaria um golpe por causa de uma linha dele.
//
//	err := d.RaiseCumulatives(attack.AttackerStances, "criticalOrDrop", "meleeHit")
func (d *Decision) RaiseCumulatives(atProposal []string, triggers ...string) error {
	fired := slices.DeleteFunc(slices.Clone(triggers), func(t string) bool { return !book.CumulativeTriggerIsKnown(t) })
	if len(fired) == 0 {
		return nil
	}
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	for _, spec := range CumulativesInTheAir(dto, atProposal, fired) {
		if err := d.raiseOne(spec, int(dto.Level)); err != nil {
			return err
		}
	}
	return nil
}

// raiseOne sobe UM poder, e não decide nada quando já está no teto: reescrito com o mesmo valor, o efeito viraria um
// fato a cada golpe de um bárbaro que já parou de crescer.
func (d *Decision) raiseOne(spec book.Activation, level int) error {
	amount, gained, err := d.cumulativeNow(spec.ID)
	if err != nil {
		return err
	}
	// O TETO É DO QUE SE GANHOU NA CENA, não do que está na poça agora: "você pode ganhar um máximo de PM temporários
	// por cena igual ao seu nível" (p45), e o bardo que ganhou 4 e gastou 4 não recomeça do zero. Para ataque e dano
	// as duas contagens andam iguais, porque nada as gasta.
	nextGained := book.CumulativeNext(*spec.Cumulative, gained, level)
	step := nextGained - gained
	if step <= 0 {
		return nil
	}
	mods := make([]StoredModifier, 0, len(spec.Cumulative.Targets))
	for _, target := range spec.Cumulative.Targets {
		mods = append(mods, StoredModifier{
			// SEM TIPO, e o livro é quem decide: a p42 não dá tipo a este bônus, e bônus sem tipo SOMA com os outros
			// (p105). Marcado `morale`, ele disputaria com o +3 da própria Fúria, e o maior venceria. E sem nota: a
			// linha da aba Efeitos já leva o nome do poder.
			Modifier: engine.Modifier{Target: target, Amount: amount + step, BonusType: "untyped"},
			Gained:   nextGained,
		})
	}
	if err := d.ApplyEffect(EffectLine{
		Source: "power", CatalogID: spec.ID, Scope: "scene", Modifiers: StoredModifiersJSON(mods),
	}); err != nil {
		return fmt.Errorf("subir o bônus cumulativo de %q para +%d: %w", spec.ID, amount+step, err)
	}
	return nil
}

// cumulativeNow é o que o efeito em curso guarda: quanto ele VALE agora e quanto já foi GANHO na cena, os dois zerados
// quando não há linha. Os valores saem do PRIMEIRO modificador porque todos os alvos do mesmo poder sobem juntos.
func (d *Decision) cumulativeNow(catalogID string) (amount, gained int, err error) {
	mods, err := d.sceneModifiersOf(catalogID)
	if err != nil || len(mods) == 0 {
		return 0, 0, err
	}
	return mods[0].Amount, mods[0].Gained, nil
}

// sceneModifiersOf são os modificadores do efeito de cena deste verbete, vazios quando a ficha não o tem.
func (d *Decision) sceneModifiersOf(catalogID string) ([]StoredModifier, error) {
	effects, err := d.sheet.ActiveEffects()
	if err != nil {
		return nil, fmt.Errorf("ler os efeitos da ficha %d: %w", d.sheet.ID, err)
	}
	for _, e := range effects {
		if e.Catalogid == catalogID && e.Scope == "scene" {
			return StoredModifiersOf(e.Modifiers), nil
		}
	}
	return nil, nil
}

// RecoverMana devolve ao poço o PM que os gatilhos da mesa dão a esta ficha: o Panache (p48) recupera 1 PM no acerto
// crítico ou ao reduzir um inimigo a 0 PV. RECUPERAR NÃO PASSA DO MÁXIMO: é PM que volta, e não PM temporário.
//
//	err := d.RecoverMana("criticalOrDrop")
func (d *Decision) RecoverMana(triggers ...string) error {
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	gain := 0
	for _, spec := range book.Activations() {
		if spec.Recovers != nil && slices.Contains(triggers, spec.Recovers.On) && OwnsActivation(dto, spec) {
			gain += spec.Recovers.Amount
		}
	}
	if gain == 0 {
		return nil
	}
	if _, err := d.ApplyToPools(&dto, func(pools Pools) (Pools, error) {
		pools.MpCurrent = min(pools.MpMax, pools.MpCurrent+int64(gain))
		return pools, nil
	}); err != nil {
		return fmt.Errorf("devolver %d PM a %s: %w", gain, dto.Name, err)
	}
	return nil
}

// ReceiveStolenMana é o lado do ladino no Roubo de Mana (p74): 1 PM temporário por dado do furtivo.
//
// OS ROUBOS SOMAM (decisão do dono): a reserva é uma só na cena, e cada roubo soma o dele ao que já está lá — contra
// criaturas diferentes, porque contra a mesma a cena já recusou (`live.MarkManaStolen`).
//
//	err := thief.ReceiveStolenMana(4)
func (d *Decision) ReceiveStolenMana(dice int) error {
	mods, err := d.sceneModifiersOf(ManaTheftPowerID)
	if err != nil {
		return err
	}
	already := TempPoolAmount(TempMpTarget, mods)
	return d.ReceiveTempPool("power", ManaTheftPowerID,
		book.PowerGrant{Kind: book.GrantTempMP, Scope: "scene"}, already+dice)
}

// LoseStolenMana é o lado da vítima: 1 PM por dado, se tiver. Sai do poço, e não da reserva temporária.
func (d *Decision) LoseStolenMana(dice int) error {
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	if _, err := d.ApplyToPools(&dto, func(pools Pools) (Pools, error) {
		pools.MpCurrent = max(0, pools.MpCurrent-int64(dice))
		return pools, nil
	}); err != nil {
		return fmt.Errorf("tirar %d PM de %s: %w", dice, dto.Name, err)
	}
	return nil
}
