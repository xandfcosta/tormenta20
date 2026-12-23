package live

import (
	"context"
	"encoding/json"
)

// A PORTA DA FICHA (ALE-254).
//
// O regime precisa escrever PV e PM de um personagem — é a ALE-122, "o PV do
// rastreador É o PV da ficha". Mas as REGRAS dessa escrita são da ficha e não
// daqui: a ordem do dano do livro, os pools temporários, o teto de cada vital.
// Quando o `live/` foi extraído, o compilador apontou isso em três métodos de
// uma vez, e a resposta certa não era arrastar as regras da ficha para cá.
//
// Então o regime declara o que PRECISA e não sabe quem entrega. Hoje quem
// implementa é o `api/`; quando o contexto `ficha` nascer, ele assume sem que
// uma linha daqui mude — que é o ponto inteiro de a porta ser declarada do lado
// de quem chama.
//
// As duas operações são distintas de propósito e a distinção é do livro:
// DELTA é uma pancada ou uma cura e passa pelos pools temporários; ABSOLUTO é
// uma afirmação sobre o total e não drena pool nenhum. Uma porta só, com um
// sinal de "é dano?", convidaria a confundir as duas — que foi o defeito que a
// ALE-122 registrou.
type SheetVitals interface {
	// ApplyDelta move PV/PM por uma diferença, e `nonLethal` diz quanto da
	// PERDA não conta para sangrar nem para morrer (p236). Zero no caso comum —
	// só a arma Piedosa e os oito irmãos dela produzem dano não letal.
	//
	// Devolve os dois valores que a
	// entrada da fila deve espelhar, INCLUSIVE o que não mudou: espelhar só o
	// que mudou faria o rastreador mostrar um número que a ficha não tem.
	ApplyDelta(ctx context.Context, charID int64, hpDelta, mpDelta *int64, nonLethal int64) (*int64, *int64, error)

	// SpendMana cobra PM de um GASTO da mesa, drenando a poça temporária antes do poço (p106).
	//
	// SEPARADA DO `ApplyDelta`, e a divisa é entre GASTAR e CORRIGIR: o ±PM do
	// rastreador e o da ficha são correção — o mestre acertando um número que
	// ficou errado — e mexem no poço de verdade (decisão do dono). Drenar a
	// poça com eles faria "−5" não fazer o que ele quer, e a poça sumiria sem
	// ninguém ter conjurado nada.
	//
	// Devolve os dois vitais para a linha da fila espelhar, como as irmãs.
	SpendMana(ctx context.Context, charID int64, amount int) (*int64, *int64, error)

	// SpendManaKeepingReceipt é o mesmo gasto, com o recibo de onde cada ponto saiu. O
	// regime só guarda o recibo: as poças são da ficha, e quem o lê é o `GiveManaBack`.
	SpendManaKeepingReceipt(ctx context.Context, charID int64, amount int) (*int64, *int64, json.RawMessage, error)

	// GiveManaBack desfaz o gasto do recibo, ponto a ponto, de volta de onde ele saiu.
	GiveManaBack(ctx context.Context, charID int64, receipt json.RawMessage) (*int64, *int64, error)

	// LoseHitPointsKeepingReceipt tira PV pela ordem do livro — os temporários primeiro (p106) — e devolve
	// o recibo de onde cada ponto saiu: o PV do gasto da Tumular, que o cancelamento do golpe desfaz.
	LoseHitPointsKeepingReceipt(ctx context.Context, charID int64, amount int) (*int64, *int64, json.RawMessage, error)

	// GiveHitPointsBack desfaz a perda do recibo, ponto a ponto, de volta de onde ela saiu.
	GiveHitPointsBack(ctx context.Context, charID int64, receipt json.RawMessage) (*int64, *int64, error)

	// ApplyAbsolute grava PV/PM totais. Não drena pool temporário.
	ApplyAbsolute(ctx context.Context, charID int64, hpCurrent, mpCurrent *int64) (*int64, *int64, error)

	// PoolsOf devolve o poço de cada personagem pedido, para a fila refrescar os
	// máximos de quem subiu de nível no meio da sessão.
	//
	// Ela entrou na porta quando o máximo deixou de ser coluna e passou a ser
	// DERIVADO do catálogo (ALE-355): a fila lia `hpMax` direto do banco, que era
	// leitura de coluna e não de regra, e não é mais. Quem não existe mais não
	// aparece no mapa — a lista de ids vem de uma fila onde uma ficha pode ter
	// sido apagada.
	//
	// Em LOTE e não uma por uma porque ela roda a cada desenho da Mesa.
	PoolsOf(ctx context.Context, charIDs []int64) (map[int64]VitalPool, error)
}

