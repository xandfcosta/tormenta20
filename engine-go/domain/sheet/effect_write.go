package sheet

import (
	"errors"
	"fmt"
	"slices"

	"t20engine/domain/engine"
)

// OS GESTOS DOS EFEITOS ATIVOS decidem aqui o fato, sobre a ficha da decisão, sem gravar.

// EffectLine é o efeito que um gesto põe na ficha: de onde vem, o verbete, a duração e os modificadores na grafia
// da coluna.
type EffectLine struct {
	Source, CatalogID, Scope, Modifiers string
}

// ErrEffectAlreadyOpen é a recusa do efeito que só se abre uma vez e que a ficha já tem, com o mesmo verbete e a
// mesma duração.
var ErrEffectAlreadyOpen = errors.New("a ficha já tem este efeito com esta duração")

// ApplyEffect põe o efeito na ficha, ou reescreve a fonte e os modificadores do que ela já tem com o mesmo verbete e
// a mesma duração — a chave única da tabela: reentrar na mesma Fúria reescreve a poça dela, em vez de abrir outra. O
// efeito novo ganha um id da decisão, e a gravação (`character.RecordDecision`) o troca pelo da tabela, que só se cunha dentro
// da transação.
//
//	err := d.ApplyEffect(sheet.EffectLine{Source: "power", CatalogID: spec.ID, Scope: "scene", Modifiers: m})
func (d *Decision) ApplyEffect(line EffectLine) error {
	applied, err := appliedEffect(d.sheet, line, true)
	if err != nil {
		return err
	}
	if applied.Effect.ID == 0 {
		applied.Effect.ID, applied.Effect.CreatedAt = d.newID(), d.at
	}
	return d.add(applied)
}

// appliedEffect é o fato de pôr o efeito na ficha refeita: o que já está com o mesmo verbete e a mesma duração
// se reescreve, guardando o id e a hora dele, ou recusa quando `rewrite` é falso.
func appliedEffect(state *CharacterState, line EffectLine, rewrite bool) (EffectApplied, error) {
	row := EffectRow{Source: line.Source, CatalogID: line.CatalogID, Scope: line.Scope, Modifiers: line.Modifiers}
	if at := slices.IndexFunc(state.Effects, func(e ActiveEffect) bool {
		return e.CatalogID == line.CatalogID && e.Scope == line.Scope
	}); at >= 0 {
		if !rewrite {
			return EffectApplied{}, ErrEffectAlreadyOpen
		}
		row.ID, row.CreatedAt = state.Effects[at].ID, state.Effects[at].CreatedAt
	}
	return EffectApplied{Effect: row}, nil
}

// SetEffectCharges decide as cargas que a magia em vigor ainda tem, e recusa o efeito que a ficha não tem: o id
// vem do endereço, e as cargas de outra ficha não se gravam por esta.
//
//	err := d.SetEffectCharges(41, 2)
func (d *Decision) SetEffectCharges(effectID, remaining int64) error {
	if !slices.ContainsFunc(d.sheet.Effects, func(e ActiveEffect) bool { return e.ID == effectID }) {
		return fmt.Errorf("o efeito %d não está na ficha %d, e as cargas dele não se gravam por ela", effectID, d.sheet.ID)
	}
	return d.add(EffectChargesSet{EffectID: effectID, Remaining: remaining})
}

// EndEffectsOf decide o fim dos efeitos dos verbetes, em qualquer duração, num fato só.
func (d *Decision) EndEffectsOf(catalogIDs ...string) error {
	return d.endEffects(d.sheet.effectIDsWhere(func(e ActiveEffect) bool {
		return slices.Contains(catalogIDs, e.CatalogID)
	}))
}

// EndEffects tira da ficha os efeitos `ids`, e recusa o que ela não tem: o id vem do endereço, que se escreve à
// mão, e o efeito de outra ficha não sai por esta. O efeito já encerrado também é recusado, pela mesma frase —
// daqui não se distingue um do outro sem ler a tabela, e ler a tabela é o que a decisão não faz.
func (d *Decision) EndEffects(ids ...int64) error {
	for _, id := range ids {
		if !slices.ContainsFunc(d.sheet.Effects, func(e ActiveEffect) bool { return e.ID == id }) {
			return fmt.Errorf("o efeito %d não é desta ficha", id)
		}
	}
	return d.endEffects(ids)
}

// endEffects acrescenta o fim dos efeitos `ids`, que estão na ficha, com a montaria que um deles mantinha.
func (d *Decision) endEffects(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	return d.add(endingFacts(d.sheet, ids, EffectsEnded{IDs: ids})...)
}

// ExpireEffects decide o fim dos efeitos cuja duração acabou — a vez, a cena, o dia — num fato só, com a
// montaria que um deles mantinha.
//
//	err := decision.ExpireEffects("scene", "day") // o descanso
func (d *Decision) ExpireEffects(scopes ...string) error {
	ids := d.sheet.effectIDsWhere(func(e ActiveEffect) bool { return slices.Contains(scopes, e.Scope) })
	if len(ids) == 0 {
		return nil
	}
	return d.add(endingFacts(d.sheet, ids, EffectsExpired{Scopes: scopes, IDs: ids})...)
}

// effectIDsWhere são os ids dos efeitos em curso que `keep` aponta.
func (s *CharacterState) effectIDsWhere(keep func(ActiveEffect) bool) []int64 {
	var ids []int64
	for _, e := range s.Effects {
		if keep(e) {
			ids = append(ids, e.ID)
		}
	}
	return ids
}

// endingFacts são os fatos de tirar os efeitos `ids`: o fim deles e, antes, a descida da montaria, a volta dos parceiros
// passados e o interruptor que só eles tinham.
func endingFacts(state *CharacterState, ids []int64, gone characterFact) []characterFact {
	var facts []characterFact
	riding := state.Riding
	if riding != nil && riding.PresenceEffectID != nil && slices.Contains(ids, *riding.PresenceEffectID) {
		facts = append(facts, Dismounted{})
	}
	if loans := state.loansWhere(func(l engine.PartnerLoan) bool { return slices.Contains(ids, l.EffectID) }); len(loans) > 0 {
		facts = append(facts, PartnersReturned{LoanIDs: loans})
	}
	for _, key := range switchesOnlyOf(state, ids) {
		facts = append(facts, ConditionalTurnedOff{Conditional: key})
	}
	return append(facts, gone)
}

// switchesOnlyOf são os interruptores ligados que só os efeitos `ids` oferecem: sem eles o interruptor some da tela, e
// ligado ele faria a mesma magia aplicada de novo já nascer somando. O que outro efeito em vigor ainda usa não entra.
func switchesOnlyOf(state *CharacterState, ids []int64) []string {
	var ending, staying []string
	for _, effect := range state.Effects {
		if slices.Contains(ids, effect.ID) {
			ending = append(ending, effect.switches()...)
		} else {
			staying = append(staying, effect.switches()...)
		}
	}
	var only []string
	for _, key := range state.Conditionals {
		if slices.Contains(ending, key) && !slices.Contains(staying, key) {
			only = append(only, key)
		}
	}
	return only
}

// switches são as chaves dos interruptores que os modificadores do efeito esperam.
func (e ActiveEffect) switches() []string {
	var keys []string
	for _, m := range StoredModifiersOf(e.Modifiers) {
		if m.Condition != nil && m.Condition.C == "flagOn" {
			keys = append(keys, engine.FlagGroupID(m.Condition.Flag))
		}
	}
	return keys
}
