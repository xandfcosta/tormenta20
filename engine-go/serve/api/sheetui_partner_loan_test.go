package api

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"t20engine/app/character"
	"t20engine/domain/engine"
	"t20engine/infra/events"
)

// PASSAR UM PARCEIRO A OUTRO PERSONAGEM (p260): quem o tem escolhe o aliado, o bônus entra na ficha dele na hora, e os dois
// podem desfazer (decisões do dono).

const guardianCompanion = "class.druida.companheiro-animal:guardiao"

// lenderAndAlly são um druida com um guardião e um guerreiro, na mesma campanha.
func lenderAndAlly(t *testing.T) (f sceneFixture, druid, warrior int64) {
	t.Helper()
	f = newSceneFixture(t)
	druid = seedCharacterAtLevel(t, f.s, f.player, "Druida do guardião", "Druida", 7, 0, 0)
	seedPowerChoices(t, f.s, druid, `["class.druida.companheiro-animal"]`, `{"class.druida.companheiro-animal":["guardiao"]}`)
	seedPericia(t, f.s, druid, "Adestramento", "charisma", true)
	seedMember(t, f.s, f.campaignID, druid)
	warrior = seedCharacterAtLevel(t, f.s, f.player, "Guerreiro ajudado", "Guerreiro", 7, 0, 0)
	seedMember(t, f.s, f.campaignID, warrior)
	return f, druid, warrior
}

func passesTo(t *testing.T, f sceneFixture, lender, ally int64, key string) string {
	t.Helper()
	return sheetPost(t, f, lender, fmt.Sprintf("/parceiros/passa/%d/%s", ally, key), "")
}

func mustPassTo(t *testing.T, f sceneFixture, lender, ally int64, key string) {
	t.Helper()
	if refusal := passesTo(t, f, lender, ally, key); refusal != "" {
		t.Fatalf("passar %s a %d foi recusado: %q", key, ally, refusal)
	}
}

func totalDefenseOf(t *testing.T, f sceneFixture, id int64) int {
	t.Helper()
	return int(ruleSheet(t, f, id).Defense.Total)
}

// wantDefenses confere as duas fichas: a soma está de um lado só.
func wantDefenses(t *testing.T, f sceneFixture, when string, want map[int64]int) {
	t.Helper()
	for id, defense := range want {
		if got := totalDefenseOf(t, f, id); got != defense {
			t.Errorf("%s, a Defesa da ficha %d é %d; want %d", when, id, got, defense)
		}
	}
}

func TestThePassedPartnerHelpsTheAllyUntilCalledBackDismissedOrTheSceneEnds(t *testing.T) {
	f, druid, warrior := lenderAndAlly(t)
	withDruid := map[int64]int{druid: totalDefenseOf(t, f, druid), warrior: totalDefenseOf(t, f, warrior)}
	withWarrior := map[int64]int{druid: withDruid[druid] - 3, warrior: withDruid[warrior] + 3}

	if screen := passingScreen(t, f, druid, guardianCompanion); !strings.Contains(screen, "Passar a outro personagem") || !strings.Contains(screen, "Guerreiro ajudado") {
		t.Error("a folha do Companheiro Animal não oferece passá-lo ao guerreiro da campanha")
	}
	mustPassTo(t, f, druid, warrior, guardianCompanion)
	wantDefenses(t, f, "com o guardião passado", withWarrior)
	if screen := powerScreen(t, f, druid); !strings.Contains(screen, "ajuda Guerreiro ajudado") || !strings.Contains(screen, "Chamar de volta") {
		t.Error("a folha do druida não diz quem o guardião ajuda, com o Chamar de volta")
	}
	screen := sheetTabOpen(t, f, warrior, "conditionals")
	for _, piece := range []string{"Parceiro de Druida do guardião", "Defesa +3", "Dispensar"} {
		if !strings.Contains(screen, piece) {
			t.Errorf("a aba Efeitos de quem recebeu não diz %q", piece)
		}
	}

	if refusal := sheetPost(t, f, druid, "/parceiros/volta/"+guardianCompanion, ""); refusal != "" {
		t.Fatalf("chamar de volta foi recusado: %q", refusal)
	}
	wantDefenses(t, f, "chamado de volta", withDruid)

	mustPassTo(t, f, druid, warrior, guardianCompanion)
	loan := borrowedLoanOf(t, f, warrior)
	if refusal := sheetPost(t, f, warrior, fmt.Sprintf("/parceiros/dispensa/%d", loan), ""); refusal != "" {
		t.Fatalf("dispensar foi recusado: %q", refusal)
	}
	wantDefenses(t, f, "dispensado por quem recebeu", withDruid)
	if refusal := sheetPost(t, f, warrior, fmt.Sprintf("/parceiros/dispensa/%d", loan), ""); refusal == "" {
		t.Error("dispensar duas vezes o mesmo parceiro não foi recusado")
	}

	mustPassTo(t, f, druid, warrior, guardianCompanion)
	endsTheSceneOf(t, f.s, druid)
	wantDefenses(t, f, "no fim da cena", withDruid)
}

