package sheet

import (
	"errors"
	"fmt"
	"slices"

	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// OS GESTOS DOS EFEITOS ATIVOS decidem aqui o fato, lendo a ficha pela transação do gesto, e a mudança de linha
// dele é a única escrita das tabelas dos efeitos.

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
		applied.Effect.ID, applied.Effect.CreatedAt = d.newID(), dbvalue.NowISO()
	}
	return d.add(applied)
}

// appliedEffect é o fato de pôr o efeito na ficha refeita: o que já está com o mesmo verbete e a mesma duração
// se reescreve, guardando o id e a hora dele, ou recusa quando `rewrite` é falso.
func appliedEffect(state *CharacterState, line EffectLine, rewrite bool) (EffectApplied, error) {
	effects, err := state.ActiveEffects()
	if err != nil {
		return EffectApplied{}, err
	}
	row := EffectRow{Source: line.Source, CatalogID: line.CatalogID, Scope: line.Scope, Modifiers: line.Modifiers}
	if at := slices.IndexFunc(effects, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool {
		return e.Catalogid == line.CatalogID && e.Scope == line.Scope
	}); at >= 0 {
		if !rewrite {
			return EffectApplied{}, ErrEffectAlreadyOpen
		}
		row.ID, row.CreatedAt = effects[at].ID, effects[at].Createdat
	}
	return EffectApplied{Effect: row}, nil
}

// SetEffectCharges decide as cargas que a magia em vigor ainda tem, e recusa o efeito que a ficha não tem: o id
// vem do endereço, e as cargas de outra ficha não se gravam por esta.
//
//	err := d.SetEffectCharges(41, 2)
func (d *Decision) SetEffectCharges(effectID, remaining int64) error {
	effects, err := d.sheet.ActiveEffects()
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(effects, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool { return e.ID == effectID }) {
		return fmt.Errorf("o efeito %d não está na ficha %d, e as cargas dele não se gravam por ela", effectID, d.sheet.ID)
	}
	return d.add(EffectChargesSet{EffectID: effectID, Remaining: remaining})
}

// EndEffectsOf decide o fim dos efeitos dos verbetes, em qualquer duração, num fato só.
func (d *Decision) EndEffectsOf(catalogIDs ...string) error {
	ids, err := effectIDsWhere(d.sheet, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool {
		return slices.Contains(catalogIDs, e.Catalogid)
	})
	if err != nil {
		return err
	}
	return d.endEffects(ids)
}

// EndEffects tira da ficha os efeitos `ids`, e recusa o que ela não tem: o id vem do endereço, que se escreve à
// mão, e o efeito de outra ficha não sai por esta. O efeito já encerrado também é recusado, pela mesma frase —
// daqui não se distingue um do outro sem ler a tabela, e ler a tabela é o que a decisão não faz.
func (d *Decision) EndEffects(ids ...int64) error {
	effects, err := d.sheet.ActiveEffects()
	if err != nil {
		return err
	}
	for _, id := range ids {
		if !slices.ContainsFunc(effects, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool { return e.ID == id }) {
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
	facts, err := endingFacts(d.sheet, ids, EffectsEnded{IDs: ids})
	if err != nil {
		return err
	}
	return d.add(facts...)
}

// ExpireEffects decide o fim dos efeitos cuja duração acabou — a vez, a cena, o dia — num fato só, com a
// montaria que um deles mantinha.
//
//	err := decision.ExpireEffects("scene", "day") // o descanso
func (d *Decision) ExpireEffects(scopes ...string) error {
	ids, err := effectIDsWhere(d.sheet, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool {
		return slices.Contains(scopes, e.Scope)
	})
	if err != nil || len(ids) == 0 {
		return err
	}
	facts, err := endingFacts(d.sheet, ids, EffectsExpired{Scopes: scopes, IDs: ids})
	if err != nil {
		return err
	}
	return d.add(facts...)
}

func effectIDsWhere(state *CharacterState, keep func(sqlcgen.ListActiveEffectsByCharacterRow) bool) ([]int64, error) {
	effects, err := state.ActiveEffects()
	if err != nil {
		return nil, err
	}
	var ids []int64
	for _, e := range effects {
		if keep(e) {
			ids = append(ids, e.ID)
		}
	}
	return ids, nil
}

// endingFacts são os fatos de tirar os efeitos `ids`: o fim deles e, se um deles mantinha a montaria chamada, a
// descida dela antes.
func endingFacts(state *CharacterState, ids []int64, gone characterFact) ([]characterFact, error) {
	riding, err := state.Riding()
	if err != nil {
		return nil, err
	}
	if len(riding) > 0 && riding[0].Presenceeffectid.Valid && slices.Contains(ids, riding[0].Presenceeffectid.Int64) {
		return []characterFact{Dismounted{}, gone}, nil
	}
	return []characterFact{gone}, nil
}
