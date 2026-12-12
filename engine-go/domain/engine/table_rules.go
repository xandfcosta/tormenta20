package engine

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// AS REGRAS DA MESA: o que o mestre monta no editor guiado, condições e um efeito.
//
// A que SOMA vira `ActiveItem` como toda outra fonte, e por isso chega ao número e à conta da ficha
// pelo mesmo cano. O silêncio da mesa a alcança nessa coleta, mas não no PV e no PM, que o máximo
// deriva à parte (`vitalGrantsOf`). As outras duas mudam o estado de uso de um item (`wornWear`) e
// a lista de poderes concedidos (`BorrowedGods`). A que mantém o parceiro deixa presente, sem o Usar, o parceiro
// que um poder chama (`partnerKeptBy`).

// As espécies de condição, como a coluna as grava.
const (
	RuleOnItem        = "item"
	RuleOnImprovement = "improvement"
	RuleOnTrait       = "trait"
	RuleOnVested      = "vested"
	RuleOnRace        = "race"
	RuleOnClass       = "class"
	RuleOnDevotion    = "devotion"
	RuleOnPower       = "power"
	RuleOnStance      = "stance"
)

// Os efeitos, como a coluna os grava. Só o de somar vira modificador: o de empunhar muda o estado de
// uso de um item, o de poderes, a lista que a ficha oferece, e o de parceiro, se ele está presente.
const (
	RuleAdds            = "adds"
	RuleCountsAsWielded = "wielded"
	RuleBorrowsPowers   = "powers-of"
	RuleKeepsPartner    = "partner-present"
)

// TableRuleSource é o prefixo que separa a regra de toda fonte do livro, como o da concessão.
const TableRuleSource = "campaign-rule:"

// RuleCondition é uma condição da regra.
type RuleCondition struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

// RuleEffect é o que a regra muda.
type RuleEffect struct {
	Kind   string         `json:"kind"`
	Target ModifierTarget `json:"target"`
	Amount int            `json:"amount"`
	// Limit é até quantos itens a regra soma, quando ela soma por item. Zero é sem limite.
	Limit int `json:"limit,omitempty"`
	// God é o deus de quem a regra empresta a lista de poderes concedidos (`RuleBorrowsPowers`).
	God string `json:"god,omitempty"`
	// Power é a ativação que chama o parceiro que a regra deixa sempre presente (`RuleKeepsPartner`).
	Power string `json:"power,omitempty"`
}

// TableRule é uma regra da mesa ligada.
//
// @example engine.TableRule{ID: "r1", Name: "Espada da casa", Applies: engine.EveryoneIn(), When: …, Effect: …}
type TableRule struct {
	ID      string
	Name    string
	Applies Selector
	When    []RuleCondition
	Effect  RuleEffect
}

// ParseTableRule lê as duas colunas da regra.
func ParseTableRule(conditions, effect string) ([]RuleCondition, RuleEffect, error) {
	var when []RuleCondition
	if err := json.Unmarshal([]byte(conditions), &when); err != nil {
		return nil, RuleEffect{}, fmt.Errorf("as condições da regra estão ilegíveis: %w", err)
	}
	then, err := ParseRuleEffect(effect)
	if err != nil {
		return nil, RuleEffect{}, err
	}
	return when, then, nil
}

// ParseRuleEffect lê o efeito como a coluna o guarda: o da regra e o da melhoria têm a mesma forma.
func ParseRuleEffect(effect string) (RuleEffect, error) {
	var then RuleEffect
	if err := json.Unmarshal([]byte(effect), &then); err != nil {
		return RuleEffect{}, fmt.Errorf("o efeito está ilegível: %w", err)
	}
	return then, nil
}

// RuleReaches diz se a regra alcança esta ficha hoje: é a prévia do editor. A postura conta como
// alcançada, porque quem a tem pode ligá-la; quem pergunta troca a postura pelo poder que a dá
// (`book.RuleConditionsForReach`), já que o motor só conhece a flag dela.
func (r *Ruleset) RuleReaches(ch Character, rule TableRule) bool {
	if !rule.Applies.Matches(ch) || !r.characterFitsRule(ch, rule) {
		return false
	}
	switch rule.Effect.Kind {
	case RuleCountsAsWielded:
		return slices.ContainsFunc(ch.Items, func(it CharacterItem) bool { return r.ruleNamesTheItem(rule, it) })
	case RuleBorrowsPowers:
		return true
	case RuleKeepsPartner:
		partners, _ := r.PartnersOf(ch)
		_, called := PartnerCalledBy(partners, rule.Effect.Power)
		return called
	}
	return len(r.ruleModifiers(ch, rule)) > 0
}

// ruleItemConditions são as condições que olham um item.
func ruleItemConditions(rule TableRule) []RuleCondition {
	return slices.DeleteFunc(slices.Clone(rule.When), func(c RuleCondition) bool {
		return !slices.Contains([]string{RuleOnItem, RuleOnImprovement, RuleOnTrait, RuleOnVested}, c.Kind)
	})
}

