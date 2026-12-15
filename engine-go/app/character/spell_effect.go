package character

import (
	"context"
	"encoding/json"
	"fmt"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// spellEffectWrite é o que um gesto pede ao efeito da magia na ficha (ver GLOSSARY, **efeito da magia**).
type spellEffectWrite struct {
	// Scope é a duração que o gesto dá, na grafia da coluna: a da conjuração no Conjurar, a escolhida no Aplicar.
	Scope string
	// Modifiers é o bônus que o Aplicar traz; nil mantém o que a linha já tem, e a linha nova abre sem nenhum.
	Modifiers []engine.Modifier
	// Cast é o Conjurar desta ficha, que grava junto os aprimoramentos escolhidos (Augments): é a marca de que a
	// ficha sustenta a linha (`EffectDTO.Sustaining`), e o que o dado da vez e a ação da magia leem.
	Cast     bool
	Augments []sheet.AugmentPick
	// Charges são as cargas com que a conjuração abre a magia que as conta; zero na que não conta.
	Charges int
}

// writeSpellEffect é a ÚNICA escrita do efeito de uma magia numa ficha, e devolve o id da linha.
//
// A ficha tem UMA linha por magia. O gesto mais recente diz a duração, e os modificadores gravados ficam quando ele
// não traz nenhum: o Conjurar não apaga o bônus que o Aplicar gravou, em qualquer ordem. A linha que já tem a
// duração pedida é a escolhida; senão, a mais antiga da magia. Isso também evita a chave única (personagem,
// magia, duração) da tabela quando uma ficha gravada antes desta regra ainda tem duas.
//
// Quem a chama pela transação passa o `q` dela: a conjuração cobra o PM na mesma.
func writeSpellEffect(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, spellID string, w spellEffectWrite,
) (int64, error) {
	effects, err := q.ListActiveEffectsByCharacter(ctx, characterID)
	if err != nil {
		return 0, fmt.Errorf("ler os efeitos da ficha %d: %w", characterID, err)
	}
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
	applied := sheet.EffectApplied{Effect: sheet.EffectRow{
		Source: "spell", CatalogID: spellID, Scope: w.Scope, Modifiers: sheet.ModifiersColumn(w.Modifiers),
	}}
	if found != nil {
		applied.Effect = sheet.EffectRow{
			ID: found.ID, Source: found.Source, CatalogID: found.Catalogid, Scope: w.Scope, Modifiers: found.Modifiers,
			CreatedAt: found.Createdat,
		}
		if w.Modifiers != nil {
			applied.Effect.Modifiers = sheet.ModifiersColumn(w.Modifiers)
		}
	}
	if w.Cast {
		augments := w.Augments
		if augments == nil {
			augments = []sheet.AugmentPick{}
		}
		written, err := json.Marshal(augments)
		if err != nil {
			return 0, err
		}
		picked := string(written)
		applied.Augments = &picked
	}
	if w.Charges > 0 {
		charges := int64(w.Charges)
		applied.Charges = &charges
	}
	row, err := sheet.RecordEffect(ctx, q, characterID, applied)
	if err != nil {
		return 0, fmt.Errorf("gravar %q (%s) na ficha %d: %w", spellID, w.Scope, characterID, err)
	}
	return row.ID, nil
}