func borrowedLoanOf(t *testing.T, f sceneFixture, id int64) int64 {
	t.Helper()
	dto, _ := loadedSheet(t, f, id)
	if len(dto.BorrowedPartners) != 1 {
		t.Fatalf("a ficha %d recebeu %d parceiros; want 1", id, len(dto.BorrowedPartners))
	}
	return dto.BorrowedPartners[0].ID
}

func TestPassingAPartnerRefusesWhatTheBookDoesNotAllow(t *testing.T) {
	f, druid, warrior := lenderAndAlly(t)
	stranger := seedCharacterAtLevel(t, f.s, f.player, "De outra mesa", "Guerreiro", 7, 0, 0)
	if refusal := passesTo(t, f, druid, stranger, guardianCompanion); !strings.Contains(refusal, "mesma campanha") {
		t.Errorf("passar a quem não é da campanha saiu %q", refusal)
	}
	if refusal := passesTo(t, f, druid, warrior, "class.druida.companheiro-animal:fortao"); !strings.Contains(refusal, "não está mais na ficha") {
		t.Errorf("passar o parceiro que ele não tem saiu %q", refusal)
	}
	mustPassTo(t, f, druid, warrior, guardianCompanion)
	if refusal := passesTo(t, f, druid, f.charID, guardianCompanion); !strings.Contains(refusal, "já ajuda Guerreiro ajudado") {
		t.Errorf("passar a um segundo aliado saiu %q; want a recusa: cada parceiro ajuda um só (p260)", refusal)
	}
	_, ec := loadedSheet(t, f, warrior)
	dto, _ := loadedSheet(t, f, warrior)
	partners, _ := dto.Ruleset.PartnersOf(ec)
	if refusal := passesTo(t, f, warrior, f.charID, partners[0].Key()); !strings.Contains(refusal, "só o dono o passa") {
		t.Errorf("repassar o parceiro recebido saiu %q", refusal)
	}
}

func TestPassingAnAnimalAsksForAnimalHandling(t *testing.T) {
	f := newSceneFixture(t)
	druid := seedCharacterAtLevel(t, f.s, f.player, "Druida sem treino", "Druida", 7, 0, 0)
	seedPowerChoices(t, f.s, druid, `["class.druida.companheiro-animal"]`, `{"class.druida.companheiro-animal":["guardiao"]}`)
	seedMember(t, f.s, f.campaignID, druid)
	if refusal := passesTo(t, f, druid, f.charID, guardianCompanion); !strings.Contains(refusal, "Adestramento") {
		t.Errorf("passar um animal sem Adestramento saiu %q; want a recusa (p260)", refusal)
	}
	if screen := powerScreen(t, f, druid); !strings.Contains(screen, "treinado em Adestramento") {
		t.Error("a folha não diz por que o animal não pode ser passado")
	}
}