// SheetTurnEffects é a porta do que a VEZ precisa da ficha: o que o giro muda nela, pelas fichas do gesto
// (`OpenSheets`), e o que o teste de quem sangra lê e tira.
//
// SEPARADA da `SheetVitals` porque muda por outra razão: aquela é o poço de
// PV/PM, esta é o que o turno faz com efeito. O mesmo adaptador cumpre as duas
// — quem as separa é o motivo de mudar, não o número de structs.
type SheetTurnEffects interface {
	// OpenSheets abre as fichas de um gesto, vazias: cada uma se refaz na primeira pergunta sobre ela.
	OpenSheets() GestureSheets
	// ConditionsOf devolve as condições ligadas na ficha. O instante de quem
	// age sai delas — o inconsciente não reage, o atordoado não age.
	ConditionsOf(ctx context.Context, charID int64) ([]string, error)
	// ConstitutionOf é o total de Constituição da ficha computada — o que se
	// soma ao d20 do teste de quem sangra (p236).
	ConstitutionOf(ctx context.Context, charID int64) (int, error)
	// StabilizeBleeding tira a condição Sangrando: passou no teste, ou foi
	// estabilizado (p236).
	StabilizeBleeding(ctx context.Context, charID int64) error
}

// GestureSheets são as FICHAS DO GESTO (ver GLOSSARY): as que um gesto da mesa muda, abertas fora da transação. Cada
// passo decide sobre elas sem gravar, e o passo seguinte já as vê como ficaram; o `Record` grava tudo de uma vez,
// na transação do gesto. A decisão que se repete abre outras, porque estas são sobre a ficha que andou.
//
//	sheets := port.OpenSheets()
//	if err := sheets.ExpireTurnEffects(ctx, 7); err != nil { … }
//	err := gestureTx.Do(ctx, "passar a vez", func(ctx context.Context) error { return sheets.Record(ctx) })
type GestureSheets interface {
	// ExpireTurnEffects derruba os efeitos que duravam UMA VEZ — o "1 turno"
	// do Escudo da Fé (p192).
	ExpireTurnEffects(ctx context.Context, charID int64) error
	// ExpireOwnTurnEffects derruba o que durava "até o seu próximo turno" — a
	// guarda aberta da investida (p235). Chamado só para quem ENTRA na vez.
	ExpireOwnTurnEffects(ctx context.Context, charID int64) error
	// SustainedOf lista os efeitos SUSTENTADOS da ficha, do mais antigo para o
	// mais novo. A ordem é a de pagamento quando o mana não cobre todos.
	SustainedOf(ctx context.Context, charID int64) ([]SustainedEffect, error)
	// EndSustained derruba um efeito que não foi pago.
	EndSustained(ctx context.Context, charID int64, catalogID string) error
	// PoolOf é o poço da ficha como ela está no gesto.
	PoolOf(ctx context.Context, charID int64) (VitalPool, error)
	// SpendMana cobra a manutenção (p227), pela ordem do gasto (`SheetVitals.SpendMana`), e devolve os dois vitais
	// para a linha da fila espelhar.
	SpendMana(ctx context.Context, charID int64, amount int) (*int64, *int64, error)
	// GainsFirstTurnMovement diz se a ficha ganha uma ação de movimento extra no
	// primeiro turno de cada combate — Reflexos de Combate (p129).
	GainsFirstTurnMovement(ctx context.Context, charID int64) (bool, error)
	// ConditionsOf são as condições da ficha como ela está no gesto: é delas que saem o turno de uma ação só do
	// enjoado e o sangramento (p236).
	ConditionsOf(ctx context.Context, charID int64) ([]string, error)
	// Record grava o que o gesto decidiu em cada ficha, dentro da transação dele, e avisa quem as tem abertas. A
	// ficha que andou desde a decisão recusa com o erro da linha do tempo que andou, e o gesto decide de novo.
	Record(ctx context.Context) error
}

// SustainedEffect é um efeito que cobra mana por turno, como o regime precisa
// dele: o id para derrubar, e o NOME para a mesa ler qual caiu.
type SustainedEffect struct {
	CatalogID string
	Label     string
}

// VitalPool é o par máximo/atual de um personagem, como o regime precisa dele.
//
// O regime tem o seu porque não pode conhecer o `sheet.Pools`: quem cumpre a
// porta traduz. São os mesmos quatro números, e a tradução é uma linha — o preço
// de o regime não importar a ficha (ver o `boundary_test.go`).
type VitalPool struct {
	HpMax     int64
	HpCurrent int64
	MpMax     int64
	MpCurrent int64
	// TempMp é a POÇA de PM temporário, parcela à parte do `MpCurrent` porque
	// ela pode passar do máximo (p106).
	TempMp int64
}

// ManaAvailable é quanto de PM este combatente pode pagar agora: o poço mais a
// poça. Quem decide se a manutenção de uma sustentada cabe pergunta por aqui.
func (p VitalPool) ManaAvailable() int64 { return p.MpCurrent + p.TempMp }
