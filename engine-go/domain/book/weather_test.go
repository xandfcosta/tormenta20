package book

import (
	"slices"
	"testing"
)

// O clima da p267 traz os efeitos de outro: a neve é como a chuva, e a chuva traz o vento forte. Quem consulta a neve lê
// os três juntos, e o que é do próprio clima vem por último.
func TestAWeatherCarriesTheEffectsOfTheOneItPointsTo(t *testing.T) {
	for _, c := range []struct {
		id                 string
		perception, ranged int
		effects            []string
	}{
		{"chuva", -5, -2, []string{"50% de chance por rodada de apagar chamas ou dissipar névoas"}},
		{"neve", -5, -2, []string{"50% de chance por rodada de apagar chamas ou dissipar névoas", "Terreno difícil"}},
		{"tempestade", -10, -5, []string{"Apaga chamas e dissipa névoas",
			"No início de cada rodada, 10% de chance de um raio atingir uma criatura aleatória: 8d10 de eletricidade"}},
		{"vendaval", 0, -5, []string{"Apaga chamas e dissipa névoas"}},
	} {
		got, ok := WeatherAt(c.id)
		if !ok {
			t.Errorf("o clima %q não existe", c.id)
			continue
		}
		if got.Perception != c.perception || got.RangedAttack != c.ranged || got.NoRangedAttack || !slices.Equal(got.Effects, c.effects) {
			t.Errorf("%s: %+v, quero Percepção %d, à distância %d e %q", c.id, got, c.perception, c.ranged, c.effects)
		}
	}
	for _, id := range []string{"furacao", "tornado"} {
		if got, _ := WeatherAt(id); !got.NoRangedAttack {
			t.Errorf("no %s não se ataca à distância, e veio %+v", id, got)
		}
	}
	if got, ok := WeatherAt("nublado"); ok {
		t.Errorf("o livro não tem o clima nublado, e veio %+v", got)
	}
}

// Ler um clima não mexe no catálogo: a chuva lida duas vezes não acumula o vento.
func TestReadingAWeatherTwiceSaysTheSame(t *testing.T) {
	tables, _ := ImprovTables()
	for _, w := range tables.Weathers {
		first, _ := WeatherAt(w.ID)
		if second, _ := WeatherAt(w.ID); !slices.Equal(first.Effects, second.Effects) || first.RangedAttack != second.RangedAttack {
			t.Errorf("%s: a primeira leitura deu %+v e a segunda %+v", w.Name, first, second)
		}
		if w.Like != "" {
			if _, ok := WeatherAt(w.Like); !ok {
				t.Errorf("%s é como %q, que não existe", w.Name, w.Like)
			}
		}
	}
}