// O recebido disputa a última vaga: no 1º patamar cabe um parceiro, e o de quem recebe fica com ela.
func TestTheBorrowedPartnerTakesTheLastSeat(t *testing.T) {
	f, druid, _ := lenderAndAlly(t)
	crowded := seedCharacterAtLevel(t, f.s, f.player, "Druida lotado", "Druida", 1, 0, 0)
	seedPowerChoices(t, f.s, crowded, `["class.druida.companheiro-animal"]`, `{"class.druida.companheiro-animal":["ajudante"]}`)
	seedMember(t, f.s, f.campaignID, crowded)
	before := totalDefenseOf(t, f, crowded)
	if screen := passingScreen(t, f, druid, guardianCompanion); !strings.Contains(screen, "Druida lotado · limite cheio, não somaria") {
		t.Error("quem passa não é avisado de que o limite do outro está cheio")
	}
	mustPassTo(t, f, druid, crowded, guardianCompanion)
	if got := totalDefenseOf(t, f, crowded); got != before {
		t.Errorf("sem vaga, o guardião recebido levou a Defesa de %d a %d; want igual", before, got)
	}
	if screen := sheetTabOpen(t, f, crowded, "conditionals"); !strings.Contains(screen, "Parceiro de Druida do guardião") {
		t.Error("o parceiro recebido sem vaga sumiu da aba Efeitos")
	}
}

// Encerrada a magia que trouxe o parceiro, ele some também da ficha de quem o recebeu.
func TestTheSpellPartnerLeavesTheAllyWithTheSpell(t *testing.T) {
	f, caster := casterKnowing(t, "Clérigo", 8, "aliado-animal")
	seedPericia(t, f.s, caster, "Adestramento", "charisma", true)
	mustCastWith(t, f, caster, "aliado-animal", `{"spell_partner":"guardiao"}`)
	dto, ec := loadedSheet(t, f, caster)
	partners, _ := dto.Ruleset.PartnersOf(ec)
	before := totalDefenseOf(t, f, f.charID)
	mustPassTo(t, f, caster, f.charID, partners[0].Key())
	if got := totalDefenseOf(t, f, f.charID); got <= before {
		t.Fatalf("o guardião passado não somou na Defesa do aliado: %d, e era %d", got, before)
	}
	endsTheDayOf(t, f.s, caster)
	if got := totalDefenseOf(t, f, f.charID); got != before {
		t.Errorf("a magia acabou, e a Defesa do aliado ficou em %d; want %d", got, before)
	}
}

// Conjurar Elemental e Animar Objetos escolhem quem o parceiro ajuda pelo nome.
func TestTheSpellSendsItsPartnerToACharacterByName(t *testing.T) {
	f, caster := casterKnowing(t, "Arcanista", 13, objectsSpell)
	before := totalDefenseOf(t, f, f.charID)
	mustCastWith(t, f, caster, objectsSpell, `{"spell_variety":"grandes","spell_count_2":1}`)
	partners := elementalsOf(t, f, caster)
	mustPassTo(t, f, caster, f.charID, partners[0].Key())
	if got := totalDefenseOf(t, f, f.charID); got != before+3 {
		t.Errorf("o objeto guardião levou a Defesa do aliado de %d a %d; want +3", before, got)
	}
	endsTheSceneOf(t, f.s, caster)
	if got := totalDefenseOf(t, f, f.charID); got != before {
		t.Errorf("no fim da cena da magia, a Defesa do aliado é %d; want %d", got, before)
	}
}

func TestAnElementalIsBornHelpingTheChosenCharacter(t *testing.T) {
	f, caster := casterKnowing(t, "Arcanista", 20, "conjurar-elemental")
	if screen := sheetTabOpen(t, f, caster, "spells"); !strings.Contains(screen, "Outra criatura") {
		t.Error("a folha do Conjurar Elemental não oferece outra criatura")
	}
	before := totalDefenseOf(t, f, f.charID)
	mustCastWith(t, f, caster, "conjurar-elemental", fmt.Sprintf(
		`{"augment1":1,"spell_partner":"vigilante","spell_partner_2":"guardiao","spell_ally_2":"%d","spell_partner_3":"fortao","spell_partner_4":"combatente"}`,
		f.charID))
	dto, _ := loadedSheet(t, f, f.charID)
	if len(dto.BorrowedPartners) != 1 || dto.BorrowedPartners[0].LenderName != "Furioso" {
		t.Fatalf("o aliado recebeu %+v; want o elemental escolhido para ele", dto.BorrowedPartners)
	}
	if got := totalDefenseOf(t, f, f.charID); got != before+4 {
		t.Errorf("o guardião mestre levou a Defesa do aliado de %d a %d; want +4", before, got)
	}
	helped := slices.IndexFunc(elementalsOf(t, f, caster), func(p engine.Partner) bool { return p.HelpsName == "Arcanista" })
	if helped < 0 {
		t.Error("a ficha de quem conjurou não diz que um elemental ajuda o Arcanista")
	}
}

