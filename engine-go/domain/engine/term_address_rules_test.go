package engine

import (
	"testing"
)

// TODO TERMO DO CATÁLOGO TEM ENDEREÇO ÚNICO DENTRO DA FONTE DELE.
//
// É o que faz a situação que o jogador liga ser cirúrgica. Duas contribuições da
// mesma fonte no mesmo endereço não podem ser distinguidas, e ligar uma ligaria
// as duas — sem aviso, com a ficha apenas mostrando um número maior.
//
// MEDIDO quando a regra nasceu: 246 termos, zero colisões. Os discriminadores
// que fazem isso valer são a ESCALA e a CONDIÇÃO — o anão tem `maxPv +2` e
// `maxPv +1 por nível`, e a Força da Natureza do druida tem `pmCost -2` e o
// mesmo `-2` em terreno natural. Sem esses dois campos no endereço, esses são
// justamente os pares que colidiriam.
//
// O DENOMINADOR é afirmado junto: uma varredura que deixasse de achar as fontes
// teria zero colisões, que no terminal é a mesma cor de "está tudo único".
func TestEveryCatalogTermHasAUniqueAddress(t *testing.T) {
	const wantAtLeast = 200

	book := primeBook(t)

	medidos := 0
	visto := map[string]string{} // endereço -> a descrição do primeiro que o ocupou
	// UMA FONTE SE MEDE UMA VEZ. O mesmo benefício de origem (`poder-atraente`,
	// `poder-sentidos-agucados`) é oferecido por VÁRIAS origens, e o coletor o lê
	// uma vez só — o `getOriginBenefit` devolve o primeiro que casa o id. Medir
	// cada cópia acusaria colisão de uma fonte consigo mesma.
	jaMedida := map[string]bool{}
	conferir := func(sourceID, what string, mods []Modifier) {
		if jaMedida[sourceID] {
			return
		}
		jaMedida[sourceID] = true
		for _, m := range mods {
			medidos++
			address := TermID(sourceID, m)
			quem := what + " (amount " + itoaForTest(m.Amount) + ")"
			if antes, taken := visto[address]; taken {
				t.Errorf("dois termos dividem o endereço %q:\n  %s\n  %s\n"+
					"Calar um mataria os dois. Distinga-os pela ESCALA ou pela CONDIÇÃO,\n"+
					"que são os campos que o endereço carrega.", address, antes, quem)
				continue
			}
			visto[address] = quem
		}
	}

	// conferirContra mede uma ALTERNATIVA contra a base da fonte, sem deixá-la no
	// mapa: duas variantes da mesma habilidade nunca convivem numa ficha.
	conferirContra := func(sourceID string, base []Modifier, what string, mods []Modifier) {
		ocupados := map[string]bool{}
		for _, m := range base {
			ocupados[TermID(sourceID, m)] = true
		}
		for _, m := range mods {
			medidos++
			if address := TermID(sourceID, m); ocupados[address] {
				t.Errorf("a variante ocupa um endereço que a BASE da fonte já usa: %q\n  %s",
					address, what)
			}
		}
	}

	for id, item := range book.itemsByID {
		conferir(id, "item "+id, item.Modifiers)
	}
	// A RAÇA É UMA FONTE SÓ: o `raceActiveItems` junta os modificadores de TODAS
	// as habilidades dela num `ActiveItem` com o `race.ID`. Medir habilidade por
	// habilidade deixaria passar duas que disputassem o mesmo endereço.
	//
	// As VARIANTES são a exceção, e por serem alternativas: só uma é escolhida,
	// então duas variantes da mesma habilidade podem ocupar o mesmo endereço sem
	// nunca se encontrarem numa ficha. Cada uma é conferida contra a BASE, e
	// nenhuma contra a outra.
	for id, race := range book.racesByID {
		base := []Modifier{}
		for _, ability := range race.Abilities {
			base = append(base, ability.Modifiers...)
		}
		conferir(id, "raça "+id, base)
		for _, ability := range race.Abilities {
			for _, variant := range ability.Variants {
				conferirContra(id, base, "raça "+id+" variante "+variant.ID, variant.Modifiers)
			}
		}
	}
	for _, origin := range book.origins {
		for _, benefit := range origin.Benefits {
			conferir(benefit.ID, "benefício "+benefit.ID, benefit.Modifiers)
		}
		conferir(origin.UniquePower.ID, "poder único "+origin.UniquePower.ID, origin.UniquePower.Modifiers)
	}
	for _, power := range book.classPowers {
		conferir(power.ID, "poder de classe "+power.ID, power.Modifiers)
	}
	for id, power := range book.generalByID {
		conferir(id, "poder geral "+id, power.Modifiers)
	}
	for id, power := range book.grantedByID {
		conferir(id, "poder concedido "+id, power.Modifiers)
	}

	t.Logf("endereçados %d termos em %d fontes", medidos, len(jaMedida))
	if medidos < wantAtLeast {
		t.Fatalf("a varredura endereçou %d termos e o piso é %d — ela parou de achar as fontes do catálogo",
			medidos, wantAtLeast)
	}
}

