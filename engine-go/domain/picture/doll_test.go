package picture

import (
	"math"
	"testing"
)

func TestTheDollHeightIsAPositionInTheRange(t *testing.T) {
	if err := CheckDollHeight(nil); err != nil {
		t.Errorf("a peça com borda foi recusada: %v", err)
	}
	for _, height := range []float64{0, 0.5, 1} {
		if err := CheckDollHeight(&height); err != nil {
			t.Errorf("a posição %v foi recusada: %v", height, err)
		}
	}
	for _, height := range []float64{-0.01, 1.01, math.NaN(), math.Inf(1)} {
		if CheckDollHeight(&height) == nil {
			t.Errorf("a posição %v passou", height)
		}
	}
}
