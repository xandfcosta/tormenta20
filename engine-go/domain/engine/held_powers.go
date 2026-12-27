package engine

import "slices"

// PowerProvenance é por onde um poder geral ou da Tormenta chegou à ficha.
type PowerProvenance int

const (
	// HeldByClass é a vaga de poder da classe.
	HeldByClass PowerProvenance = iota
	// HeldByOriginPick é o que a origem deixou escolher ("um poder de combate a sua escolha", p91).
	HeldByOriginPick
	// HeldByOriginName é o que o benefício da origem dá pelo nome. Os modificadores dele já entram com a origem
	// (`originModifiers`), e quem soma modificador o pula aqui para não contar duas vezes.
	HeldByOriginName
	// HeldByRace é o que uma habilidade de raça deixou escolher (o Versátil, p19).
	HeldByRace
)

// PowerGrant é uma via por que o poder chegou, e quem o deu: o benefício da origem ou a habilidade de raça. Na vaga da classe
// não há quem dê, e o campo fica vazio.
type PowerGrant struct {
	From PowerProvenance
	By   string
}

// HeldPower é um poder geral ou da Tormenta que a ficha tem, com todas as vias por que chegou. A primeira é a que decide a
// conta. A isenção da perda de Carisma é só da troca da Deformidade (p24).
type HeldPower struct {
	ID             string
	Grants         []PowerGrant
	charismaExempt bool
}

func (h HeldPower) from() PowerProvenance { return h.Grants[0].From }

// PowersHeld são os poderes gerais e da Tormenta da ficha, sem repetir, venham da vaga da classe, da origem ou da raça. É a
// resposta única, para a regra e para a aba Poderes: a lista da classe sozinha deixa de fora o humano que pegou o poder pelo
// Versátil. O poder de CLASSE fica com o `ownedPowersOfEveryClass`, que conta o nível nela.
//
//	world.PowersHeld(artist) // [{ID: "sortudo", Grants: [{HeldByOriginName, "poder-sortudo"}]}]
func (r *Ruleset) PowersHeld(ch Character) []HeldPower {
	held := []HeldPower{}
	add := func(power HeldPower) {
		if !r.isPower(power.ID) {
			return
		}
		if at := slices.IndexFunc(held, func(other HeldPower) bool { return other.ID == power.ID }); at >= 0 {
			held[at].Grants = append(held[at].Grants, power.Grants...)
			return
		}
		held = append(held, power)
	}
	for _, id := range parseChoiceSet(ch.ClassPowers).list {
		add(HeldPower{ID: id, Grants: []PowerGrant{{From: HeldByClass}}})
	}
	for _, power := range r.originPicked(ch) {
		add(power)
	}
	for _, power := range r.originNamed(ch) {
		add(power)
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
	return slices.ContainsFunc(r.PowersHeld(ch), func(held HeldPower) bool { return held.ID == id })
}

// originNamed são os poderes gerais que os benefícios escolhidos da origem dão pelo nome.
func (r *Ruleset) originNamed(ch Character) []HeldPower {
	origin := r.getOrigin(ch.Origin)
	if origin == nil {
		return nil
	}
	var out []HeldPower
	for _, benefit := range origin.chosenBenefits(parseChoiceSet(ch.OriginChoices).has) {
		if power := r.generalPowerByUid(benefit.PowerUid); benefit.PowerUid != "" && power != nil {
			out = append(out, HeldPower{ID: power.ID, Grants: []PowerGrant{{From: HeldByOriginName, By: benefit.ID}}})
		}
	}
	return out
}

// powerIDsBesidesOriginNamed são os poderes que somam por conta própria: os de classe escolhidos e os gerais da ficha, menos
// o que SÓ a origem dá pelo nome, que soma com ela (`originModifiers`).
func (r *Ruleset) powerIDsBesidesOriginNamed(ch Character) []string {
	ids := parseChoiceSet(ch.ClassPowers)
	for _, held := range r.PowersHeld(ch) {
		if held.from() != HeldByOriginName {
			ids.add(held.ID)
		}
	}
	return ids.list
}
