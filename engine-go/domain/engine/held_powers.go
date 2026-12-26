package engine

import "slices"

// powerProvenance é por onde um poder geral ou da Tormenta chegou à ficha.
type powerProvenance int

const (
	heldByClass powerProvenance = iota
	// heldByOriginPick é o que a origem deixou escolher ("um poder de combate a sua escolha", p91).
	heldByOriginPick
	// heldByOriginName é o que o benefício da origem dá pelo nome. Os modificadores dele já entram com a origem
	// (`originModifiers`), e quem soma modificador o pula aqui para não contar duas vezes.
	heldByOriginName
	heldByRace
)

// heldPower é um poder geral ou da Tormenta que a ficha tem, e se ele está isento da perda de Carisma — só a troca da
// Deformidade está (p24).
type heldPower struct {
	id             string
	from           powerProvenance
	charismaExempt bool
}

// powersHeld são os poderes gerais e da Tormenta da ficha, sem repetir, venham da vaga da classe, da origem ou da raça. É a
// resposta única: a regra que pergunta por um poder geral pergunta aqui, porque a lista da classe sozinha deixa de fora o
// humano que pegou o poder pelo Versátil. O poder de CLASSE fica com o `ownedPowersOfEveryClass`, que conta o nível nela.
func (r *Ruleset) powersHeld(ch Character) []heldPower {
	held := []heldPower{}
	add := func(power heldPower) {
		repeated := slices.ContainsFunc(held, func(other heldPower) bool { return other.id == power.id })
		if r.isPower(power.id) && !repeated {
			held = append(held, power)
		}
	}
	for _, id := range parseChoiceSet(ch.ClassPowers).list {
		add(heldPower{id: id, from: heldByClass})
	}
	for _, id := range r.OriginPickedPowerIDs(ch) {
		add(heldPower{id: id, from: heldByOriginPick})
	}
	for _, id := range r.originNamedPowerIDs(ch) {
		add(heldPower{id: id, from: heldByOriginName})
	}
	for _, power := range r.raceHeld(ch) {
		add(power)
	}
	return held
}

// HoldsGeneralPower diz se a ficha tem o poder geral ou da Tormenta, por qualquer caminho.
//
//	world.HoldsGeneralPower(human, "acuidade-com-arma") // true também pelo Versátil
func (r *Ruleset) HoldsGeneralPower(ch Character, id string) bool {
	return slices.ContainsFunc(r.powersHeld(ch), func(held heldPower) bool { return held.id == id })
}

// originNamedPowerIDs são os poderes gerais que os benefícios escolhidos da origem dão pelo nome.
func (r *Ruleset) originNamedPowerIDs(ch Character) []string {
	origin := r.getOrigin(ch.Origin)
	if origin == nil {
		return nil
	}
	var out []string
	for _, benefit := range origin.chosenBenefits(parseChoiceSet(ch.OriginChoices).has) {
		if power := r.generalPowerByUid(benefit.PowerUid); benefit.PowerUid != "" && power != nil {
			out = append(out, power.ID)
		}
	}
	return out
}

// powerIDsBesidesOriginNamed são os poderes que somam por conta própria: os de classe escolhidos e os gerais da ficha, menos
// o que SÓ a origem dá pelo nome, que soma com ela (`originModifiers`).
func (r *Ruleset) powerIDsBesidesOriginNamed(ch Character) []string {
	ids := parseChoiceSet(ch.ClassPowers)
	for _, held := range r.powersHeld(ch) {
		if held.from != heldByOriginName {
			ids.add(held.id)
		}
	}
	return ids.list
}
