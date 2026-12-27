package engine

import (
	"path/filepath"
	"testing"
)

// O MÁXIMO ESCRITO À MÃO NA FIXTURE TEM DE SER O MÁXIMO DERIVADO.
//
// O `hpMax` e o `mpMax` do bloco `char` de cada oráculo saem verbatim do `_fixtures.json`, e o `genoracle` recalcula
// tudo menos eles. O app não os lê: o máximo do personagem é sempre derivado. Eles ficam como segunda conferência. O
// `vitals` do mesmo arquivo é regravado pelo próprio motor, então um poço que mude por engano passa pela paridade
// assim que o oráculo é regenerado, e só o número escrito à mão o acusa.
//
// O teste conta COMPARAÇÕES: um extrator que parasse de achar o `char` daria zero divergências.
func TestTheStoredMaxMatchesTheDerivedMax(t *testing.T) {
	dir := filepath.Clean(filepath.Join(mustWd(t), "..", "..", "parity"))
	catalogs := primeBook(t)
	compared := 0

	for _, slug := range parityOracleSlugs(t, dir) {
		t.Run(slug, func(t *testing.T) {
			var oracle struct {
				Char struct {
					Character
					HpMax int `json:"hpMax"`
					MpMax int `json:"mpMax"`
				} `json:"char"`
			}
			readJSON(t, filepath.Join(dir, slug), &oracle)

			derived := BookRuleset(catalogs).VitalsForCharacter(oracle.Char.Character)
			compared++
			if oracle.Char.HpMax != derived.PvMax {
				t.Errorf("PV máximo da fixture %d, derivado %d (diferença de %d).\n"+
					"Se a regra mudou de propósito, corrija o número à mão na fixture; se não, o motor errou o poço.",
					oracle.Char.HpMax, derived.PvMax, oracle.Char.HpMax-derived.PvMax)
			}
			if oracle.Char.MpMax != derived.PmMax {
				t.Errorf("PM máximo da fixture %d, derivado %d (diferença de %d).\n"+
					"Se a regra mudou de propósito, corrija o número à mão na fixture; se não, o motor errou o poço.",
					oracle.Char.MpMax, derived.PmMax, oracle.Char.MpMax-derived.PmMax)
			}
		})
	}

	if compared != parityOracleCount {
		t.Fatalf("o guarda comparou %d personagens de %d — o extrator do `char` parou de casar,\n"+
			"e zero divergências não quer dizer nada quando nada foi lido.", compared, parityOracleCount)
	}
}
