package sheet

import (
	"encoding/json"

	"t20engine/domain/engine"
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
	// Catalyst é o id do catalisador que a conjuração gastou, vazio sem ele.
	Catalyst string
	// Charges são as cargas com que a conjuração abre a magia que as conta; zero na que não conta.
	Charges int
	// Partners são os parceiros que a conjuração traz, somados aos que a linha já tem; na sustentada, no lugar deles.
	Partners []engine.EffectPartner
}

// SpellEffectApplied é o fato do efeito da magia `spellID` sobre os efeitos da ficha.
//
// A ficha tem UMA linha por magia. O gesto mais recente diz a duração, e os modificadores gravados ficam quando ele
// não traz nenhum: o Conjurar não apaga o bônus que o Aplicar gravou, em qualquer ordem. A linha que já tem a
// duração pedida é a escolhida; senão, a mais antiga da magia. Isso também evita a chave única (personagem,
// magia, duração) da tabela quando uma ficha gravada antes desta regra ainda tem duas. A linha nova sai sem id.
//
// A magia que traz PARCEIRO só reescreve a linha da mesma duração: o parceiro do dia conjurado depois do permanente
// abre outra, e não encurta o que já estava. Conjurar de novo a SUSTENTADA troca os parceiros dela, porque só se
// sustenta uma magia por vez (p227).
func SpellEffectApplied(
	effects []ActiveEffect, spellID string, w SpellEffectWrite,
) (EffectApplied, error) {
	var found *ActiveEffect
	for i, e := range effects {
		if e.CatalogID != spellID || len(w.Partners) > 0 && e.Scope != w.Scope {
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
			ID: found.ID, Source: found.Source, CatalogID: found.CatalogID, Scope: w.Scope, Modifiers: found.Modifiers,
			CreatedAt: found.CreatedAt,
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
		if w.Catalyst != "" {
			applied.Catalyst = &w.Catalyst
		}
	}
	if len(w.Partners) > 0 {
		var kept []engine.EffectPartner
		if found != nil {
			kept = found.Partners
		}
		applied.Partners = withPartners(kept, w.Partners)
		if sustained(w.Scope) {
			applied.Partners = applied.Partners[len(kept):]
		}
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
	applied, err := SpellEffectApplied(d.sheet.Effects, spellID, w)
	if err != nil {
		return 0, err
	}
	if applied.Effect.ID == 0 {
		applied.Effect.ID, applied.Effect.CreatedAt = d.newID(), d.at
	}
	if err := d.dismountTheReplaced(applied); err != nil {
		return 0, err
	}
	return applied.Effect.ID, d.add(applied)
}