// ruleNamesTheItem diz se o item, onde quer que esteja, passa nas condições de item da regra. O
// "vestido" fica de fora: quem pergunta é justamente se o item pode ser vestido.
func (r *Ruleset) ruleNamesTheItem(rule TableRule, it CharacterItem) bool {
	if it.CatalogID == nil {
		return false
	}
	catalog := r.getCatalogItem(*it.CatalogID)
	onItem := slices.DeleteFunc(ruleItemConditions(rule), func(c RuleCondition) bool { return c.Kind == RuleOnVested })
	if catalog == nil || len(onItem) == 0 {
		return false
	}
	worn := vestedWear
	it.Equipped = &worn
	return itemFitsRule(it, catalog, onItem)
}

// WearsAsWielded diz se uma regra ligada deixa este item ser vestido valendo como empunhado.
//
// @example world.WearsAsWielded(ch, item) // true para o medalhão, com a regra da mesa
func (r *Ruleset) WearsAsWielded(ch Character, it CharacterItem) bool {
	for _, rule := range r.mesa.Rules {
		if rule.Effect.Kind == RuleCountsAsWielded && rule.Applies.Matches(ch) && r.characterFitsRule(ch, rule) && r.ruleNamesTheItem(rule, it) {
			return true
		}
	}
	return false
}

// wornWear é o estado de uso com que o item entra na conta: o vestido que a regra faz valer como
// empunhado passa nas condições de empunhar E nas de vestir. O modificador não muda: mudar a condição
// dele mudaria o endereço do termo, e o silêncio do mestre deixaria de alcançá-lo.
func (r *Ruleset) wornWear(ch Character, it CharacterItem) *string {
	if it.Equipped == nil || *it.Equipped != "vested" || !r.WearsAsWielded(ch, it) {
		return it.Equipped
	}
	worn := wornAsWielded
	return &worn
}

// BorrowedGods são os deuses de quem as regras ligadas emprestam a lista de poderes concedidos a esta
// ficha. A lista soma à do deus dela (decisão do dono).
func (r *Ruleset) BorrowedGods(ch Character) []string {
	out := []string{}
	for _, rule := range r.mesa.Rules {
		if rule.Effect.Kind == RuleBorrowsPowers && rule.Applies.Matches(ch) && r.characterFitsRule(ch, rule) && !slices.Contains(out, rule.Effect.God) {
			out = append(out, rule.Effect.God)
		}
	}
	return out
}

// partnerKeptBy é o nome da regra ligada que deixa sempre presente o parceiro que a ativação `activationID` chama, ou
// vazio: é a variante da Montaria Sagrada (p84) que a mesa escolhe, e serve a todo parceiro chamado.
func (r *Ruleset) partnerKeptBy(ch Character, activationID string) string {
	for _, rule := range r.mesa.Rules {
		if rule.Effect.Kind == RuleKeepsPartner && rule.Effect.Power == activationID && rule.Applies.Matches(ch) && r.characterFitsRule(ch, rule) {
			return rule.Name
		}
	}
	return ""
}

func (r *Ruleset) tableRuleItems(ch Character) []ActiveItem {
	out := []ActiveItem{}
	for _, rule := range r.mesa.Rules {
		if rule.Effect.Kind != RuleAdds || !rule.Applies.Matches(ch) || !r.characterFitsRule(ch, rule) {
			continue
		}
		if mods := r.ruleModifiers(ch, rule); len(mods) > 0 {
			out = append(out, ActiveItem{
				SourceID: TableRuleSource + rule.ID, Source: rule.Name + " (regra da mesa)",
				Equipped: &vestedWear, Modifiers: mods,
			})
		}
	}
	return out
}

// characterFitsRule confere o que é da ficha. Espécie desconhecida não alcança ninguém, pela razão
// do `Selector.Matches`: a coluna sobrevive ao rollback do binário.
func (r *Ruleset) characterFitsRule(ch Character, rule TableRule) bool {
	for _, condition := range rule.When {
		fits := false
		switch condition.Kind {
		case RuleOnItem, RuleOnImprovement, RuleOnTrait, RuleOnVested, RuleOnStance:
			fits = true // o item e a postura são de `ruleModifiers`
		case RuleOnRace:
			fits = slices.ContainsFunc(ch.Races, func(race CharacterRace) bool { return race.Race == condition.Value })
		case RuleOnClass:
			fits = slices.ContainsFunc(ch.Classes, func(class CharacterClass) bool { return class.ClassName == condition.Value })
		case RuleOnDevotion:
			fits = ch.God != nil && *ch.God == condition.Value
		case RuleOnPower:
			fits = r.OwnsPower(ch, condition.Value)
		}
		if !fits {
			return false
		}
	}
	return true
}

