package engine

// VitalContextFor builds the VitalContext the front assembles in enginePools:
// parsed ownership blobs + attrTotals from the base item/race effects (no
// conditionals). The server-side vitals recompute (backend buildVitalContext +
// vitals-sync) uses it to re-derive PV/PM máximos after a level/class change.
func (r *Ruleset) VitalContextFor(ch Character) VitalContext {
	// Sem as somas da segunda passada: elas não miram vital nenhum, e resolvê-las aqui
	// seria uma passada a mais para nada.
	//
	// Sem a FORMA SELVAGEM: ela é fonte da coleta e muda Força e Destreza, e o máximo de PV e PM é o do
	// druida, que o animal não toca (p62).
	ch.WildShape = nil
	plain, _ := splitSecondPassSums(r.ActiveItemsFor(ch))
	effects := resolveInWorld(plain, nil)
	attrTotals := map[string]int{}
	for _, a := range AttributeKeys {
		attrTotals[a] = effectiveAttribute(ch, a, effects)
	}
	level := 0
	classes := make([]ClassEntry, len(ch.Classes))
	for i, ce := range ch.Classes {
		classes[i] = ClassEntry{ClassName: ce.ClassName, Level: ce.Level}
		level += ce.Level
	}
	raceID := ""
	if len(ch.Races) > 0 {
		raceID = ch.Races[0].Race
	}
	return VitalContext{
		Level:              level,
		Classes:            classes,
		RaceID:             raceID,
		RaceAbilityChoices: parseChoiceSet(ch.RaceAbilityChoices).list,
		RaceAncestry:       parseRaceAttributeChoices(ch.RaceAttributeChoices).ancestry,
		PowerIDs:           r.vitalPowerIDs(ch),
		ClassChoices:       parseClassChoices(ch.ClassChoices),
		GodPowers:          r.grantedPowerIDsInForce(ch),
		Origin:             ch.Origin,
		OriginChoices:      parseChoiceSet(ch.OriginChoices).list,
		AttrTotals:         attrTotals,
		ItemGrants: append(r.itemVitalGrants(ch),
			vitalGrantsOf(append(r.tableRuleItems(ch), r.partnerActiveItems(ch)...))...),
	}
}

// vitalPowerIDs são os poderes que podem somar em PV e PM: os de classe escolhidos e os gerais da ficha. O que a origem dá
// pelo nome fica de fora porque já soma com ela (`vitalGrantMods`).
func (r *Ruleset) vitalPowerIDs(ch Character) []string {
	ids := parseChoiceSet(ch.ClassPowers)
	for _, held := range r.powersHeld(ch) {
		if held.from != heldByOriginName {
			ids.add(held.id)
		}
	}
	return ids.list
}

// VitalsForCharacter re-derives PV/PM máximos for a raw Character — the API's
// server-side vitals recompute after a level or class-level change.
func (r *Ruleset) VitalsForCharacter(ch Character) VitalPools {
	return r.ComputeVitals(r.VitalContextFor(ch))
}

// vitalGrantsOf são os itens da coleta que somam em PV ou PM — a regra da mesa e o parceiro (o sapo do familiar,
// p38): o máximo é derivado à parte da coleta, e sem isto o bônus deles some do máximo em silêncio.
func vitalGrantsOf(items []ActiveItem) []vitalGrant {
	out := []vitalGrant{}
	for _, item := range items {
		for _, modifier := range item.Modifiers {
			if modifier.Target.K == "maxPv" || modifier.Target.K == "maxPm" {
				out = append(out, vitalGrant{Modifier: modifier, Source: item.Source})
			}
		}
	}
	return out
}
