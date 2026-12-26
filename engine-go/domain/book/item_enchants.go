package book

import (
	"fmt"
	"slices"
	"strings"

	"t20engine/domain/engine"
)

// O ENCANTO DO ITEM: quem cabe, quantos cabem, e o que exige o quê (p333-339).
//
// A regra mora no LIVRO e não numa cena, porque ela tem dois chamadores de
// naturezas diferentes: o jogador nunca encanta — quem concede é o mestre —, e
// a escrita dele vem de outra tela. Uma regra escrita dentro de um handler tem
// exatamente um chamador, e o segundo a reescreve de memória.

// slotsDeEncanto é o teto do livro, e ele é o MESMO número que a categoria do
// item mágico: "um item mágico menor possui um encanto, um médio possui dois e
// um item mágico maior possui três encantos" (p334), e a p334 ainda chama três
// de "o máximo possível".
//
// Por isso não há tamanho a guardar na arma: a CONTAGEM é a categoria.
const slotsDeEncanto = 2 + 1

// EnchantSlots é o teto de encantos de um item, contado por peso, para a tela que o mostra ("2 de 3").
const EnchantSlots = slotsDeEncanto

// EnchantsThatFit são os encantos que a FAMÍLIA do item aceita, pelo nome: a Tabela 8-8 para a arma, a 8-10
// para a armadura e o escudo (p335-339). Vazio para o item que não aceita encanto nenhum.
//
//	EnchantsThatFit(*ItemByID("espada-longa")) // Ameaçadora, Anticriatura, …, Venenosa
func EnchantsThatFit(item Item) []Item {
	out := []Item{}
	for _, entry := range Catalogs().Items {
		if encantoDeItem[entry.Category] && aceitaEncanto(item, entry) {
			out = append(out, entry)
		}
	}
	slices.SortStableFunc(out, func(a, b Item) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// encantoDeItem são as duas categorias de encanto do livro, uma por tabela.
var encantoDeItem = map[string]bool{"weapon-enchant": true, "armor-enchant": true}

// ItemFamily é a classificação grossa que o `appliesTo` do catálogo usa:
// quatro famílias, e a última é o resto — arma, armadura, escudo e vestuário.
//
// Ela morava privada na Mochila e ganhou um segundo chamador quando o item
// COMPOSTO chegou (p337, p340): o guarda da composição pergunta a mesma coisa
// que o diálogo de melhorias, e a resposta tem de ser uma só.
//
// @example book.ItemFamily(*book.ItemByID("espada-longa")) // "weapon"
func ItemFamily(item Item) string { return engine.ItemFamilyOf(item.Category) }

// FitsOverlayFamily diz se a SOBREPOSIÇÃO serve à família do item.
//
// Sobreposição sem `appliesTo` serve a qualquer um: o catálogo usa o campo para
// restringir, e a ausência dele é "não restringe". O esotérico é vestuário para a melhoria e "esoteric" para o material.
//
// @example book.FitsOverlayFamily(*book.ItemByID("espada-longa"), *book.ItemByID("material-adamante")) // true
func FitsOverlayFamily(item, overlay Item) bool {
	if len(overlay.AppliesTo) == 0 {
		return true
	}
	family := ItemFamily(item)
	for _, accepted := range overlay.AppliesTo {
		if accepted == family || (accepted == "esoteric" && item.Esoteric) {
			return true
		}
	}
	return false
}

// aceitaEncanto responde se a FAMÍLIA do item é uma das que o encanto aceita.
//
// Quem declara é o próprio encanto, no `appliesTo` que ele já carrega — a mesma
// lista que a melhoria e o material usam. Uma segunda tabela aqui diria a mesma
// coisa com outras palavras, e as duas divergiriam.
func aceitaEncanto(item, encanto Item) bool {
	for _, familia := range encanto.AppliesTo {
		switch familia {
		case "weapon":
			if item.Weapon != nil {
				return true
			}
		case "armor":
			if item.Armor != nil {
				return true
			}
		case "shield":
			if item.Shield != nil {
				return true
			}
		}
	}
	return false
}

// FitsItemEnchants é a recusa do servidor para um conjunto de encantos.
//
// Ela confere quatro coisas: que a FAMÍLIA do item é uma que aquele encanto
// aceita, que cada id é encanto do livro, que o conjunto cabe no teto, e que
// cada pré-requisito está no MESMO conjunto.
//
// São DUAS TABELAS, e é isso que a primeira conferência passou a perguntar: a
// 8-8 é de armas (p335) e a 8-10 é de armaduras e escudos (p338). Um encanto de
// armadura numa espada não é um encanto a mais — é outro verbete do livro.
//
// O TETO conta por PESO e não por quantidade: três encantos da Tabela 8-8
// "contam como dois", e o asterisco deles é regra — dois desses já enchem a
// arma. Contar linhas deixaria passar uma espada com três Magníficas.
//
// E o PRÉ-REQUISITO se confere contra o conjunto ESCOLHIDO, e não contra o que
// a arma já tinha: quem grava manda o conjunto inteiro, e conferir contra o
// estado anterior deixaria tirar o pré-requisito e manter o dependente no mesmo
// pedido.
//
// O ITEM ESPECÍFICO entra na conta com o que o verbete já traz (p337, p340): a
// Vingadora sagrada é uma "espada longa formidável", e a Formidável dela ocupa
// um dos três e cumpre o pré-requisito da Magnífica. O pedido traz só o que se
// acrescenta, porque o verbete não se grava — e por isso o mesmo encanto do
// verbete não entra de novo. O artefato continua sem teto, pela razão do
// `FitsFoundItemEnchants`.
//
// @example book.FitsItemEnchants(book.ItemByID("espada-longa"), []string{"encanto-formidavel"})
func FitsItemEnchants(catalog *Item, ids []string) error {
	builtIn := BuiltInEnchants(catalog)
	for _, id := range ids {
		if slices.Contains(builtIn, id) {
			return fmt.Errorf("%q já vem com %q no verbete, e o mesmo encanto não entra duas vezes",
				catalog.Name, enchantNameByID(id))
		}
	}
	all := append(slices.Clone(builtIn), ids...)
	if catalog != nil && catalog.Artifact {
		if _, err := cabeNaFamilia(catalog, ids); err != nil {
			return err
		}
	} else if err := cabeNaFamiliaEnoTeto(catalog, all); err != nil {
		return err
	}
	return cumpreOsPreRequisitos(ids, all)
}

// BuiltInEnchants são os encantos que o verbete do item específico já traz (p337, p340), que a ficha não grava
// e o teto conta. Nada, para o item comum.
//
//	book.BuiltInEnchants(book.ItemByID("vingadora-sagrada")) // ["encanto-formidavel"]
func BuiltInEnchants(item *Item) []string {
	if item == nil || item.ComposedOf == nil {
		return nil
	}
	return item.ComposedOf.Enchants
}

// EnchantWeight é o peso de um conjunto de encantos, como o teto o conta: os do asterisco pesam dois (p334).
//
//	book.EnchantWeight([]string{"encanto-formidavel", "encanto-magnifica"}) // 3
func EnchantWeight(ids []string) int {
	weight := 0
	for _, id := range ids {
		if enchant := ItemByID(id); enchant != nil {
			weight += max(enchant.CountsAs, 1)
		}
	}
	return weight
}

func enchantNameByID(id string) string {
	if enchant := ItemByID(id); enchant != nil {
		return enchant.Name
	}
	return id
}

// FitsFoundItemEnchants é a mesma recusa SEM o pré-requisito, para o item que o
// livro entrega PRONTO — o específico das Tabelas 8-9 e 8-11 (p337, p340).
//
// # Por que o pré-requisito não vale para ele
//
// Ele é regra de QUEM MONTA: *"Pré-requisito: formidável"* (p336) diz o que
// escolher antes do quê, e quem escolhe é o mestre encantando uma arma. Um item
// específico não foi montado por ninguém — ele foi ACHADO, e o verbete diz do
// que ele é feito.
//
// E o livro se contradiz se a regra for aplicada: o Cajado do Poder é um
// *"bordão defensor magnífico"*, e a Magnífica conta como DOIS. Acrescentar a
// Formidável para satisfazer o pré-requisito daria peso 4 num item cujo teto é
// 3 — a composição que o livro escreve já está exatamente no teto.
//
// A FAMÍLIA continua valendo sempre, porque ela é propriedade do ITEM e não de
// quem o montou. O TETO vale para todo item achado MENOS o artefato, e o motivo
// está abaixo.
//
// # O artefato não tem teto, e isso é da p334
//
// O três não é um limite de potência: é o fim de uma tabela de PREÇO. A p334
// escreve "um item mágico menor possui um encanto, um médio possui dois e um
// item mágico maior possui três encantos. O preço e a CD do teste de Ofício
// aumentam de acordo com o número de encantos" — o teto é o último degrau da
// escada de fabricação, e o "o máximo possível" da página aparece dentro de uma
// conta de T$ e de CD de Ofício.
//
// O artefato não está nessa escada. A p346 é explícita: "não há tabelas para
// geração aleatória de artefatos, NEM CUSTO PARA FABRICÁ-LOS". Sem preço e sem
// teste de Ofício, o eixo pelo qual o teto cresce não existe para ele — e a
// Espada-Deus, que a p346 escreve como "espada longa atroz precisa pungente
// ameaçadora magnífica veloz", tem peso 4 porque a Magnífica conta dois. Aplicar
// o teto a ela seria recusar o item que o livro escreveu.
//
// É a MESMA forma do pré-requisito logo acima: uma regra de quem FABRICA, que
// não alcança quem não foi fabricado.
//
// @example book.FitsFoundItemEnchants(book.ItemByID("cajado-do-poder"), []string{"encanto-defensora", "encanto-magnifica"})
func FitsFoundItemEnchants(catalog *Item, ids []string) error {
	if catalog != nil && catalog.Artifact {
		_, err := cabeNaFamilia(catalog, ids)
		return err
	}
	return cabeNaFamiliaEnoTeto(catalog, ids)
}

// cabeNaFamilia: cada id é encanto do livro e da família do item. Devolve o
// PESO do conjunto, que é a única coisa que o teto precisa saber depois.
func cabeNaFamilia(catalog *Item, ids []string) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	if catalog == nil {
		return 0, fmt.Errorf("item sem verbete não recebe encanto (p333)")
	}
	peso := 0
	for _, id := range ids {
		encanto := ItemByID(id)
		if encanto == nil || !encantoDeItem[encanto.Category] {
			return 0, fmt.Errorf("%q não é um encanto do livro", id)
		}
		if !aceitaEncanto(*catalog, *encanto) {
			return 0, fmt.Errorf("%q não cabe em %q: a tabela dele é de %s (p333-339)",
				encanto.Name, catalog.Name, CategoryName(encanto.Category))
		}
		peso += max(encanto.CountsAs, 1)
	}
	return peso, nil
}

// cabeNaFamiliaEnoTeto: a família, mais os três slots contados por PESO.
func cabeNaFamiliaEnoTeto(catalog *Item, ids []string) error {
	peso, err := cabeNaFamilia(catalog, ids)
	if err != nil {
		return err
	}
	if peso > slotsDeEncanto {
		return fmt.Errorf(
			"são %d encantos de peso em %q, e o livro dá no máximo %d (p334) — "+
				"a Energética, a Lancinante e a Magnífica contam como dois",
			peso, catalog.Name, slotsDeEncanto)
	}
	return nil
}

// cumpreOsPreRequisitos: o "Pré-requisito:" de três verbetes da Tabela 8-8, cobrado de quem se PEDE e
// conferido contra tudo o que o item terá (`present`), o que o verbete traz incluído.
func cumpreOsPreRequisitos(ids, present []string) error {
	for _, id := range ids {
		encanto := ItemByID(id)
		if encanto == nil || encanto.Requires == "" || slices.Contains(present, encanto.Requires) {
			continue
		}
		return fmt.Errorf("%q exige %q na mesma arma (p335-336)", encanto.Name, enchantNameByID(encanto.Requires))
	}
	return nil
}