// Passar gasta a ação de movimento da vez (p260), e a recusa da regra não a gasta.
func TestPassingAPartnerOnTheTurnSpendsTheMovement(t *testing.T) {
	f, druid, warrior := lenderAndAlly(t)
	f.actionSceneWithTheGoblinFirst(t, "Druida do guardião", druid, 2)
	if refusal := passesTo(t, f, druid, warrior, "class.druida.companheiro-animal:fortao"); refusal == "" {
		t.Fatal("passar o parceiro que a ficha não tem devia ser recusado")
	}
	if !stateOf(t, f.s.sessions, f.sessionID).Scene.MovementLeft {
		t.Error("o parceiro recusado gastou a ação de movimento")
	}
	mustPassTo(t, f, druid, warrior, guardianCompanion)
	if stateOf(t, f.s.sessions, f.sessionID).Scene.MovementLeft {
		t.Error("passar o parceiro na vez devia gastar a ação de movimento (p260)")
	}
}

// A ficha do aliado, aberta noutra tela, se redesenha quando o parceiro chega e quando ele volta.
func TestTheAllySheetHearsThePartnerComeAndGo(t *testing.T) {
	f, druid, warrior := lenderAndAlly(t)
	watches, stop := f.s.bus.Subscribe(events.OfCharacter(warrior))
	defer stop()
	want := events.Event(events.CharacterChanged{CharacterID: warrior})
	mustPassTo(t, f, druid, warrior, guardianCompanion)
	if got := published(watches); !slices.Contains(got, want) {
		t.Errorf("com o parceiro passado, quem olha a ficha do aliado recebeu %v", got)
	}
	// Pelas fichas do gesto, que é como a mesa encerra a cena.
	sheets := character.NewOpenSheets(f.s.gestureTx, f.s.catalogs, f.s.sheetRules().characterChanged)
	decision, err := sheets.Decision(t.Context(), druid)
	if err != nil {
		t.Fatal(err)
	}
	if err := decision.EndScene(f.s.catalogs); err != nil {
		t.Fatal(err)
	}
	if err := f.s.gestureTx.Do(t.Context(), "encerrar a cena", sheets.Record); err != nil {
		t.Fatal(err)
	}
	if got := published(watches); !slices.Contains(got, want) {
		t.Errorf("no fim da cena, quem olha a ficha do aliado recebeu %v", got)
	}
}

