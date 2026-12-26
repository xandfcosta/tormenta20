package sheet

import (
	"encoding/json"
	"slices"
	"testing"

	"t20engine/domain/engine"
)

// A FORMA GRAVADA COM A GRAFIA ANTIGA continua valendo: a linha do tempo não se reescreve, e o fato que diz "perfuracao" chega
// ao motor como a "perfuração" que a redução reconhece.
func TestAWildShapeRecordedWithTheOldSpellingStillReads(t *testing.T) {
	for recorded, want := range map[string]string{"perfuracao": "perfuração", "perfuração": "perfuração", "corte": "corte"} {
		var fact WildShapeTaken
		if err := json.Unmarshal([]byte(`{"form":"feroz","tier":"normal","damageType":"`+recorded+`"}`), &fact); err != nil {
			t.Fatalf("ler o fato: %v", err)
		}
		shape := fact.engineShape()
		if shape.DamageType != want || !slices.Contains(engine.WildShapeDamageTypes, shape.DamageType) {
			t.Errorf("a forma gravada com %q chega ao motor com %q, e devia ser %q", recorded, shape.DamageType, want)
		}
	}
}
