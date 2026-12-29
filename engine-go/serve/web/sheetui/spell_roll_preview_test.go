package sheetui

import (
	"slices"
	"strings"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
)

// previewOfTheBook é a prévia de uma magia do livro numa ficha sem poder nenhum, com o catalisador `catalogID` na mão.
func previewOfTheBook(t *testing.T, spellID, catalogID string, augments ...sheet.AugmentPick) spellRollPreview {
	t.Helper()
	spell, known := book.SpellByID(spellID)
	if !known {
		t.Fatalf("a magia %q não existe", spellID)
	}
	dto, picks := sheet.CharacterDTO{}, sheet.CastPicks{Augments: augments}
	if catalogID != "" {
		wielded := "wielded"
		dto.Items = []sheet.ItemDTO{{ID: 7, Name: catalogID, CatalogID: &catalogID, Equipped: &wielded, Quantity: 1}}
		picks.CatalystItem = 7
	}
	return spellRollPreviewOf(dto, sheet.SpellRollPowers{}, sheet.SpellOnTheSheet{Known: true, Spell: spell}, picks)
}

// A PRÉVIA ACOMPANHA AS ESCOLHAS: o aumento soma, o que muda troca a parcela, o aumento sem tipo ganha a dele, e a do
// catalisador é a última, com a marca de que é a mais.
func TestThePreviewFollowsTheChoices(t *testing.T) {
	pick := func(index, stacks int) sheet.AugmentPick {
		return sheet.AugmentPick{AugmentIndex: index, Stacks: stacks}
	}
	for _, c := range []struct {
		name, spell, catalyst string
		augments              []sheet.AugmentPick
		parts                 []string
		help                  string
	}{
		{"sem escolha", "bola-de-fogo", "", nil, []string{"6d6 de fogo"}, ""},
		{"o aumento, por repetição", "bola-de-fogo", "", []sheet.AugmentPick{pick(0, 2)}, []string{"10d6 de fogo"}, ""},
		{"o que muda troca o dado", "bola-de-fogo", "", []sheet.AugmentPick{pick(1, 1)}, []string{"3d6 de fogo"}, ""},
		{"a baga é a última", "bola-de-fogo", "baga-de-fogo", nil, []string{"6d6 de fogo", "1d6 de fogo a mais"}, ""},
		{"o catalisador que sobe o dado", "bola-de-fogo", "essencia-abissal", nil, []string{"6d8 de fogo"}, ""},
		{"os dardos valem em vez do dado (p196)", "lanca-ignea-de-aleph", "", []sheet.AugmentPick{pick(1, 1)}, nil, "Conjurar cria 4 × Dardo de lava"},
		{"o dado que não sai na conjuração", "toque-vampirico", "", []sheet.AugmentPick{pick(2, 1)}, nil, "role pelo texto dele"},
		{"o catalisador que não serve à escolha", "curar-ferimentos", "baga-de-fogo", nil, nil, "Baga-de-fogo não m"},
	} {
		t.Run(c.name, func(t *testing.T) {
			preview := previewOfTheBook(t, c.spell, c.catalyst, c.augments...)
			var written []string
			for _, part := range preview.Parts {
				written = append(written, part.Written)
			}
			if !slices.Equal(written, c.parts) {
				t.Errorf("a prévia escreve %q; want %q", written, c.parts)
			}
			if c.help == "" && preview.Help != "" || !strings.Contains(strings.ToLower(preview.Help), strings.ToLower(c.help)) {
				t.Errorf("embaixo a prévia diz %q; want %q", preview.Help, c.help)
			}
		})
	}
}

// Toda conjuração cabe nos campos "ou rolei" da folha: a parcela que passasse deles seria rolada sem aparecer.
func TestEveryCastFitsTheHandFields(t *testing.T) {
	for _, spell := range book.Catalogs().Spells {
		if len(spell.Rolls) == 0 {
			continue
		}
		most, untyped := len(spell.Rolls), 0
		for _, augment := range spell.Augments {
			most = max(most, len(augment.Rolls))
			for _, add := range augment.Adds {
				if add.Kind == "" {
					untyped++
				}
			}
		}
		if total := most + untyped + 1; total > spellHandFields {
			t.Errorf("%s pode rolar %d parcelas com o catalisador, e a folha tem %d campos", spell.Name, total, spellHandFields)
		}
	}
}
