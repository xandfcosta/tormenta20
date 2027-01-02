package engine

import "testing"

// As regras do improviso, conferidas contra o livro.

// Aleatoriedade se testa pela FAIXA e pela cobertura, não por um valor
// esperado: um gerador que devolvesse sempre 1 passaria num teste de "está
// entre 1 e 6", e um que devolvesse 0 ou 7 quebraria a tabela em silêncio.
func TestTheDieCoversEveryFaceAndNoneBeyondThem(t *testing.T) {
	for _, faces := range []int{6, 20} {
		seen := map[int]int{}
		// 40× as faces dá margem folgada: a chance de uma face não sair em 240
		// rolagens de d6 é de ordem 10^-19.
		for i := 0; i < faces*40; i++ {
			d, err := RollDie(faces)
			if err != nil {
				t.Fatalf("d%d: %v", faces, err)
			}
			if d.Value < 1 || d.Value > faces {
				t.Fatalf("d%d saiu %d — fora da faixa", faces, d.Value)
			}
			if d.Faces != faces {
				t.Errorf("d%d disse ter %d faces", faces, d.Faces)
			}
			seen[d.Value]++
		}
		for f := 1; f <= faces; f++ {
			if seen[f] == 0 {
				t.Errorf("d%d: a face %d nunca saiu em %d rolagens", faces, f, faces*40)
			}
		}
	}
}

// Um `RolaDado(0)` viria de um catálogo torto, e `rand.Int` com máximo zero
// entra em pânico. Recusar é dizer o que houve.
func TestADieWithoutFacesIsRefused(t *testing.T) {
	for _, faces := range []int{0, 1, -3} {
		if _, err := RollDie(faces); err == nil {
			t.Errorf("d%d foi aceito", faces)
		}
	}
}

// Uma ameaça a cada três salas, arredondando PARA CIMA (p264).
//
// O arredondamento é a regra e não um detalhe: sete salas com uma ameaça a cada
// três dão TRÊS, não duas. Duas deixariam a última salinha sem nada, e a regra
// do livro é cota mínima de tensão, não divisão exata.
func TestOneThreatEveryThreeRooms(t *testing.T) {
	cases := map[int]int{1: 1, 3: 1, 4: 2, 6: 2, 7: 3, 9: 3, 10: 4, 50: 17}
	for rooms, want := range cases {
		got, err := PlannedThreats(rooms, 3)
		if err != nil {
			t.Fatalf("%d salas: %v", rooms, err)
		}
		if got != want {
			t.Errorf("%d salas deram %d ameaças, quero %d", rooms, got, want)
		}
	}
}

func TestADungeonWithoutRoomsIsRefused(t *testing.T) {
	if _, err := PlannedThreats(0, 3); err == nil {
		t.Error("masmorra de zero salas foi aceita")
	}
	// Razão zero viria de catálogo torto e daria divisão por zero.
	if _, err := PlannedThreats(6, 0); err == nil {
		t.Error("zero salas por ameaça foi aceito")
	}
}

// Tabela com buraco devolveria a linha errada ou nenhuma, e o mestre leria o
// resultado de outra faixa como se fosse o dele.
func TestAnUncoveredRollIsAnError(t *testing.T) {
	rows := []faixaDeTeste{{1, 2}, {5, 6}}
	if _, err := RowForRoll(rows, 1, "teste"); err != nil {
		t.Errorf("a face 1 está coberta e deu erro: %v", err)
	}
	_, err := RowForRoll(rows, 3, "teste")
	if err == nil {
		t.Fatal("a face 3 não está coberta e passou")
	}
	// A mensagem tem de dizer a tabela E a rolagem: "nenhuma linha" sozinho
	// manda alguém procurar em quatro tabelas.
	if msg := err.Error(); msg == "" || !contem(msg, "teste") || !contem(msg, "3") {
		t.Errorf("a mensagem não localiza o buraco: %q", msg)
	}
}

type faixaDeTeste struct{ min, max int }

func (f faixaDeTeste) Covers(r int) bool { return r >= f.min && r <= f.max }

func contem(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// O 2d12 dos desafios de busca (Tabela 6-6, p279) soma dois dados: a curva é o que faz a Sobrevivência sair mais que o
// Misticismo, e um dado só de 2 a 24 acertaria a faixa e erraria a curva.
func TestRollingTwoDiceSumsThem(t *testing.T) {
	const rolls = 6000
	seen := map[int]int{}
	for range rolls {
		sum, err := RollDice(2, 12)
		if err != nil {
			t.Fatal(err)
		}
		if sum < 2 || sum > 24 {
			t.Fatalf("2d12 saiu %d", sum)
		}
		seen[sum]++
	}
	// O 13 sai uma vez em 12; num dado só de 2 a 24 sairia uma em 23.
	if seen[13] < rolls/16 {
		t.Errorf("o 13 saiu %d vezes em %d: isto não é a soma de dois d12", seen[13], rolls)
	}
}
