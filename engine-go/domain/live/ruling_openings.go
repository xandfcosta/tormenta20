package live

// O QUE A DECISÃO DO MESTRE ABRE.
//
// Um gesto pode depender do desfecho de outro: o ataque extra vem de agredir (p25), a derrubada do Lutador de
// Chão vem do agarrar que venceu (p77), o agarrar da Mão na Boca vem do golpe furtivo que acertou (p74). Nada
// disso se rola antes de valer a condição — e quem diz o desfecho é o mestre. Por isso o que abre mora num lugar
// só, lido da decisão gravada na proposta, e não em cada gesto que encerra o golpe.
//
// A decisão chega por três portas — o erro do golpe, o ✓ do acerto e o Sucesso ou a Falha da manobra —, e as três
// pedem `WhatTheRulingOpens`.

// WhatTheRulingOpens decide o que abre na vez a decisão sobre este golpe, se a vez ainda é a do turno em que ele
// nasceu:
//
//   - o ataque extra (p25), o adicional do estilo (p125) e o ataque pago, que vêm de QUALQUER resposta a agredir —
//     errar não desfaz o agredir;
//   - a manobra em seguida armada no gesto (`PendingAttack.FollowUps`), quando a decisão é a que ela pede.
//
// Fato: `ExtraStrikeOpened`, `FollowUpOpened`.
func WhatTheRulingOpens(st *SessionRuntimeState, attack PendingAttack) ([]SessionFact, error) {
	if !PaidInThisTurn(st, attack) {
		return nil, nil
	}
	var opened []SessionFact
	if attack.OpensExtra {
		opened = append(opened, ExtraStrikeOpened{
			EntryID: attack.AttackerEntryID, Barred: attack.NaturalSource, Unarmed: attack.OpensUnarmed,
			Style: attack.OpensStyle, StyleItem: attack.StyleItem,
		})
	}
	if attack.TargetEntryID == "" {
		return opened, nil
	}
	for _, armed := range attack.FollowUps {
		if RulingOpens(attack.Ruling, armed.On) {
			open := OpenFollowUp{FollowUp: armed, EntryID: attack.AttackerEntryID, TargetID: attack.TargetEntryID}
			return append(opened, FollowUpOpened{Open: open}), nil
		}
	}
	return opened, nil
}

// PaidInThisTurn diz se a proposta nasceu neste turno. Na vez de outra pessoa, ou na rodada seguinte, a vez que
// volta já é outro turno.
func PaidInThisTurn(st *SessionRuntimeState, attack PendingAttack) bool {
	paid := attack.Paid
	onTurn := st.EntryOnTurn()
	return paid != nil && st.CountsRounds() && onTurn != nil && onTurn.ID == attack.AttackerEntryID &&
		st.Scene.Number == paid.Scene && st.Round == paid.Round
}
