package api

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"t20engine/app"
	"t20engine/app/character"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// TODO COMANDO DA FICHA RECUSA QUEM NÃO ALCANÇA A FICHA, antes da transação dele (ADR 0014 e ADR 0017).
//
// O id da ficha vem do CAMINHO, e é digitável. A ficha é do dono e do mestre da campanha da cópia; um terceiro que
// trocasse o número na URL mexeria no PV, nos atributos e no nível de quem não é dele.
//
// A trava mora no COMANDO, e não só na cena: a cena que conferisse antes de chamar deixaria o próximo chamador do
// mesmo comando responsável por lembrar disso.
//
// # Por que REFLEXÃO e não uma lista de casos
//
// Pela razão do `TestEveryCampaignCommandGoesThroughTheCampaignLock`: a lista escrita à mão é o que envelhece. Todo
// método exportado de `character.Commands` recebe um `app.Caller`, e o caso o exercita com alguém que não alcança
// a ficha; um comando novo sem a linha no mapa reprova pelo nome.
func TestEverySheetCommandRefusesWhoDoesNotReachTheSheet(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t.com")
	stranger := seedUser(t, s, "estranho@t.com")
	sheetID := seedCharacterAtLevel(t, s, owner, "Guerreiro", "Guerreiro", 3, 14, 12)
	commands := s.characterCommands()
	ctx := context.Background()
	them := app.Caller{ID: stranger}

	gestures := map[string]func() error{
		"SetAttribute":   func() error { return commands.SetAttribute(ctx, them, sheetID, "strength", 3) },
		"TouchVital":     func() error { return commands.TouchVital(ctx, them, sheetID, "pv", -1) },
		"TouchTempVital": func() error { return commands.TouchTempVital(ctx, them, sheetID, "pv", 2) },
		"SpendVital":     func() error { return commands.SpendVital(ctx, them, sheetID, "pm", 1) },
		"SacrificeThePartner": func() error {
			return commands.SacrificeThePartner(ctx, them, sheetID, "deus.tenebra.zumbificar", 4)
		},
		"ToggleTraining": func() error { return commands.ToggleTraining(ctx, them, sheetID, "Luta") },
		"SwapAttribute":  func() error { return commands.SwapAttribute(ctx, them, sheetID, "Luta", "dexterity") },
		"AddCraft": func() error {
			_, err := commands.AddCraft(ctx, them, sheetID, "Ferreiro", "intelligence")
			return err
		},
		"RemoveCraft": func() error { return commands.RemoveCraft(ctx, them, sheetID, "Ferreiro") },
		"ToggleProficiency": func() error {
			return commands.ToggleProficiency(ctx, them, sheetID, "armas-de-fogo")
		},
		"RestoreDefaultProficiencies": func() error { return commands.RestoreDefaultProficiencies(ctx, them, sheetID) },
		"ChangeLevel":                 func() error { return commands.ChangeLevel(ctx, them, sheetID, "Guerreiro", 1) },
		"EnterClass":                  func() error { return commands.EnterClass(ctx, them, sheetID, "Bárbaro") },
		"ToggleBookCondition":         func() error { return commands.ToggleBookCondition(ctx, them, sheetID, "abalado") },
		"ApplySpellBuff": func() error {
			_, err := commands.ApplySpellBuff(ctx, them, sheetID, "velocidade", "", "")
			return err
		},
		"EndAppliedEffect":      func() error { return commands.EndAppliedEffect(ctx, them, sheetID, 1) },
		"EndStance":             func() error { return commands.EndStance(ctx, them, sheetID, "furia") },
		"Declare":               func() error { return commands.Declare(ctx, them, sheetID, engine.WildAgileBothFlag) },
		"EndDeclaration":        func() error { return commands.EndDeclaration(ctx, them, sheetID, "estilo-de-duas-armas") },
		"LeaveWildShape":        func() error { return commands.LeaveWildShape(ctx, them, sheetID) },
		"Mount":                 func() error { return commands.Mount(ctx, them, sheetID, knightsHorse) },
		"Dismount":              func() error { return commands.Dismount(ctx, them, sheetID) },
		"DismissPartner":        func() error { return commands.DismissPartner(ctx, them, sheetID, 1, 1) },
		"LendPartner":           func() error { return commands.LendPartner(ctx, them, sheetID, guardianCompanion, 1) },
		"CallPartnerBack":       func() error { return commands.CallPartnerBack(ctx, them, sheetID, guardianCompanion) },
		"ReturnBorrowedPartner": func() error { return commands.ReturnBorrowedPartner(ctx, them, sheetID, 1) },
		"SetPartnerHelp":        func() error { return commands.SetPartnerHelp(ctx, them, sheetID, 1, 1, true) },
		"EnterStance":           func() error { return commands.EnterStance(ctx, them, sheetID, "class.barbaro.furia", 0) },
		"RollExpertise":         func() error { return commands.RollExpertise(ctx, them, sheetID, "Atletismo", nil, nil) },
		"ActOnSpell":            func() error { return commands.ActOnSpell(ctx, them, sheetID, 1, 0, nil) },
		"FireArcaneBolt":        func() error { return commands.FireArcaneBolt(ctx, them, sheetID, "", nil) },
		"RollTurn":              func() error { return commands.RollTurn(ctx, them, sheetID, 1, "", nil) },
		"Cast":                  func() error { return commands.Cast(ctx, them, sheetID, "luz", sheet.CastPicks{}, nil) },
		"UsePower": func() error {
			return commands.UsePower(ctx, them, sheetID, "class.bucaneiro.en-garde", sheet.UseChoice{})
		},
		"TakeWildShape": func() error {
			return commands.TakeWildShape(ctx, them, sheetID, engine.WildShape{Form: "feroz", Tier: "normal", DamageType: "corte"})
		},
		"ToggleSituational":     func() error { return commands.ToggleSituational(ctx, them, sheetID, "x", 0) },
		"SetSituationalDegrees": func() error { return commands.SetSituationalDegrees(ctx, them, sheetID, "x", 0) },
		"LearnSpell": func() error {
			_, err := commands.LearnSpell(ctx, them, sheetID, "luz")
			return err
		},
		"ForgetSpell":     func() error { return commands.ForgetSpell(ctx, them, sheetID, "luz") },
		"ToggleMemorized": func() error { return commands.ToggleMemorized(ctx, them, sheetID, "luz") },
		"ChangeMoney":     func() error { return commands.ChangeMoney(ctx, them, sheetID, "receber", 10) },
		"AddCatalogItem": func() error {
			_, err := commands.AddCatalogItem(ctx, them, sheetID, "espada-longa")
			return err
		},
		"AddCustomItem": func() error {
			_, err := commands.AddCustomItem(ctx, them, sheetID, "Chave", 1, 0.5)
			return err
		},
		"EditItem":   func() error { return commands.EditItem(ctx, them, sheetID, 1, "Chave", 1, 0.5) },
		"RemoveItem": func() error { return commands.RemoveItem(ctx, them, sheetID, 1) },
		"EquipItem":  func() error { return commands.EquipItem(ctx, them, sheetID, 1, "wielded") },
		"UseItem":    func() error { return commands.UseItem(ctx, them, sheetID, 1, nil, nil) },
		"LoadDose":   func() error { return commands.LoadDose(ctx, them, sheetID, 1, 2) },
		"ImproveItem": func() error {
			return commands.ImproveItem(ctx, them, sheetID, 1, []string{"melhoria-certeira"}, "")
		},
		"DeliverItem": func() error {
			_, err := commands.DeliverItem(ctx, them, sheetID, character.Delivery{CatalogID: "espada-longa"})
			return err
		},
		"ReplaceConditions": func() error {
			return commands.ReplaceConditions(ctx, them, sheetID, []string{})
		},
		"EnchantItem": func() error {
			return commands.EnchantItem(ctx, them, sheetID, 1, []string{"encanto-formidavel"}, nil)
		},
		"ToggleOversizedWeapon": func() error { return commands.ToggleOversizedWeapon(ctx, them, sheetID, 1) },
		"ToggleItemMadeByOwner": func() error { return commands.ToggleItemMadeByOwner(ctx, them, sheetID, 1) },
		"ChooseItemSchool":      func() error { return commands.ChooseItemSchool(ctx, them, sheetID, 1, "evocacao") },
		"ChooseItemGod":         func() error { return commands.ChooseItemGod(ctx, them, sheetID, 1, "wynna") },
		"ChooseItemPartner":     func() error { return commands.ChooseItemPartner(ctx, them, sheetID, 1, "montaria") },
		"ChooseImprovementSpell": func() error {
			return commands.ChooseImprovementSpell(ctx, them, sheetID, 1, "melhoria-harmonizado-esoterico", "bola-de-fogo")
		},
		"ChooseImprovementAbility": func() error {
			return commands.ChooseImprovementAbility(ctx, them, sheetID, 1, "melhoria-harmonizada-arma", "class.paladino.golpe-divino-1d8")
		},
		"PickClassPower": func() error { return commands.PickClassPower(ctx, them, sheetID, "class.guerreiro.ataque-extra") },
		"PickPowerOption": func() error {
			return commands.PickPowerOption(ctx, them, sheetID, "treinamento-em-pericia", "Cavalgar")
		},
		"PickOriginBenefit": func() error { return commands.PickOriginBenefit(ctx, them, sheetID, "Atletismo") },
		"PickOriginPower": func() error {
			return commands.PickOriginPower(ctx, them, sheetID, "Atletismo", "class.guerreiro.ataque-extra")
		},
		"PickClassPath": func() error { return commands.PickClassPath(ctx, them, sheetID, "Arcanista", "mago") },
		"ReceiveTraining": func() error {
			return commands.ReceiveTraining(ctx, them, sheetID, sheet.TrainingAsk{Class: "Guerreiro", Benefit: sheet.TrainedHitPoints})
		},
		"UndoTraining":     func() error { return commands.UndoTraining(ctx, them, sheetID, sheet.TrainedHitPoints) },
		"SwapChoice":       func() error { return commands.SwapChoice(ctx, them, sheetID, 1, "class.guerreiro.ataque-extra", "") },
		"FreeChoice":       func() error { return commands.FreeChoice(ctx, them, sheetID, 1) },
		"PickRaceAbility":  func() error { return commands.PickRaceAbility(ctx, them, sheetID, "versatil", "Atletismo") },
		"PickRaceVariant":  func() error { return commands.PickRaceVariant(ctx, them, sheetID, "fogo") },
		"PickAncestry":     func() error { return commands.PickAncestry(ctx, them, sheetID, "elfo") },
		"PickDevotion":     func() error { return commands.PickDevotion(ctx, them, sheetID, "khalmyr") },
		"PickGrantedPower": func() error { return commands.PickGrantedPower(ctx, them, sheetID, "dom-da-verdade") },
		"ReceiveTheIncome": func() error { return commands.ReceiveTheIncome(ctx, them, sheetID, "class.cavaleiro.titulo") },
		"DistributeRaceAttributes": func() error {
			return commands.DistributeRaceAttributes(ctx, them, sheetID, []string{"strength", "dexterity", "wisdom"})
		},
	}

	caller := reflect.TypeOf(app.Caller{})
	commandsType := reflect.TypeOf(character.Commands{})
	authorized := 0
	for i := range commandsType.NumMethod() {
		method := commandsType.Method(i)
		takesCaller := false
		for in := range method.Type.NumIn() {
			takesCaller = takesCaller || method.Type.In(in) == caller
		}
		if !takesCaller {
			t.Errorf("o comando %q da ficha não recebe `app.Caller`, e um comando que ESCREVE sem receber quem pede "+
				"não tem como recusar um terceiro: faça-o receber e conferir pelo `decideOnSheet`", method.Name)
			continue
		}
		authorized++
		exercises, hasCase := gestures[method.Name]
		if !hasCase {
			t.Errorf("o comando %q da ficha recebe um `app.Caller` e este caso não o exercita: acrescente a linha "+
				"no mapa acima", method.Name)
			continue
		}
		if err := exercises(); !errors.Is(err, app.ErrForbidden) {
			t.Errorf("o comando %q aceitou quem não alcança a ficha: devolveu %v, e a trava devolve "+
				"`app.ErrForbidden`", method.Name, err)
		}
	}
	// O DENOMINADOR: uma ficha que perdesse os métodos daria zero comandos, e o laço passaria sobre nada.
	if authorized < len(gestures) {
		t.Errorf("a reflexão achou só %d comandos da ficha, e o mapa exercita %d: o critério deixou de casar",
			authorized, len(gestures))
	}
}

