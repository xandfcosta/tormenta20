package engine

import (
	"slices"
)

// O MUNDO DE UMA CAMPANHA (ALE-387).
//
// Cada campanha carrega a própria versão de Arton: o livro, mais o que o mestre
// mudou. É o que justifica a ficha jogada ser um CLONE — dois mundos não se
// afetam —, e é por isso que o `Ruleset` existe como tipo em vez de o remendo
// viajar no personagem.
//
// # Por que um TIPO, e não um campo no `Character`
//
// Com as emendas viajando no personagem, campanha-inteira e personagem-
// específico chegam ao motor já misturados pelo carregamento: o ESCOPO deixa de
// ser representável e a procedência morre no caminho — e é ela que a ficha usa
// para dizer de onde veio cada termo.
//
// Separado, o compilador vira o guarda: computar uma ficha pede um `*Ruleset`,
// e quem só tem o livro na mão NÃO COMPILA. Era um `TestEvery…` varrendo as
// portas; hoje é o tipo, que é a versão que não se esquece de rodar.
//
// # `Catalogs` é O LIVRO, e ele continua imutável
//
// Ele é primado uma vez por processo, do livro transcrito, e é compartilhado por
// todas as mesas. O `Ruleset` é uma VISTA dele: struct rasa, mapas do livro
// compartilhados, uma alocação por campanha. Nada aqui escreve no livro.

// Ruleset é o livro sob as emendas de UMA mesa.
//
// @example engine.BookRuleset(catalogs).ComputeSheet(ch, nil) // fora de campanha
type Ruleset struct {
	book *Catalogs
	mesa Amendments
	// holder é a ficha a que este mundo foi entregue (`HeldBy`). A melhoria da mesa dada a um
	// personagem só soma para ele; sem dono, só as da mesa inteira somam.
	holder int64
}

// HeldBy é este mundo entregue a uma ficha: o mesmo livro e a mesma mesa, sabendo de quem é o item.
//
// @example dto.Ruleset = world.HeldBy(row.ID)
func (r *Ruleset) HeldBy(characterID int64) *Ruleset {
	held := *r
	held.holder = characterID
	return &held
}

// Amendments é o que uma mesa MUDA no livro.
//
// Um campo por espécie de mudança, e não uma lista de "regras" com um `kind`: as
// espécies respondem a perguntas diferentes e cada uma tem a forma dela. O que
// as une é a campanha, não o formato.
type Amendments struct {
	// Rules são as regras da mesa que estão ligadas: condições e efeito, montados pelo mestre.
	// Ver `table_rules.go`.
	Rules []TableRule

	// Improvements são as melhorias que o mestre criou. Ver `table_improvements.go`.
	Improvements []TableImprovement
}

// BookRuleset é o mundo SEM mesa nenhuma: só o livro.
//
// Ele é explícito de propósito. Quem computa uma ficha fora de campanha — o
// molde do elenco, o oráculo, um fixture — está tomando uma DECISÃO, e ela
// aparece na linha em vez de ser o que acontece quando ninguém disse nada.
//
// @example engine.BookRuleset(catalogs) // o molde do elenco vê o livro puro
func BookRuleset(book *Catalogs) *Ruleset { return &Ruleset{book: book} }

// RulesetOf é o mundo de uma mesa.
//
// @example engine.RulesetOf(catalogs, engine.Amendments{Rules: …})
func RulesetOf(book *Catalogs, mesa Amendments) *Ruleset {
	return &Ruleset{book: book, mesa: mesa}
}

// Book devolve o livro cru, para quem pergunta o que o LIVRO diz — os
// validadores de mutação, a tela que lista o catálogo. Quem pergunta o que vale
// NESTA MESA usa o `Ruleset`.
func (r *Ruleset) Book() *Catalogs { return r.book }

// itemOf é a ÚNICA leitura de verbete de item do mundo: a melhoria que o mestre criou, ou o verbete do livro,
// intocado.
func (r *Ruleset) itemOf(id string) *CatalogItem {
	if created := r.tableImprovementEntry(id); created != nil {
		return created
	}
	return r.book.itemsByID[id]
}

// ─── O que o mundo pergunta ao LIVRO sem mudar a resposta ────────────────────
//
// Um repasse de uma linha por consulta, e não o `*Catalogs` EMBUTIDO, que seria
// a forma curta. Embutir promove os métodos do livro para o mundo — inclusive o
// `getCatalogItem` —, e aí a coleta leria o verbete SEM a emenda sempre que o
// caminho passasse por um método promovido. Não é erro de compilação, não é
// erro em tempo de execução: é a mesa perdendo a regra dela em silêncio, que é
// a família de defeito que este tipo existe para fechar.
//
// A lista é o preço, e ela é barata de manter: consulta nova do livro que a
// coleta precise ganha uma linha aqui, e o compilador cobra.

