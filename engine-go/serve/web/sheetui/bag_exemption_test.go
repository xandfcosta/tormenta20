package sheetui

import (
	"testing"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// O CRACHÁ QUE NÃO ALCANÇA O PORTADOR FICA RISCADO, E DIZ QUEM O ANULOU.
//
// O cartão da armadura anuncia "Deslocamento −3". Desde a ALE-383 o anão é
// isento disso (p20, "Devagar e Sempre"), e o crachá passou a MENTIR para ele.
//
// Sumir com o crachá seria a resposta errada, e a casa já decidiu isso uma vez:
// o `TestBlockedDexterityComesOutAsADimmedRow` mantém a Destreza bloqueada como
// linha zerada porque *"quem veste armadura pesada quer ver POR QUE a Defesa
// não subiu"*. Aqui é o mesmo: quem lê a ficha quer ver que a armadura CUSTARIA
// 3m e que a raça o poupa.
//
// O CONTROLE é o humano com a MESMA armadura: nele o crachá tem de continuar
// ativo e sozinho. Sem ele, uma isenção aplicada a todo mundo passaria por
// "o anão está certo".
func TestTheArmorChipIsStruckForWhoeverIsExemptAndNotForTheRest(t *testing.T) {
	plate := "armadura-completa"
	vested := "vested"
	item := sheet.ItemDTO{Name: "Armadura completa", CatalogID: &plate, Equipped: &vested}

	anao := wearerExemptions{engine.DisplacementIgnoresArmor: "Devagar e Sempre"}

	for _, caso := range []struct {
		quem     string
		exempt   wearerExemptions
		riscado  bool
		companho string
	}{
		{"anão", anao, true, "isento por Devagar e Sempre"},
		{"humano", wearerExemptions{}, false, ""},
	} {
		t.Run(caso.quem, func(t *testing.T) {
			chips := thatGrantsItem(item, caso.exempt)

			achou := false
			for i, chip := range chips {
				// "-3m" e não "-3": o motor conta QUADRADOS e a tela converte de
				// volta, e o crachá ganhou a unidade que lhe faltava (ALE-390).
				if chip.Text != "Deslocamento -3m" {
					continue
				}
				achou = true
				if chip.Inactive != caso.riscado {
					t.Fatalf("%s: o crachá %q veio Inactive=%v, esperava %v",
						caso.quem, chip.Text, chip.Inactive, caso.riscado)
				}
				if caso.companho == "" {
					continue
				}
				if i+1 >= len(chips) || chips[i+1].Text != caso.companho {
					t.Fatalf("%s: faltou o crachá %q logo depois do riscado.\nCrachás: %+v",
						caso.quem, caso.companho, chips)
				}
			}
			if !achou {
				t.Fatalf("%s: o crachá do deslocamento SUMIU do cartão — ele descreve o item e "+
					"tem de ficar.\nCrachás: %+v", caso.quem, chips)
			}
			// O controle de que o cartão não virou outra coisa: a Defesa da
			// armadura continua lá e ativa nos dois casos.
			for _, chip := range chips {
				if chip.Text == "Defesa +10" && chip.Inactive {
					t.Fatalf("%s: a Defesa da armadura foi riscada junto — a isenção vazou", caso.quem)
				}
			}
		})
	}
}

// exemptionsOf lê a habilidade do CATÁLOGO, e o nome que ela devolve é o do
// livro — não um rótulo inventado na tela.
func TestExemptionsComeFromTheRaceCatalogWithTheAbilityName(t *testing.T) {
	dto := sheet.CharacterDTO{Races: []sheet.RaceDTO{{Race: "anao"}}}
	got := exemptionsOf(dto)

	for _, flag := range []string{engine.DisplacementIgnoresArmor, engine.DisplacementIgnoresLoad} {
		if name := got[flag]; name != "Devagar e Sempre" {
			t.Fatalf("a isenção %q do anão veio como %q, esperava %q — o nome sai do `race-defs.json`",
				flag, name, "Devagar e Sempre")
		}
	}
	if len(exemptionsOf(sheet.CharacterDTO{Races: []sheet.RaceDTO{{Race: "humano"}}})) != 0 {
		t.Fatal("o humano veio com isenção: o varredor está pegando habilidade que não concede flag")
	}

	// E O PODER GERAL também concede, desde o Fanático (p128). Ele isenta UMA
	// das duas metades, e o caso prende as duas pontas: a que ele compra e a que
	// ele não compra — sem a segunda, reusar a flag larga do anão passaria.
	catalogs, err := engine.PrimeEngineCatalogs()
	if err != nil {
		t.Fatalf("montar o catálogo: %v", err)
	}
	fanatico := exemptionsOf(sheet.CharacterDTO{ClassPowers: `["fanatico"]`, Ruleset: engine.BookRuleset(catalogs)})
	if name := fanatico[engine.DisplacementIgnoresArmor]; name != "Fanático" {
		t.Errorf("a isenção de armadura do Fanático veio como %q — a Mochila risca o "+
			"modificador dizendo QUEM o anula, e o nome sai do `general-powers.json`", name)
	}
	if name := fanatico[engine.DisplacementIgnoresLoad]; name != "" {
		t.Errorf("o Fanático apareceu isentando a CARGA (por %q), e a p128 só o isenta "+
			"de armaduras pesadas", name)
	}
}