// A outra metade da trava: o MESTRE da campanha da cópia alcança a ficha do jogador, e mexe nela pelo mesmo
// comando. Sem este caso, uma trava que recusasse todo mundo menos o dono passaria no guarda acima.
func TestTheMasterOfTheCopyReachesThePlayerSheet(t *testing.T) {
	s := newTestServer(t)
	player := seedUser(t, s, "jogador@t.com")
	master := seedUser(t, s, "mestre@t.com")
	sheetID := seedCharacterAtLevel(t, s, player, "Guerreiro", "Guerreiro", 3, 14, 12)
	seedMember(t, s, seedCampaign(t, s, master), sheetID)
	ctx := context.Background()
	hitPoints := func() int64 {
		t.Helper()
		dto, err := s.characterReads().RebuiltSheet(ctx, sheetID)
		if err != nil {
			t.Fatalf("refazer a ficha %d: %v", sheetID, err)
		}
		return dto.HpCurrent
	}

	before := hitPoints()
	if err := s.characterCommands().TouchVital(ctx, app.Caller{ID: master}, sheetID, "pv", -2); err != nil {
		t.Fatalf("o mestre da campanha mexe no PV do jogador, e o comando recusou: %v", err)
	}
	if after := hitPoints(); after != before-2 {
		t.Errorf("o PV foi de %d para %d; o mestre tirou 2", before, after)
	}
}

