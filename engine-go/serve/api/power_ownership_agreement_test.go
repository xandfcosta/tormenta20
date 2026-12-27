package api

import (
	"context"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
)

// O MOTOR E A FICHA RESPONDEM A MESMA COISA A "ESTA FICHA TEM O PODER?".
//
// São duas perguntas que precisam ser uma só. O motor responde para as regras da
// mesa ("tem o poder X", `Ruleset.OwnsPower`); a ficha responde para a aba Poderes,
// o Usar, a postura e o bônus cumulativo (`sheet.OwnsPower`, a lista da aba). Quando
// elas discordam, a mesma ficha ganha o bônus da regra da mesa e não consegue usar
// o poder, ou o contrário, sem erro em lugar nenhum.
//
// A comparação é por PROCEDÊNCIA, porque o motor só responde pelas que uma regra da
// mesa pode exigir: classe (pelo nível NA classe), geral, o que a origem deixou
// escolher, e a devoção. Raça, benefício de origem e encanto de item são da ficha só.
//
// # Por que sobre a SEMENTE
//
// Pela razão do `TestTheBatchPoolsMatchTheOneByOnePools`: quem separa as respostas
// é o DADO — o multiclasse, o poder escolhido acima do nível, a origem que escolhe
// um poder —, e o elenco da semente já tem esses casos.
func TestTheEngineAndTheSheetAgreeOnEveryProvenanceOfAPower(t *testing.T) {
	s := newTestServer(t)
	applySeedFile(t, s)
	ctx := context.Background()

	ids := []string{}
	for id := range book.ClassPowers() {
		ids = append(ids, id)
	}
	for id := range book.GeneralPowers() {
		ids = append(ids, id)
	}
	for _, power := range book.DivinePowers() {
		ids = append(ids, power.ID)
	}
	measured := 0
	for _, row := range allCharacters(t, s) {
		dto, err := s.sheetRules().LoadCharacter(ctx, row)
		if err != nil {
			t.Fatalf("carregar a ficha %d: %v", row.ID, err)
		}
		ec, err := sheet.EngineCharacterFrom(dto)
		if err != nil {
			t.Fatalf("converter a ficha %d: %v", row.ID, err)
		}
		// A lista da ficha UMA vez por personagem: o `sheet.OwnsPower` a monta inteira a cada id perguntado.
		onTheSheet := map[string]bool{}
		for _, owned := range sheet.OwnedPowers(dto) {
			onTheSheet[owned.ID] = true
		}
		for _, id := range ids {
			engineSays, sheetSays := dto.Ruleset.OwnsPower(ec, id), onTheSheet[id]
			if engineSays {
				measured++
			}
			if engineSays == sheetSays {
				continue
			}
			t.Errorf("%s (ficha %d), poder %s: o motor diz %v e a ficha diz %v — as regras da mesa "+
				"e a aba Poderes respondem diferente a quem tem o poder", row.Name, row.ID, id, engineSays, sheetSays)
		}
	}
	if measured == 0 {
		t.Fatal("nenhuma ficha da semente tem poder de classe ou geral — o guarda não mediu nada")
	}
}

// O PODER ESCOLHIDO ACIMA DO NÍVEL não é de ninguém, dos dois lados. A semente não tem uma ficha assim, e um motor
// que lesse só a coluna dos escolhidos passaria pelo teste de cima: o bárbaro 3 casaria a regra da mesa que exige o
// Totem Espiritual, que pede o 4º nível (p42).
func TestAPowerChosenAboveTheLevelIsNobodys(t *testing.T) {
	const spiritTotem = "class.barbaro.totem-espiritual"
	f := newSceneFixture(t)
	for level, owns := range map[int64]bool{3: false, 4: true} {
		id := seedCharacterAtLevel(t, f.s, f.player, "Kruk", "Bárbaro", level, 0, 0)
		dto := forgedSheet(t, f, id)
		dto.ClassPowers = `["` + spiritTotem + `"]`
		ec, err := sheet.EngineCharacterFrom(dto)
		if err != nil {
			t.Fatal(err)
		}
		if got := dto.Ruleset.OwnsPower(ec, spiritTotem); got != owns {
			t.Errorf("bárbaro %d com o Totem Espiritual escolhido: o motor diz %v, e o certo é %v", level, got, owns)
		}
		if got := sheet.OwnsPower(dto, spiritTotem); got != owns {
			t.Errorf("bárbaro %d com o Totem Espiritual escolhido: a ficha diz %v, e o certo é %v", level, got, owns)
		}
	}
}
