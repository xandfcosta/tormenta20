package table

import (
	"fmt"
	"strings"

	"t20engine/domain/live"
)

// AS NOTIFICAÇÕES DO MESTRE (ver GLOSSARY, **notificações**, **pedido** e **sino**): o que cada pedido é para o
// navegador, que mostra o aviso quando a CHAVE dele muda, e o que o sino conta.

// attackRequestKey é a chave do ataque proposto, vazia quando ele não espera o mestre: o dano é rolado por quem
// atacou, e o ataque encerrado não pede mais nada. O estágio entra na chave porque julgar e confirmar são duas
// perguntas.
func attackRequestKey(a *attackProposal) string {
	if a == nil {
		return ""
	}
	switch a.Stage {
	case stageJudge, stageManeuver, stageConfirm:
		return a.Stage + ":" + a.Attacker + ":" + a.TargetEntryID
	}
	return ""
}

// moveRequestKey é a chave do movimento proposto: a peça, e não o caminho, para mais uma parada no mesmo
// movimento não reabrir o aviso que o mestre já viu.
func moveRequestKey(m *moveView) string {
	if m == nil || !m.Mine {
		return ""
	}
	return m.TokenID
}

// bleedingRequestKey é a chave do teste de quem sangra: o dado que o passo pede e a frase, que diz de quem é, ou nada
// quando só resta a frase. O dado sozinho seria o mesmo em duas vezes seguidas de quem sangra.
func bleedingRequestKey(b *bleedingView) string {
	if b == nil || !b.CanAnswer || b.Die == "" {
		return ""
	}
	return b.Die + ":" + b.Line
}

// bannerRequestKey é a chave do Estandarte: os cavaleiros que ainda o oferecem, e não os aliados que faltam,
// para entregar a um não reabrir o aviso.
func bannerRequestKey(bands []bannerBand) string {
	keys := make([]string, len(bands))
	for i, band := range bands {
		keys[i] = band.Done
	}
	return strings.Join(keys, " ")
}

// openMarksKey é a chave do Marcar: o que está aberto, para o aviso aparecer quando mais um abre e não a cada marca.
func openMarksKey(open []live.OpenTally) string {
	keys := make([]string, len(open))
	for i, o := range open {
		if o.Clock != nil {
			keys[i] = o.Clock.ID
		} else {
			keys[i] = o.Tests[0].ID
		}
	}
	return strings.Join(keys, " ")
}

// requestsWaiting é quantos pedidos esperam o mestre. O Marcar não entra: ele fica aberto a cena inteira, e o sino
// nunca voltaria a zero.
//
// Exemplo: um ataque para julgar e um movimento proposto dão 2.
func requestsWaiting(v View) int {
	waiting := 0
	for _, key := range []string{
		attackRequestKey(v.Attack), moveRequestKey(v.Board.Movement), bleedingRequestKey(v.Bleeding), bannerRequestKey(v.Banners),
	} {
		if key != "" {
			waiting++
		}
	}
	return waiting
}

// bellLabel é o nome do sino para quem não vê o número.
func bellLabel(waiting int) string {
	if waiting == 0 {
		return "Notificações: nada esperando"
	}
	return fmt.Sprintf("Notificações: %d esperando", waiting)
}