// O COMANDO DA FICHA AVISA que ela mudou, depois do commit, e o recusado não avisa (ADR 0002). Quem avisa é o
// comando, e não a borda da tela: o próximo chamador dele — a bancada, a Mesa — grava e avisa sem lembrar disso.
func TestTheSheetCommandAnnouncesTheChangeItRecorded(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t.com")
	sheetID := seedCharacterAtLevel(t, s, owner, "Guerreiro", "Guerreiro", 3, 14, 12)
	var announced []int64
	commands := character.NewCommands(s.gestureTx, s.catalogs, func(_ context.Context, id int64) {
		announced = append(announced, id)
	}, s.sessions, s.rollDie)
	ctx := context.Background()
	who := app.Caller{ID: owner}

	if err := commands.TouchVital(ctx, who, sheetID, "pv", -1); err != nil {
		t.Fatalf("tirar 1 PV: %v", err)
	}
	if err := commands.TouchVital(ctx, who, sheetID, "vigor", -1); err == nil {
		t.Fatal("o vital \"vigor\" não existe, e o comando aceitou")
	}
	if !slices.Equal(announced, []int64{sheetID}) {
		t.Errorf("os avisos foram %v; o PV tirado avisa a ficha %d uma vez, e o vital recusado não avisa",
			announced, sheetID)
	}
}
