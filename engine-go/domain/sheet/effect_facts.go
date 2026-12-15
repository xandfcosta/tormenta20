package sheet

import "t20engine/infra/db"

// OS FATOS DOS EFEITOS ATIVOS: o efeito que um gesto aplica, as cargas dele, e o efeito que sai da ficha — por
// alguém (encerrado) ou pela duração (expirado). A montaria entra aqui porque a chamada aponta para o efeito que a
// mantém: o efeito que sai a leva, e quem decide isso grava o desmontar.

// EffectRow é a linha de um efeito ativo, como a tabela a guarda.
type EffectRow struct {
	ID        int64  `json:"id"`
	Source    string `json:"source"`
	CatalogID string `json:"catalogId"`
	Scope     string `json:"scope"`
	Modifiers string `json:"modifiers"`
	CreatedAt string `json:"createdAt"`
}

func (r EffectRow) put(characterID int64) db.RowChange {
	return db.PutRow("active_effects", map[string]any{
		"id": r.ID, "characterId": characterID, "source": r.Source, "catalogId": r.CatalogID, "scope": r.Scope,
		"modifiers": r.Modifiers, "createdAt": r.CreatedAt,
	}, "id")
}

// EffectApplied é um efeito posto na ficha, ou reescrito: a linha inteira como ficou. O da magia conjurada leva
// junto os aprimoramentos escolhidos, em JSON, e as cargas com que ela abre, quando as conta.
type EffectApplied struct {
	Effect   EffectRow `json:"effect"`
	Augments *string   `json:"augments,omitempty"`
	Charges  *int64    `json:"charges,omitempty"`
}

func (EffectApplied) FactKind() string { return "effect-applied" }

func (f EffectApplied) rowChanges(id int64) []db.RowChange {
	changes := []db.RowChange{f.Effect.put(id)}
	if f.Augments != nil {
		changes = append(changes, db.PutRow("effect_cast_augments",
			map[string]any{"effectId": f.Effect.ID, "augments": *f.Augments}, "effectId"))
	}
	if f.Charges != nil {
		changes = append(changes, EffectChargesSet{EffectID: f.Effect.ID, Remaining: *f.Charges}.rowChanges(id)...)
	}
	return changes
}

// EffectChargesSet são as cargas que a magia em vigor ainda tem, depois de uma ser gasta.
type EffectChargesSet struct {
	EffectID  int64 `json:"effectId"`
	Remaining int64 `json:"remaining"`
}

func (EffectChargesSet) FactKind() string { return "effect-charges-set" }

func (f EffectChargesSet) rowChanges(int64) []db.RowChange {
	return []db.RowChange{db.PutRow("effect_charges",
		map[string]any{"effectId": f.EffectID, "remaining": f.Remaining}, "effectId")}
}

// EffectsEnded são os efeitos que alguém tirou da ficha: o jogador na aba Efeitos, a postura encerrada, o
// sustentado que não foi pago, o parceiro sacrificado.
type EffectsEnded struct {
	IDs []int64 `json:"ids"`
}

func (EffectsEnded) FactKind() string { return "effects-ended" }

func (f EffectsEnded) rowChanges(int64) []db.RowChange { return effectsGone(f.IDs) }

// EffectsExpired são os efeitos cuja duração acabou — a vez, a cena, o dia —, com as durações que acabaram.
type EffectsExpired struct {
	Scopes []string `json:"scopes"`
	IDs    []int64  `json:"ids"`
}

func (EffectsExpired) FactKind() string { return "effects-expired" }

func (f EffectsExpired) rowChanges(int64) []db.RowChange { return effectsGone(f.IDs) }

// effectsGone apaga cada efeito e, antes, as linhas que pendem dele: as cargas e os aprimoramentos da conjuração.
func effectsGone(ids []int64) []db.RowChange {
	var changes []db.RowChange
	for _, effectID := range ids {
		key := map[string]any{"effectId": effectID}
		changes = append(changes, db.DeleteRow("effect_charges", key), db.DeleteRow("effect_cast_augments", key),
			db.DeleteRow("active_effects", map[string]any{"id": effectID}))
	}
	return changes
}

// Mounted é o personagem montado no parceiro. A montaria chamada por um poder aponta para o efeito que a mantém.
type Mounted struct {
	Partner          string `json:"partner"`
	PresenceEffectID *int64 `json:"presenceEffectId,omitempty"`
}

func (Mounted) FactKind() string { return "mounted" }

func (f Mounted) rowChanges(id int64) []db.RowChange {
	var presence any
	if f.PresenceEffectID != nil {
		presence = *f.PresenceEffectID
	}
	return []db.RowChange{db.PutRow("character_riding",
		map[string]any{"characterId": id, "partner": f.Partner, "presenceEffectId": presence}, "characterId")}
}

// Dismounted é o personagem a pé: ele desceu, ou o efeito que mantinha a montaria saiu.
type Dismounted struct{}

func (Dismounted) FactKind() string { return "dismounted" }

func (Dismounted) rowChanges(id int64) []db.RowChange {
	return []db.RowChange{db.DeleteRow("character_riding", map[string]any{"characterId": id})}
}
