package engine

import "sort"

// EquippedFlag é uma marca sempre ligada que um item equipado dá, com o nome do item.
type EquippedFlag struct {
	Flag   string `json:"flag"`
	Source string `json:"source"`
}

// ComputeEquippedFlags são as marcas de cada item equipado do catálogo, com o item como origem. Resolve SÓ os
// modificadores do verbete dele, sem melhoria, material nem penalidade, porque a tela quer as marcas próprias do
// item; e passa pelo motor para que "vestido" e "empunhado" valham. Dentro do item elas saem em ordem alfabética,
// a mesma do `ItemEffects.MarshalJSON`.
func (r *Ruleset) ComputeEquippedFlags(items []CharacterItem) []EquippedFlag {
	out := []EquippedFlag{}
	for _, it := range items {
		if it.Equipped == nil || it.CatalogID == nil {
			continue
		}
		catalog := r.getCatalogItem(*it.CatalogID)
		if catalog == nil {
			continue
		}
		effects := resolveInWorld([]ActiveItem{
			{Source: it.Name, Equipped: it.Equipped, Modifiers: catalog.Modifiers},
		}, nil)
		flags := make([]string, 0, len(effects.Flags))
		for f := range effects.Flags {
			flags = append(flags, f)
		}
		sort.Strings(flags)
		for _, f := range flags {
			out = append(out, EquippedFlag{Flag: f, Source: it.Name})
		}
	}
	return out
}