// A montaria passada se monta na ficha de quem a recebeu, o dono desce dela, e chamada de volta ela deixa o aliado a pé.
func TestThePassedMountIsRiddenByTheAllyUntilItGoesBack(t *testing.T) {
	f := newSceneFixture(t)
	knight := seedCharacterAtLevel(t, f.s, f.player, "Cavaleiro generoso", "Cavaleiro", 5, 0, 0)
	seedPowerChoices(t, f.s, knight, `["class.cavaleiro.caminho-montaria"]`, `{}`)
	seedPericia(t, f.s, knight, "Adestramento", "charisma", true)
	seedMember(t, f.s, f.campaignID, knight)
	if refusal := powerCommand(t, f, knight, "monta/"+knightsHorse, ""); refusal != "" {
		t.Fatalf("montar foi recusado: %q", refusal)
	}
	mustPassTo(t, f, knight, f.charID, knightsHorse)
	if strings.Contains(effectScreen(t, f, knight), "Montado:") {
		t.Error("o cavaleiro passou o cavalo e continuou montado nele")
	}
	horse := fmt.Sprintf("loan:%d:cavalo", borrowedLoanOf(t, f, f.charID))
	if refusal := powerCommand(t, f, f.charID, "monta/"+horse, ""); refusal != "" {
		t.Fatalf("montar o cavalo recebido foi recusado: %q", refusal)
	}
	if !strings.Contains(effectScreen(t, f, f.charID), "Montado: cavalo veterano") {
		t.Error("o aliado montou o cavalo recebido, e a aba Efeitos não o mostra montado")
	}
	if refusal := sheetPost(t, f, knight, "/parceiros/volta/"+knightsHorse, ""); refusal != "" {
		t.Fatalf("chamar o cavalo de volta foi recusado: %q", refusal)
	}
	if strings.Contains(effectScreen(t, f, f.charID), "Montado:") {
		t.Error("o cavalo voltou para o dono, e o aliado continua montado nele")
	}
}

// O parceiro que sai da ficha do dono por qualquer caminho volta na mesma gravação: o cavalo tirado da Mochila não
// continua com o aliado.
func TestThePassedAnimalComesBackWhenItLeavesTheBag(t *testing.T) {
	f, _, warrior := lenderAndAlly(t)
	horse := itemSemeia(t, f, warrior, "cavalo", "Cavalo", "")
	seedPericia(t, f.s, warrior, "Adestramento", "charisma", true)
	mustPassTo(t, f, warrior, f.charID, fmt.Sprintf("item:%d:1:cavalo", horse))
	borrowedLoanOf(t, f, f.charID)
	watches, stop := f.s.bus.Subscribe(events.OfCharacter(f.charID))
	defer stop()
	if refusal := sheetPost(t, f, warrior, fmt.Sprintf("/itens/%d/remover", horse), ""); refusal != "" {
		t.Fatalf("tirar o cavalo da Mochila foi recusado: %q", refusal)
	}
	if dto, _ := loadedSheet(t, f, f.charID); len(dto.BorrowedPartners) != 0 {
		t.Errorf("o cavalo saiu da Mochila do dono, e o aliado continua com %+v", dto.BorrowedPartners)
	}
	if got := published(watches); !slices.Contains(got, events.Event(events.CharacterChanged{CharacterID: f.charID})) {
		t.Errorf("quem olha a ficha do aliado não ouviu o cavalo ir embora: %v", got)
	}
}

func TestCallingBackAPartnerNoLongerOnTheSheetIsRefused(t *testing.T) {
	f, druid, _ := lenderAndAlly(t)
	if refusal := sheetPost(t, f, druid, "/parceiros/volta/item:999:1:cavalo", ""); !strings.Contains(refusal, "não está mais na ficha") {
		t.Errorf("chamar de volta um parceiro que não está na ficha respondeu %q, e devia recusar", refusal)
	}
}

// Quem pode receber, e o aviso do limite, só se desenham com a lista aberta: contar as vagas monta a ficha de cada
// companheiro.
func TestWhoCanReceiveIsDrawnOnlyWithTheListOpen(t *testing.T) {
	f, druid, _ := lenderAndAlly(t)
	closed := sheetTabWith(t, f, druid, "abilities", `{}`)
	if !strings.Contains(closed, "Passar a outro personagem") {
		t.Error("a folha fechada não oferece passar o parceiro")
	}
	if strings.Contains(closed, "/parceiros/passa/") {
		t.Error("a lista de quem pode receber se desenha fechada")
	}
	if open := passingScreen(t, f, druid, guardianCompanion); !strings.Contains(open, "/parceiros/passa/") {
		t.Error("com a lista aberta, ela não traz quem pode receber")
	}
}

// passingScreen é a aba Poderes com a lista de quem pode receber o parceiro aberta.
func passingScreen(t *testing.T, f sceneFixture, id int64, key string) string {
	t.Helper()
	return sheetTabWith(t, f, id, "abilities", `{"sheet_dialog":"pass-partner:`+key+`"}`)
}
