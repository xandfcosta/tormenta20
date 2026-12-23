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
// O QUE UM GESTO MUDA NA FICHA passa pelas fichas do gesto (`GestureSheets`); o resto daqui é leitura.
type SheetPort interface {
	// OpenSheets abre as fichas de um gesto, vazias: cada uma se refaz na primeira pergunta sobre ela.
	OpenSheets() GestureSheets
	// PoolsOf devolve o poço de cada personagem pedido, para a fila mostrar o PV e o PM de quem tem ficha. Quem não
	// existe mais não aparece no mapa — a lista de ids vem de uma fila onde uma ficha pode ter sido apagada.
	//
	// Em LOTE e não uma por uma porque ela roda a cada desenho da Mesa.
	PoolsOf(ctx context.Context, charIDs []int64) (map[int64]VitalPool, error)
	// ConditionsOf devolve as condições ligadas na ficha. O instante de quem
	// age sai delas — o inconsciente não reage, o atordoado não age.
	ConditionsOf(ctx context.Context, charID int64) ([]string, error)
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
	// PoolOf é o poço da ficha como ela está no gesto, com o que os passos anteriores já decidiram.
	PoolOf(ctx context.Context, charID int64) (VitalPool, error)
	// SpendMana cobra PM de um GASTO da mesa — a manutenção (p227), o golpe, o disparo —, drenando a poça temporária
	// antes do poço (p106), e devolve o recibo de onde cada ponto saiu. A sessão só guarda o recibo: as poças são da
	// ficha, e quem o lê é o `GiveManaBack`.
	//
	// SEPARADA do `ShiftVitals`, e a divisa é entre GASTAR e CORRIGIR: o ±PM do rastreador e o da ficha são correção
	// — o mestre acertando um número que ficou errado — e mexem no poço de verdade (decisão do dono). Drenar a poça
	// com eles faria "−5" não fazer o que ele quer, e a poça sumiria sem ninguém ter conjurado nada.
	SpendMana(ctx context.Context, charID int64, amount int) (json.RawMessage, error)
	// GiveManaBack desfaz o gasto do recibo, ponto a ponto, de volta de onde ele saiu.
	GiveManaBack(ctx context.Context, charID int64, receipt json.RawMessage) error
	// LoseHitPoints tira PV pela ordem do livro — os temporários primeiro (p106) — e devolve o recibo de onde cada
	// ponto saiu: o PV do gasto da Tumular, que o cancelamento do golpe desfaz pelo `GiveHitPointsBack`.
	LoseHitPoints(ctx context.Context, charID int64, amount int) (json.RawMessage, error)
	GiveHitPointsBack(ctx context.Context, charID int64, receipt json.RawMessage) error
	// SpendDose gasta uma dose do preparado `catalogID` da arma, e diz se havia uma. ReturnDose a devolve; a arma que
	// não está mais lá para recebê-la não muda nada (p165).
	SpendDose(ctx context.Context, charID, weaponID int64, catalogID string) (bool, error)
	ReturnDose(ctx context.Context, charID, weaponID int64, catalogID string) error
	// TurnConditionalOn liga o interruptor `key` da ficha.
	TurnConditionalOn(ctx context.Context, charID int64, key string) error
	// RerollOfferOf é o "rolar de novo" `key` que a ficha tem para um teste da perícia, com o PM conferido; a recusa
	// diz o que faltou.
	RerollOfferOf(ctx context.Context, charID int64, skill, key string) (RerollOffer, error)
	// IsGone diz que a ficha foi apagada: a linha da fila e o golpe em aberto sobrevivem a ela.
	IsGone(ctx context.Context, charID int64) (bool, error)
	// Touch marca a ficha como mudada mesmo sem decisão sobre ela: a proposta de ataque muda o que as Ações dela
	// mostram, e a ficha aberta só se redesenha quando o carimbo anda.
	Touch(charID int64)
	// OwnsPower diz se a ficha tem o poder.
	OwnsPower(ctx context.Context, charID int64, powerID string) (bool, error)
	// OpenTheGuards abre a guarda que a investida deixa (p235), e a do Golpe Imprudente (p77) quando `impulsive`.
	OpenTheGuards(ctx context.Context, charID int64, charge string, impulsive bool) error
	// FireTriggers dá à ficha o que os poderes dela ganham com o que aconteceu no golpe: o bônus cumulativo (p42) e o
	// PM que volta (p48). `atProposal` são as posturas que ela tinha quando o golpe foi proposto.
	FireTriggers(ctx context.Context, charID int64, atProposal []string, triggers ...string) error
	// StealMana é o Roubo de Mana (p74): um PM temporário por dado ao ladino, e um PM por dado a menos na vítima,
	// que é nula quando atrás do alvo não há ficha.
	StealMana(ctx context.Context, thief int64, victim *int64, dice int) error
	// GainsFirstTurnMovement diz se a ficha ganha uma ação de movimento extra no
	// primeiro turno de cada combate — Reflexos de Combate (p129).
	GainsFirstTurnMovement(ctx context.Context, charID int64) (bool, error)
	// ConditionsOf são as condições da ficha como ela está no gesto: é delas que saem o turno de uma ação só do
	// enjoado e o sangramento (p236).
	ConditionsOf(ctx context.Context, charID int64) ([]string, error)
	// ShiftVitals move PV/PM por uma diferença, e SetVitals os fixa num total.
	//
	// A distinção é do livro: a diferença é uma pancada ou uma cura, e o dano drena os PV temporários; o total é uma
	// afirmação sobre o número, e não drena poça nenhuma. `nonLethal` diz quanto da PERDA não conta para sangrar nem
	// para morrer (p236), e é zero no caso comum.
	ShiftVitals(ctx context.Context, charID int64, hpDelta, mpDelta *int64, nonLethal int64) error
	SetVitals(ctx context.Context, charID int64, hpCurrent, mpCurrent *int64) error
	// ConstitutionOf é o total de Constituição da ficha computada — o que se
	// soma ao d20 do teste de quem sangra (p236).
	ConstitutionOf(ctx context.Context, charID int64) (int, error)
	// StabilizeBleeding tira a condição Sangrando: passou no teste, ou foi
	// estabilizado (p236).
	StabilizeBleeding(ctx context.Context, charID int64) error
	// Record grava o que o gesto decidiu em cada ficha, dentro da transação dele, e avisa quem as tem abertas. A
	// ficha que andou desde a decisão recusa com o erro da linha do tempo que andou, e o gesto decide de novo.
	Record(ctx context.Context) error
}

// RerollOffer é um "rolar de novo" da ficha (p226), como o regime precisa dele. `NaturalFrom` é o "11 ou mais vale 20
// natural" da Sorte de Nimb (p48), zero nos outros.
type RerollOffer struct {
	Name        string
	PM, Bonus   int
	NaturalFrom int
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
