package sheetui

import (
	"reflect"
	"testing"

	"t20engine/serve/web/ds"
)

// NENHUM CAMPO DA LINHA SE PERDE A CAMINHO DA TELA. O desenho lê a `ds.SumTerm`, e um campo esquecido na tradução
// não estoura: a nota que explica o −5 ou o risco da parcela que não entrou some, e a conta deixa de fechar para
// quem a lê.
func TestEveryFieldOfABreakdownRowReachesTheSum(t *testing.T) {
	row := breakdownRow{Label: "Armadura", Value: "-5", Note: "penalidade", Muted: true, Dropped: true}
	want := ds.SumTerm{Label: "Armadura", Value: "-5", Note: "penalidade", Muted: true, Dropped: true, Penalty: true}

	for i, field := 0, reflect.ValueOf(row); i < field.NumField(); i++ {
		if field.Field(i).IsZero() {
			t.Fatalf("o campo %s da `breakdownRow` está vazio neste caso: preencha-o e diga o que ele vira na conta",
				field.Type().Field(i).Name)
		}
	}
	sameTerms(t, "a linha com todos os campos", sumTermsOf([]breakdownRow{row}), []ds.SumTerm{want})
	sameTerms(t, "a parcela que soma", sumTermsOf([]breakdownRow{{Label: "Escudo", Value: "+2"}}),
		[]ds.SumTerm{{Label: "Escudo", Value: "+2"}})
}
