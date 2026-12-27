package sheet

import (
	"slices"
	"testing"

	"t20engine/domain/book"
)

const soldierPick = "origin-soldado-poder-poder-de-combate-escolha"

// soldier é um Guerreiro 3 da origem Soldado, situado como a ficha se situa em todo gesto.
func soldier(t *testing.T, choices ...LevelChoiceDTO) CharacterDTO {
	t.Helper()
	dto := CharacterDTO{
		Origin: "soldado", OriginChoices: `["` + soldierPick + `","origin-soldado-pericia-luta"]`, Level: 3,
		Classes: []ClassDTO{{ClassName: "Guerreiro", Level: 3}}, Ruleset: bookWorld(t),
	}
	rows := []LevelChoiceDTO{
		{ID: 1, Kind: LevelKindClass, Ref: "Guerreiro"}, {ID: 2, Kind: LevelKindClass, Ref: "Guerreiro"},
		{ID: 3, Kind: LevelKindClass, Ref: "Guerreiro"},
	}
	dto = WithLevelChoices(dto, append(rows, choices...))
	return WithLevelChoices(dto, PlanLevelRows(dto))
}

func levelOfRow(dto CharacterDTO, id int64) int64 {
	for _, row := range dto.LevelChoices {
		if row.ID == id {
			return row.Level
		}
	}
	return -1
}

// A escolha gravada antes, num nível que não é dela, sai dele: é assim que o boot acerta a ficha antiga.
func TestTheOriginPickBelongsToNoLevelAndSurvivesLoweringTheLast(t *testing.T) {
	dto := soldier(t, LevelChoiceDTO{ID: 9, Level: 3, Kind: LevelKindPick, Ref: soldierPick, Pick: "estilo-de-duas-armas"})
	if level := levelOfRow(dto, 9); level != 0 {
		t.Fatalf("o poder da origem ficou no nível %d, e não é de nível nenhum", level)
	}
	loss, _ := LastLevelOf(dto)
	if slices.Contains(loss.RemoveIDs, 9) {
		t.Errorf("descer do nível 3 levaria o poder que a origem deu: %+v", loss)
	}
	outside := ChoicesOutsideTheLevels(dto)
	if len(outside) != 1 || outside[0].Name != "Poder de Combate (escolha)" || outside[0].Detail != "Estilo de Duas Armas" {
		t.Errorf("fora dos níveis saiu %+v", outside)
	}
}

// O Foco em Perícia de graça não ocupa vaga; o segundo, pago, ocupa a do nível. Trocar o de graça não passa a conta
// para o pago.
func TestOnlyThePaidPickOfARepeatablePowerTakesALevel(t *testing.T) {
	focus := func(id int64, skill string) LevelChoiceDTO {
		return LevelChoiceDTO{ID: id, Kind: LevelKindPick, Ref: "foco-em-pericia", Pick: skill}
	}
	guild := func(choices ...LevelChoiceDTO) CharacterDTO {
		dto := soldier(t)
		dto = WithLevelChoices(dto, append(dto.LevelChoices, choices...))
		dto.Origin, dto.OriginChoices = "membro-de-guilda", `["poder-foco-em-pericia"]`
		return WithLevelChoices(dto, PlanLevelRows(dto))
	}
	free := guild(focus(9, "Luta"))
	if level := levelOfRow(free, 9); level != 0 {
		t.Fatalf("o Foco da origem ficou no nível %d", level)
	}
	both := guild(focus(9, "Luta"), focus(10, "Fortitude"), LevelChoiceDTO{ID: 11, Kind: LevelKindPower, Ref: "foco-em-pericia"})
	if a, b := levelOfRow(both, 9), levelOfRow(both, 10); a != 0 || b != 2 {
		t.Fatalf("o de graça ficou no nível %d e o pago no %d; esperava 0 e 2", a, b)
	}
	swapped := []LevelChoiceDTO{}
	for _, row := range both.LevelChoices {
		if row.ID != 9 {
			swapped = append(swapped, row)
		}
	}
	after := WithLevelChoices(both, append(swapped, focus(12, "Atletismo")))
	after = WithLevelChoices(after, PlanLevelRows(after))
	if a, b := levelOfRow(after, 12), levelOfRow(after, 10); a != 0 || b != 2 {
		t.Errorf("depois da troca o de graça ficou no nível %d e o pago no %d; esperava 0 e 2", a, b)
	}
}

func TestSwappingAnOutsidePickStaysInTheSamePowerAndTakesNoSlot(t *testing.T) {
	dto := soldier(t, LevelChoiceDTO{ID: 9, Kind: LevelKindPick, Ref: soldierPick, Pick: "estilo-de-duas-armas"})
	if _, err := SwapLevelChoice(dto, 9, "acrobatico", ""); err == nil {
		t.Error("o poder de combate da origem foi trocado por um de destino")
	}
	swap, err := SwapLevelChoice(dto, 9, soldierPick, "esquiva")
	if err != nil {
		t.Fatal(err)
	}
	if len(swap.Add) != 1 || swap.Add[0].Kind != LevelKindPick || swap.Add[0].Pick != "esquiva" {
		t.Errorf("a troca gravaria %+v, e devia gravar só a escolha", swap.Add)
	}
}

// Toda escolha que a ficha pode gravar se lê pelo nome, seja de que catálogo for.
func TestEveryRecordedChoiceIsReadByItsName(t *testing.T) {
	checked := 0
	read := func(ref, pick, option string) {
		checked++
		line, shown := levelLineOf(CharacterDTO{}, LevelChoiceDTO{Kind: LevelKindPick, Ref: ref, Pick: pick})
		if !shown || line.Name == ref || line.Name == "" {
			t.Errorf("%s: a escolha aparece com o nome %q", ref, line.Name)
		}
		if line.Detail != option {
			t.Errorf("%s: a opção %s aparece como %q, e devia ser %q", ref, pick, line.Detail, option)
		}
	}
	for _, id := range everyPowerWithChoice() {
		power, chooses := book.PowerWithChoice(id)
		if !chooses {
			t.Fatalf("%s não pede escolha", id)
		}
		if with := power.Choice.PairsWith; with != "" {
			paired, _ := book.PowerWithChoice(with)
			for _, option := range power.Choice.PairOptions([]string{paired.Choice.Offered()[0].ID}) {
				read(id, option.Value, option.Label)
			}
			continue
		}
		for _, option := range power.Choice.Offered() {
			read(id, option.ID, option.Name)
		}
	}
	origins := 0
	for _, origin := range book.Origins() {
		for _, benefit := range OriginBenefitsOf(origin) {
			if benefit.PowerPick == "" {
				continue
			}
			origins++
			for _, power := range GeneralPowersOfKind(benefit.PowerPick) {
				read(benefit.ID, power.ID, power.Name)
			}
		}
	}
	if checked == 0 || origins == 0 {
		t.Fatalf("nada foi lido: %d escolhas, %d benefícios de origem", checked, origins)
	}
}

func everyPowerWithChoice() []string {
	ids := []string{}
	for id, power := range book.ClassPowers() {
		if power.Choice != nil {
			ids = append(ids, id)
		}
	}
	for id, power := range book.GeneralPowers() {
		if power.Choice != nil {
			ids = append(ids, id)
		}
	}
	for _, origin := range book.Origins() {
		if origin.UniquePower.Choice != nil {
			ids = append(ids, origin.UniquePower.ID)
		}
	}
	for _, god := range book.CatalogGods() {
		for _, granted := range book.GrantedPowersOf(god.ID) {
			if _, chooses := book.PowerWithChoice(granted.ID); chooses {
				ids = append(ids, granted.ID)
			}
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}