func (r *Ruleset) getCatalogItem(id string) *CatalogItem { return r.itemOf(id) }

func (r *Ruleset) getRace(id string) *RaceDefinition { return r.book.getRace(id) }

func (r *Ruleset) getGeneralPower(id string) *GeneralPower { return r.book.getGeneralPower(id) }

func (r *Ruleset) generalPowerByUid(uid string) *GeneralPower {
	return r.book.generalPowerByUid(uid)
}

func (r *Ruleset) grantedPowerByID(id string) *GrantedPower {
	return r.book.grantedPowerByID(id)
}

// grantedPowersInForce são os poderes concedidos guardados que SOMAM: os que o deus da ficha dá, e os da lista que
// uma regra ligada da mesa empresta (`BorrowedGods`). O guardado fora disso — a regra que deixou de emprestar, ou o
// poder de outro deus numa ficha de antes de a troca de deus tirá-lo — fica na ficha e não soma. Por isso a regra
// que muda não apaga escolha nenhuma: a ficha recalculada já diz o que vale, e a escolha volta a somar se a regra
// voltar.
//
// O `OwnsPower`, que a CONDIÇÃO de regra pergunta, lê o guardado e não este: este pergunta às regras, e uma
// condição que perguntasse a este perguntaria à própria regra.
func (r *Ruleset) grantedPowersInForce(ch Character) []*GrantedPower {
	if len(ch.GodPowers) == 0 || ch.God == nil || *ch.God == "" {
		return nil
	}
	gods := append([]string{*ch.God}, r.BorrowedGods(ch)...)
	var out []*GrantedPower
	for _, id := range ch.GodPowers {
		power := r.grantedPowerByID(id)
		if power != nil && slices.ContainsFunc(power.Gods, func(god string) bool { return slices.Contains(gods, god) }) {
			out = append(out, power)
		}
	}
	return out
}

// grantedPowerIDsInForce são os ids de `grantedPowersInForce`, para o PV e o PM, que perguntam pelo id.
func (r *Ruleset) grantedPowerIDsInForce(ch Character) []string {
	ids := []string{}
	for _, power := range r.grantedPowersInForce(ch) {
		ids = append(ids, power.ID)
	}
	return ids
}

func (r *Ruleset) getOrigin(id string) *OriginDefinition { return r.book.getOrigin(id) }

func (r *Ruleset) getOriginBenefit(benefitID string) *OriginBenefit {
	return r.book.getOriginBenefit(benefitID)
}

func (r *Ruleset) raceEntryByID(id string) *RaceAttributeEntry {
	return r.book.raceEntryByID(id)
}

func (r *Ruleset) isTormentaPower(id string) bool { return r.book.isTormentaPower(id) }

// classPowerAtLevel é um poder de classe que a ficha tem, com o nível dela NA CLASSE do poder: é dele que
// sai o teto de degraus do impulso e o escalonamento por nível de classe dos modificadores.
type classPowerAtLevel struct {
	*ClassPower
	ClassLevel int
}

// ownedPowersOfEveryClass são os poderes de classe que a ficha tem, na ordem das classes e, dentro de cada uma,
// na do `ownedClassPowers`. É o laço que todo leitor de poder de classe fazia à mão — ler as escolhas, percorrer
// as classes, pegar os poderes de cada uma — escrito uma vez.
//
//	for _, power := range r.ownedPowersOfEveryClass(ch) { … power.Boost … power.ClassLevel … }
func (r *Ruleset) ownedPowersOfEveryClass(ch Character) []classPowerAtLevel {
	chosen := parseChoiceSet(ch.ClassPowers)
	choices := parseClassChoices(ch.ClassChoices)
	var out []classPowerAtLevel
	for _, entry := range ch.Classes {
		for _, power := range r.ownedClassPowers(entry.ClassName, entry.Level, chosen.has, choices[entry.ClassName], ch.Training) {
			out = append(out, classPowerAtLevel{ClassPower: power, ClassLevel: ch.Training.ClassLevelOf(power.ID, entry.Level)})
		}
	}
	return out
}

func (r *Ruleset) ownedClassPowers(
	className string, classLevel int, chosen map[string]bool, choice ClassChoiceSelections,
	training *Training,
) []*ClassPower {
	return r.book.ownedClassPowers(className, classLevel, chosen, choice, training)
}
