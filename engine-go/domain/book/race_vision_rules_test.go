package book

import "testing"

// A VISÃO ESTÁ ESCRITA EM DOIS LUGARES do livro em Go: na coluna da raça, que o acervo do mestre lê, e no efeito em texto da
// habilidade, que a ficha lê — e que a Memória Póstuma leva junto (p29). As duas têm de concordar.
func TestEveryRaceVisionIsWrittenInAnAbility(t *testing.T) {
	seen := 0
	for _, race := range racesFromTranscript() {
		written := map[string]bool{}
		for _, ability := range RaceTraitsByKey()[race.ID].Abilities {
			for _, effect := range ability.WordedEffects {
				if effect.Category == WordedSense {
					written[effect.Text] = true
				}
			}
		}
		for text, column := range map[string]bool{"Visão no escuro": race.Darkvision, "Visão na penumbra": race.LowLightVision} {
			if column {
				seen++
			}
			if written[text] != column {
				t.Errorf("%s: a coluna da raça diz %v para %q, e os efeitos em texto das habilidades dizem %v; acerte o que não bate com o livro",
					race.Name, column, text, written[text])
			}
		}
	}
	if seen < 9 {
		t.Fatalf("só %d raças com visão medidas: o catálogo não carregou", seen)
	}
}