// OwnsPower diz se a ficha tem o poder: de classe (pelo nível na classe), geral, o que a
// origem deixou escolher, ou o da devoção. É a pergunta das regras da mesa ("tem o poder
// X"), e a ficha responde a mesma coisa pelo `sheet.OwnsPower` — o
// `TestTheEngineAndTheSheetAgreeOnEveryProvenanceOfAPower` confere as duas.
//
//	ruleset.OwnsPower(ch, "bloqueio-com-escudo")
func (r *Ruleset) OwnsPower(ch Character, id string) bool {
	// A coluna dos escolhidos guarda poder de classe, geral e da Tormenta juntos, e o de CLASSE não
	// vale por estar nela: ele passa pelo nível na classe, logo abaixo, senão o bárbaro 3 que
	// escolheu o Totem Espiritual (4º nível, p42) já casava a regra da mesa.
	isClassPower := slices.ContainsFunc(r.book.classPowers, func(p *ClassPower) bool { return p.ID == id })
	if !isClassPower && r.chosenGeneralPowers(ch).has[id] {
		return true
	}
	if slices.Contains(r.OriginPickedPowerIDs(ch), id) {
		return true
	}
	for _, power := range r.ownedPowersOfEveryClass(ch) {
		if power.ID == id {
			return true
		}
	}
	return slices.Contains(ch.GodPowers, id) && r.grantedPowerByID(id) != nil
}

// ruleModifiers são os modificadores da regra nesta ficha. Sem condição de item, é um. Com ela, um
// por item em uso que passa em todas, porque elas olham o MESMO item; dois iguais na mão contam uma
// vez. O limite corta o que soma na ficha; o que é preso a uma arma é de cada arma, e não acumula.
func (r *Ruleset) ruleModifiers(ch Character, rule TableRule) []Modifier {
	onItem := ruleItemConditions(rule)
	modifier := Modifier{
		Target: rule.Effect.Target, Amount: rule.Effect.Amount, BonusType: "untyped", Note: rule.Name,
		Condition: ruleStanceCondition(rule),
	}
	if len(onItem) == 0 {
		// Sem item, o número de golpe vale em toda arma: o escopo vazio não tem leitor na carta.
		if aimsAWeapon(modifier.Target.K) && modifier.Target.Scope == "" {
			modifier.Target.Scope = "all"
		}
		return []Modifier{modifier}
	}
	out := []Modifier{}
	seen := map[string]bool{}
	counted := 0
	for _, item := range ch.Items {
		if item.Equipped == nil || item.CatalogID == nil || seen[*item.CatalogID] {
			continue
		}
		catalog := r.getCatalogItem(*item.CatalogID)
		if catalog == nil || !itemFitsRule(item, catalog, onItem) {
			continue
		}
		seen[*item.CatalogID] = true
		onThisItem := modifierOnItem(modifier, catalog)
		if !isWeaponScoped(onThisItem) {
			if rule.Effect.Limit > 0 && counted == rule.Effect.Limit {
				continue
			}
			counted++
		}
		out = append(out, onThisItem)
	}
	return out
}

func itemFitsRule(item CharacterItem, catalog *CatalogItem, conditions []RuleCondition) bool {
	for _, condition := range conditions {
		fits := false
		switch condition.Kind {
		case RuleOnItem:
			fits = catalog.ID == condition.Value
		case RuleOnImprovement:
			fits = slices.Contains(parseStringArray(item.Improvements), condition.Value)
		case RuleOnTrait:
			fits = catalog.Weapon != nil && slices.Contains(catalog.Weapon.Traits, condition.Value)
		case RuleOnVested:
			fits = *item.Equipped == "vested"
		}
		if !fits {
			return false
		}
	}
	return true
}

// modifierOnItem prende à arma o que é número de golpe: "+2 no ataque com o machado" não sobe a
// outra mão, e a margem também não. O resto, como o +1 em Luta do medalhão, é da ficha.
func modifierOnItem(modifier Modifier, catalog *CatalogItem) Modifier {
	switch {
	case modifier.Target.Scope != "":
	case catalog.Weapon != nil && (aimsAWeapon(modifier.Target.K) || modifier.Target.K == "critRange"):
		modifier.Target.Scope = WeaponDamageScope(catalog.ID)
	case aimsAWeapon(modifier.Target.K):
		modifier.Target.Scope = "all"
	}
	return modifier
}

func isWeaponScoped(modifier Modifier) bool {
	return strings.HasPrefix(modifier.Target.Scope, WeaponDamageScope(""))
}

// aimsAWeapon diz se o alvo só tem leitor na carta com escopo. A margem não entra aqui: sem escopo,
// `threatRangeOf` já a lê em toda arma.
func aimsAWeapon(target string) bool { return target == "attack" || target == "damage" }

// ruleStanceCondition faz a regra seguir a postura, pelo mesmo interruptor dos poderes
// (`flagOn`). O interruptor olha uma flag só, então o editor deixa uma postura por regra.
func ruleStanceCondition(rule TableRule) *ModifierCondition {
	at := slices.IndexFunc(rule.When, func(c RuleCondition) bool { return c.Kind == RuleOnStance })
	if at < 0 {
		return nil
	}
	return &ModifierCondition{C: "flagOn", Flag: rule.When[at].Value, Label: rule.Name}
}
