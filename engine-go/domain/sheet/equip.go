package sheet

import (
	"fmt"
	"slices"
	"strings"

	"t20engine/domain/engine"
	"t20engine/infra/db/sqlcgen"
)

// AS REGRAS DE EQUIPAR: o eixo do item, os dois tetos do livro e a conta de
// espaços.
//
// Elas moram no `sheet` e não num pacote novo porque é aqui que a ficha já
// mora: o `CharacterDTO` e o `Compute` estão ao lado, e os três imports que
// estas regras precisam — `engine`, `sqlcgen`, `platform` — já eram os
// permitidos deste pacote. Um `character` só para elas colidiria com o `sheet`
// sem comprar nada.
//
// Os TETOS são do livro: no máximo duas mãos ocupadas e quatro vestidos
// (p141), e as duas patas insetoides de quem as arma (p137), que não são mão.
// Não há casa de corpo em T20 — nada de elmo, botas e anel numa boneca —, e é
// por isso que a regra conta mãos, vestidos e patas em vez de posições.

const (
	HandsLimit  = 2
	VestedLimit = 4
)

// HandsFor são as mãos que um lugar de equipar ocupa: uma para `wielded`, duas
// para `wielded2`, nenhuma para o resto (p141).
//
// Exportada porque a tira da Mochila conta as mãos ocupadas para escrever o
// "3/2" que denuncia o estouro, e essa conta tem de sair da MESMA tabela que
// decide a recusa. Um segundo mapa na tela daria um painel que diz caber o que
// o servidor recusa — ou o contrário.
//
// @example HandsFor("wielded2") // 2
func HandsFor(slot string) int {
	switch slot {
	case "wielded":
		return 1
	case "wielded2":
		return 2
	default:
		return 0
	}
}

// allowedEquipStates diz quais estados um item pode ocupar, a partir do eixo dele.
func allowedEquipStates(equip string) []string {
	switch equip {
	case "vested":
		return []string{"vested"}
	case "wielded":
		return []string{"wielded", "wielded2"}
	default:
		return nil
	}
}

// EquipAxisError cobra que o `equipped` caiba no eixo do item do catálogo.
//
// Devolve DUAS mensagens — a do topo e a do campo — e as duas vêm vazias quando
// a troca é válida e quando o item é inventado ou desconhecido. Vestir o que o
// livro manda empunhar é a regra da mesa "vale como empunhado", e quem a
// pergunta é a cena (`vestsByTableRule`). Duas porque quem mostra decide:
// o formulário põe a do campo ao lado da linha, a API JSON responde a do topo.
func EquipAxisError(catalog *engine.CatalogItem, equipped string) (topMsg, fieldMsg string) {
	if catalog == nil {
		return "", ""
	}
	allowed := allowedEquipStates(catalog.Equip)
	if contains(allowed, equipped) {
		return "", ""
	}
	expected := "null (item is not equippable)"
	field := fmt.Sprintf("%q não é equipável", catalog.Name)
	if len(allowed) > 0 {
		expected = "null | " + quoteJoin(allowed)
		field = fmt.Sprintf("%q só aceita %s", catalog.Name, strings.Join(allowed, " ou "))
	}
	top := fmt.Sprintf("equipped '%s' is invalid for %q (equip axis '%s') — expected %s",
		equipped, catalog.Name, catalog.Equip, expected)
	return top, field
}

// EquipLimitError aplica os dois tetos do livro sobre os OUTROS itens já
// equipados. Devolve "" quando cabe.
func EquipLimitError(otherEquipped []string, incoming string) string {
	vested, hands, legs := 0, 0, 0
	for _, s := range otherEquipped {
		if s == "vested" {
			vested++
		}
		if s == engine.LegSlot {
			legs++
		}
		hands += HandsFor(s)
	}
	// A PATA não é mão: as duas da Membros Extras têm teto próprio (p137).
	if incoming == engine.LegSlot && legs+1 > engine.LegsLimit {
		return fmt.Sprintf("Limite de %d patas atingido", engine.LegsLimit)
	}
	if incoming == "vested" {
		vested++
	}
	if vested > VestedLimit {
		return fmt.Sprintf("Limite de %d itens vestidos atingido", VestedLimit)
	}
	if hands+HandsFor(incoming) > HandsLimit {
		return fmt.Sprintf("Limite de %d mãos atingido", HandsLimit)
	}
	return ""
}

// EquipLimitErrorOver é o `EquipLimitError` sobre as LINHAS do banco, com o
// item que está sendo trocado fora da conta (`excludeItemID`, 0 = nenhum).
//
// Ela existe porque o laço que filtra as linhas estava escrito duas vezes, e as
// duas versões precisam pular exatamente as mesmas duas coisas: o próprio item e
// a coluna nula. Um filtro repetido é um filtro que diverge; este decide QUAIS
// itens entram na conta dos tetos, que é a parte da regra que o
// `EquipLimitError` sozinho não vê.
func EquipLimitErrorOver(equipped []sqlcgen.ListEquippedItemsRow, excludeItemID int64, incoming string) string {
	others := make([]string, 0, len(equipped))
	for _, e := range equipped {
		if e.ID == excludeItemID || !e.Equipped.Valid {
			continue
		}
		others = append(others, e.Equipped.String)
	}
	return EquipLimitError(others, incoming)
}

// MaxItemQuantity é o teto da quantidade de uma linha da mochila.
const MaxItemQuantity = 9999

// MaxItemNameLength é o teto, em letras, do nome de uma linha da mochila: o do item caseiro e o que o
// mestre dá ao item que entrega.
const MaxItemNameLength = 80

// SlotsNotMultiple diz se o espaço NÃO é um múltiplo finito de 0,5.
//
// A carga conta de meio em meio (uma adaga ocupa 1, um bálsamo 0,5), então um
// item de 0,3 espaço não é do livro — e um infinito quebraria a soma inteira.
func SlotsNotMultiple(slots float64) bool {
	doubled := slots * 2
	return doubled != float64(int64(doubled))
}

// contains é a única checagem de pertencimento do arquivo; o corpo é o
// `slices.Contains`.
func contains(xs []string, x string) bool {
	return slices.Contains(xs, x)
}

func quoteJoin(xs []string) string {
	q := make([]string, len(xs))
	for i, x := range xs {
		q[i] = "'" + x + "'"
	}
	return strings.Join(q, " | ")
}
