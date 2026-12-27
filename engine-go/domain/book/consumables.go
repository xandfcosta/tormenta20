package book

import "t20engine/domain/catalog/transcript"

// Consumable é o que um item faz quando se usa: o ganho imediato, a poção, a dose, o veneno.
type Consumable struct {
	Scope   string         `json:"scope"`
	Instant *ImmediateGain `json:"instant"`
	// Modifiers é o que o item soma enquanto o efeito dura, gravado na linha do efeito ativo ao usá-lo. Fica na
	// forma do livro, e não na do motor, porque a forma do livro é a que o banco grava e relê.
	Modifiers []transcript.Modifier `json:"modifiers"`
	// OncePerDay é a porção que só faz efeito uma vez por dia: a segunda no mesmo dia é recusada.
	OncePerDay bool `json:"oncePerDay"`
	// Spell, Kind e Augment são a poção (p341) — a magia que o frasco contém,
	// como ela se ativa, e o aprimoramento que aquela linha da tabela compra.
	// A regra mora no `domain/catalog`, que é quem o motor lê.
	Spell   string `json:"spell"`
	Kind    string `json:"kind"`
	Augment string `json:"augment"`
	// Dose é o que o item faz na Injeção alquímica (p165), nula se ele não carrega.
	Dose *DoseEffect `json:"dose"`
	// Poison é o veneno (p161-162): a inoculação, o efeito e a CD; nulo no que não é veneno.
	Poison *PoisonEffect `json:"poison"`
	// MundaneCure é a cura MUNDANA (o bálsamo, p160), a que o Médico de Campo soma (p89).
	MundaneCure bool `json:"mundaneCure"`
	// Catalyst é o que o catalisador faz com a magia em que se gasta (p160-161), nulo no resto.
	Catalyst *CatalystEffect `json:"catalyst"`
}

// CatalystEffect é a melhora de uma conjuração. Quem a aplica é o `sheet.Catalyst`.
type CatalystEffect = transcript.CatalystEffect

// ImmediateGain é o PV/PM que um consumível devolve na hora. O `Dice` é a
// rolagem que a MESA faz — a ficha não rola por ninguém.
type ImmediateGain = transcript.InstantRecovery

type GainRoll = transcript.RecoveryDice

// PoisonEffect é o veneno (p161-162). A CD é de quem aplica, com a Inteligência (p161), e quem a
// escreve é a `sheet.WrittenPoison`; DcBonus é o que o próprio veneno soma a ela (a Beladona, +5).
type PoisonEffect = transcript.PoisonEffect
