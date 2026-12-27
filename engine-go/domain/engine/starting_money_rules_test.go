package engine

import (
	"slices"
	"strings"
	"testing"
)

// TestTheStartingPurseFollowsTable31 — Tabela 3-1: Dinheiro Inicial (p140).
//
// Os números são escritos na mão, colhidos do livro: as três pontas da tabela
// mais uma linha do meio de cada coluna impressa.
func TestTheStartingPurseFollowsTable31(t *testing.T) {
	cases := []struct {
		level int
		tibar int
	}{
		{2, 300},      // a primeira linha com valor
		{5, 2_000},    // meio da coluna da esquerda
		{10, 13_000},  // fim da coluna da esquerda
		{11, 19_000},  // começo da coluna da direita
		{20, 260_000}, // a última linha
	}
	for _, tc := range cases {
		tibar, err := StartingMoneyForLevel(tc.level)
		if err != nil {
			t.Errorf("nível %d: %v", tc.level, err)
			continue
		}
		if tibar != tc.tibar {
			t.Errorf("nível %d: T$ %d, esperado T$ %d", tc.level, tibar, tc.tibar)
		}
	}
}

// TestTheFirstLevelHasNoTableValue: a linha "1º 4d6" é a única sem número,
// e pedi-la em vez de rolar tem de doer.
func TestTheFirstLevelHasNoTableValue(t *testing.T) {
	_, err := StartingMoneyForLevel(1)
	if err == nil {
		t.Fatal("o 1º nível devolveu valor de tabela; ele rola 4d6")
	}
	if !strings.Contains(err.Error(), "4d6") {
		t.Errorf("a mensagem não diz o que fazer no lugar: %q", err)
	}
}

// TestALevelOutsideTheTableNamesTheOffendingValue: 0 e 21 não existem no livro, e a
// mensagem carrega o número que chegou.
func TestALevelOutsideTheTableNamesTheOffendingValue(t *testing.T) {
	for _, level := range []int{0, 21, -3} {
		_, err := StartingMoneyForLevel(level)
		if err == nil {
			t.Errorf("nível %d passou pela Tabela 3-1", level)
			continue
		}
		if !strings.Contains(err.Error(), "1 a 20") {
			t.Errorf("nível %d: a mensagem não diz a faixa esperada: %q", level, err)
		}
	}
}

// A BOLSA DO 1º NÍVEL É 4d6 (p140): quatro dados de seis faces, somados. O dado é o do teste porque um sorteio real
// deixa passar um 3d6 quase sempre: ele só sai da faixa quando dá 3.
func TestThePurseIsTheSumOfFourSixSidedDice(t *testing.T) {
	var asked []int
	next := []int{1, 6, 2, 5}
	tibar, err := RollNotationWith(StartingMoneyDice, func(faces int) (int, error) {
		asked = append(asked, faces)
		return next[(len(asked)-1)%len(next)], nil
	})
	if err != nil {
		t.Fatalf("rolar: %v", err)
	}
	if !slices.Equal(asked, []int{6, 6, 6, 6}) || tibar != 14 {
		t.Errorf("a bolsa pediu dados de %v faces e deu T$ %d; want quatro de 6 e T$ 14", asked, tibar)
	}
	// O dado de verdade: a bolsa sorteada cabe nos quatro.
	if tibar, err := RollStartingMoney(); err != nil || tibar < 4 || tibar > 24 {
		t.Errorf("a bolsa sorteada deu T$ %d (%v), fora de 4 a 24", tibar, err)
	}
}