// itoaForTest existe só para a mensagem acima não puxar `strconv` para um
// arquivo de teste que não faz mais nada com números.
func itoaForTest(n int) string {
	if n == 0 {
		return "0"
	}
	sign, digits := "", ""
	if n < 0 {
		sign, n = "-", -n
	}
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return sign + digits
}

// UMA ERRATA DO LIVRO NÃO EVAPORA O QUE O JOGADOR LIGOU.
//
// É a razão de o endereço NÃO carregar o valor nem a prosa, e ela não aparece em
// nenhum dos outros casos: os dois lados deles calculam o endereço com a mesma
// função, então incluir o valor os deixaria verdes. O defeito é de TEMPO — o
// jogador liga um termo hoje, o catálogo corrige o número amanhã, e o que ele
// ligou deixa de casar sem uma palavra em lugar nenhum.
//
// O endereço que os condicionais usavam antes da convergência tinha exatamente
// essa fragilidade, e é por isso que ele não sobreviveu.
func TestTheTermAddressSurvivesAnErrataToTheAmount(t *testing.T) {
	doLivro := Modifier{
		Target:    ModifierTarget{K: "expertise", Name: "Luta"},
		Amount:    1,
		BonusType: "untyped",
		Note:      "a frase que a tela mostra",
	}
	errata := doLivro
	errata.Amount = 2
	errata.BonusType = "circumstance"
	errata.Note = "a frase reescrita"

	if antes, depois := TermID("x", doLivro), TermID("x", errata); antes != depois {
		t.Errorf("a errata mudou o endereço do termo:\n  antes:  %q\n  depois: %q\n"+
			"A situação que o jogador ligou deixaria de casar, sem aviso.", antes, depois)
	}

	// E o CONTROLE: o endereço ainda distingue o que PRECISA distinguir, senão
	// ele passaria neste caso sendo constante.
	outroAlvo := doLivro
	outroAlvo.Target = ModifierTarget{K: "expertise", Name: "Pontaria"}
	if TermID("x", doLivro) == TermID("x", outroAlvo) {
		t.Error("dois alvos diferentes deram o mesmo endereço — ele virou constante")
	}
	comEscala := doLivro
	comEscala.Scale = &VitalScale{Per: "level"}
	if TermID("x", doLivro) == TermID("x", comEscala) {
		t.Error("a escala deixou de distinguir — é ela que separa os dois `maxPv` do anão")
	}
	comCondicao := doLivro
	comCondicao.Condition = &ModifierCondition{C: "terrain", Type: "natural"}
	if TermID("x", doLivro) == TermID("x", comCondicao) {
		t.Error("a condição deixou de distinguir — é ela que separa os dois `pmCost` do druida")
	}
}
