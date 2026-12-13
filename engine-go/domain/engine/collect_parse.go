package engine

import "encoding/json"

// Parsers for the Character's JSON-string columns. Every one degrades to an
// empty value on malformed JSON, so the collection layer never throws on bad
// data — a sheet with one corrupt column still draws.

// orderedSet is a string set that also preserves first-seen order — the Go stand
// -in for a JS `Set` built from a JSON array, whose insertion order some callers
// iterate (generalPowerActiveItem, OriginPickedPowerIDs). Go maps randomize, so
// membership (has) and iteration (list) are kept separate.
type orderedSet struct {
	list []string
	has  map[string]bool
}

func newOrderedSet() orderedSet { return orderedSet{has: map[string]bool{}} }

func (s *orderedSet) add(v string) {
	if s.has[v] {
		return
	}
	s.has[v] = true
	s.list = append(s.list, v)
}

// parseChoiceSet: a JSON string[] column into a
// deduped, order-preserving set. Non-arrays / bad JSON → empty.
func parseChoiceSet(raw string) orderedSet {
	set := newOrderedSet()
	for _, v := range parseStringArray(raw) {
		set.add(v)
	}
	return set
}

// parseStringArray lê uma lista JSON e guarda só os elementos de texto, na ordem e sem tirar repetidos.
//
// O elemento só é lido se começa com aspas: um `null` decodificado num `string` não dá erro, e viraria um
// id vazio.
func parseStringArray(raw string) []string {
	var elements []json.RawMessage
	if err := json.Unmarshal([]byte(raw), &elements); err != nil {
		return nil
	}
	out := []string{}
	for _, element := range elements {
		var text string
		if element[0] == '"' && json.Unmarshal(element, &text) == nil {
			out = append(out, text)
		}
	}
	return out
}

func parseProficiencySet(raw string) map[string]bool { return toSet(parseStringArray(raw)) }

// parseEffectModifiers: a JSON Modifier[] blob, or empty.
func parseEffectModifiers(raw string) []Modifier {
	var mods []Modifier
	if err := json.Unmarshal([]byte(raw), &mods); err != nil {
		return nil
	}
	return mods
}

// parsePowerChoices: o `powerChoices` da ficha, as escolhas de cada poder pelo
// id dele. JSON ruim degrada para "nenhuma escolha", como os irmãos.
func parsePowerChoices(raw string) map[string][]string {
	var m map[string][]string
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return map[string][]string{}
	}
	return m
}

// parseClassChoices: the classChoices JSON keyed by className.
// Arrays / bad JSON → empty map.
func parseClassChoices(raw string) map[string]ClassChoiceSelections {
	var m map[string]ClassChoiceSelections
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return map[string]ClassChoiceSelections{}
	}
	return m
}

// raceAttrChoice is one race attribute choice; `present` distinguishes an
// absent secondary-race entry (TS `undefined`) from a real empty choice.
type raceAttrChoice struct {
	floatingPicks []string
	ancestry      string
	// abilityPicks são as escolhas das habilidades da raça, pelo id da
	// habilidade — a Deformidade, o Vanguardista (ALE-493).
	abilityPicks map[string][]string
	present      bool
}

// rawRaceChoice is the on-disk JSON shape shared by primary + secondary choices.
type rawRaceChoice struct {
	FloatingPicks []string            `json:"floatingPicks"`
	Ancestry      string              `json:"ascendencia"`
	AbilityPicks  map[string][]string `json:"abilityPicks"`
}

func (r rawRaceChoice) toChoice() raceAttrChoice {
	return raceAttrChoice{
		floatingPicks: r.FloatingPicks,
		ancestry:      r.Ancestry,
		abilityPicks:  r.AbilityPicks,
		present:       true,
	}
}

// parseRaceAttributeChoices: the primary race's attribute
// choices. Always returns a present choice (empty on bad JSON), like the TS.
func parseRaceAttributeChoices(raw string) raceAttrChoice {
	var r rawRaceChoice
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return raceAttrChoice{floatingPicks: []string{}, present: true}
	}
	return r.toChoice()
}

// parseSecondaryRaceChoices: opted-in secondary races keyed by
// race name. Non-arrays / bad JSON → empty map.
func parseSecondaryRaceChoices(raw string) map[string]raceAttrChoice {
	var arr []struct {
		Race string `json:"race"`
		rawRaceChoice
	}
	if err := json.Unmarshal([]byte(raw), &arr); err != nil {
		return map[string]raceAttrChoice{}
	}
	out := map[string]raceAttrChoice{}
	for _, e := range arr {
		if e.Race == "" {
			continue
		}
		out[e.Race] = e.rawRaceChoice.toChoice()
	}
	return out
}
