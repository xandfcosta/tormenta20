package sheet

import (
	"encoding/json"

	"t20engine/domain/engine"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// SpellEffectWrite é o que um gesto pede ao efeito da magia na ficha (ver GLOSSARY, **efeito da magia**).
type SpellEffectWrite struct {
	// Scope é a duração que o gesto dá, na grafia da coluna: a da conjuração no Conjurar, a escolhida no Aplicar.
	Scope string
	// Modifiers é o bônus que o Aplicar traz; nil mantém o que a linha já tem, e a linha nova abre sem nenhum.
	Modifiers []engine.Modifier
	// Cast é o Conjurar desta ficha, que grava junto os aprimoramentos escolhidos (Augments): é a marca de que a
	// ficha sustenta a linha (`EffectDTO.Sustaining`), e o que o dado da vez e a ação da magia leem.
	Cast     bool
	Augments []AugmentPick
	// Charges são as cargas com que a conjuração abre a magia que as conta; zero na que não conta.
	Charges int
}

// SpellEffectApplied é o fato do efeito da magia `spellID` sobre os efeitos da ficha.
//
// A ficha tem UMA linha por magia. O gesto mais recente diz a duração, e os modificadores gravados ficam quando ele
// não traz nenhum: o Conjurar não apaga o bônus que o Aplicar gravou, em qualquer ordem. A linha que já tem a
// duração pedida é a escolhida; senão, a mais antiga da magia. Isso também evita a chave única (personagem,
// magia, duração) da tabela quando uma ficha gravada antes desta regra ainda tem duas. A linha nova sai sem id.
func SpellEffectApplied(
	effects []sqlcgen.ListActiveEffectsByCharacterRow, spellID string, w SpellEffectWrite,
) (EffectApplied, error) {
	var found *sqlcgen.ListActiveEffectsByCharacterRow
	for i, e := range effects {
		if e.Catalogid != spellID {
			continue
		}
		if found == nil || e.Scope == w.Scope {
			found = &effects[i]
		}
		if e.Scope == w.Scope {
			break
		}
	}
	applied := EffectApplied{Effect: EffectRow{
		Source: "spell", CatalogID: spellID, Scope: w.Scope, Modifiers: ModifiersColumn(w.Modifiers),
	}}
	if found != nil {
		applied.Effect = EffectRow{
			ID: found.ID, Source: found.Source, CatalogID: found.Catalogid, Scope: w.Scope, Modifiers: found.Modifiers,
			CreatedAt: found.Createdat,
		}
		if w.Modifiers != nil {
			applied.Effect.Modifiers = ModifiersColumn(w.Modifiers)
		}
	}
	if w.Cast {
		augments := w.Augments
		if augments == nil {
			augments = []AugmentPick{}
		}
		written, err := json.Marshal(augments)
		if err != nil {
			return applied, err
		}
		picked := string(written)
		applied.Augments = &picked
	}
	if w.Charges > 0 {
		charges := int64(w.Charges)
		applied.Charges = &charges
	}
	return applied, nil
}

// ApplySpellEffect é o efeito da magia sobre a decisão do comando, sem gravar, e devolve o id da linha: o da que já
// existia, ou o id da decisão da nova (`RecordedID` dá o da tabela).
func (d *Decision) ApplySpellEffect(spellID string, w SpellEffectWrite) (int64, error) {
	effects, err := d.sheet.ActiveEffects()
	if err != nil {
		return 0, err
	}
	applied, err := SpellEffectApplied(effects, spellID, w)
	if err != nil {
		return 0, err
	}
	if applied.Effect.ID == 0 {
		applied.Effect.ID, applied.Effect.CreatedAt = d.newID(), dbvalue.NowISO()
	}
	return applied.Effect.ID, d.add(applied)
}
