package api

import (
	"context"
	"database/sql"
	"fmt"
	"html"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"

	"t20engine/domain/sheet"
)

// OS PODERES CONCEDIDOS. Quem se torna devoto recebe um (p96), e clérigo (p57), druida (p61) e paladino
// (p82) recebem dois. Os concedidos são poderes gerais (p124): um a mais que a devoção dá ocupa uma vaga de
// poder da classe (decisão do dono). O passo Devoção marca e desmarca no mesmo botão.

// storedGrantedPowers são os poderes concedidos da ficha, pelo id do catálogo e na ordem da escolha.
func storedGrantedPowers(t *testing.T, f sceneFixture, id int64) []string {
	t.Helper()
	ids, err := f.s.fixtureWrites().ListCharacterGrantedPowers(context.Background(), id)
	if err != nil {
		t.Fatalf("ler os poderes: %v", err)
	}
	if ids == nil {
		return []string{}
	}
	return ids
}

// grantPowers semeia os poderes concedidos da ficha pelo id do catálogo, trocando os que ela tinha.
func grantPowers(t *testing.T, f sceneFixture, id int64, ids ...string) {
	t.Helper()
	err := f.s.gestureTx.Do(context.Background(), "semear os poderes concedidos", func(ctx context.Context) error {
		return sheet.SetGrantedPowers(ctx, f.s.gestureTx.Queries(ctx), id, ids)
	})
	if err != nil {
		t.Fatalf("semear os poderes concedidos: %v", err)
	}
}

func devotedTo(t *testing.T, f sceneFixture, class, god string) int64 {
	t.Helper()
	id := seedCharacterAtLevel(t, f.s, f.player, "Fiel", class, 1, 0, 0)
	if refusal := powerCommand(t, f, id, devotionPath(god), ""); refusal != "" {
		t.Fatalf("%s de %s: %q", class, god, refusal)
	}
	return id
}

func TestTheClassesThatServeAGodChooseTwoGrantedPowers(t *testing.T) {
	for class, god := range map[string]string{"Clérigo": "khalmyr", "Paladino": "khalmyr", "Druida": "allihanna"} {
		f := newSceneFixture(t)
		id := devotedTo(t, f, class, god)
		if step := choiceStepTitled(t, powerScreen(t, f, id), "Devoção"); step.Tag != "falta 2" {
			t.Errorf("%s com o deus e sem poder: o passo diz %q", class, step.Tag)
		}
	}

	f := newSceneFixture(t)
	id := devotedTo(t, f, "Clérigo", "khalmyr")
	if refusal := powerCommand(t, f, id, grantedPath("coragem-total"), ""); refusal != "" {
		t.Fatalf("o primeiro: %q", refusal)
	}
	if step := choiceStepTitled(t, powerScreen(t, f, id), "Devoção"); step.Tag != "falta 1" {
		t.Errorf("com um dos dois, o passo diz %q", step.Tag)
	}
	if refusal := powerCommand(t, f, id, grantedPath("dom-da-verdade"), ""); refusal != "" {
		t.Fatalf("o segundo: %q", refusal)
	}
	if step := choiceStepTitled(t, powerScreen(t, f, id), "Devoção"); step.Tag != "feito" {
		t.Errorf("com os dois, o passo diz %q", step.Tag)
	}
	if got := storedGrantedPowers(t, f, id); !slices.Equal(got, []string{"coragem-total", "dom-da-verdade"}) {
		t.Errorf("guardou %v", got)
	}

	// O clérigo de 1º nível não tem vaga de poder (p33), e o terceiro não cabe.
	refusal := powerCommand(t, f, id, grantedPath("espada-justiceira"), "")
	if !strings.Contains(refusal, "vaga") || !strings.Contains(refusal, "Espada Justiceira") {
		t.Errorf("o terceiro devia ser recusado citando a vaga e o poder, e veio %q", refusal)
	}
	if refusal := powerCommand(t, f, id, grantedPath("coragem-total"), ""); refusal != "" {
		t.Fatalf("tirar um: %q", refusal)
	}
	if got := storedGrantedPowers(t, f, id); !slices.Equal(got, []string{"dom-da-verdade"}) {
		t.Errorf("tocar no marcado devia tirá-lo, e ficou %v", got)
	}
	screen := powerScreen(t, f, id)
	if !strings.Contains(html.UnescapeString(screen), "1 de 2") {
		t.Error("a lista não diz quantos dos dois foram escolhidos")
	}
}

// Os outros devotos recebem um. Sem vaga de poder livre, tocar em outro só troca.
func TestAnyOtherDevoteeHasOneGrantedPower(t *testing.T) {
	f := newSceneFixture(t)
	id := seedCharacterAtLevel(t, f.s, f.player, "Guerreiro", "Guerreiro", 1, 0, 0)
	if refusal := powerCommand(t, f, id, devotionPath("khalmyr"), ""); refusal != "" {
		t.Fatalf("escolher o deus: %q", refusal)
	}
	if step := choiceStepTitled(t, powerScreen(t, f, id), "Devoção"); step.Tag != "falta 1" {
		t.Errorf("devoto sem o poder: o passo diz %q", step.Tag)
	}
	for _, power := range []string{"coragem-total", "dom-da-verdade"} {
		if refusal := powerCommand(t, f, id, grantedPath(power), ""); refusal != "" {
			t.Fatalf("%s: %q", power, refusal)
		}
	}
	if got := storedGrantedPowers(t, f, id); !slices.Equal(got, []string{"dom-da-verdade"}) {
		t.Errorf("sem vaga de poder, o segundo devia trocar o primeiro, e ficou %v", got)
	}
	if step := choiceStepTitled(t, powerScreen(t, f, id), "Devoção"); step.Tag != "feito" {
		t.Errorf("com o poder, o passo diz %q", step.Tag)
	}
}

// UM CONCEDIDO A MAIS OCUPA VAGA (p124, decisão do dono): o guerreiro de 3º nível tem duas vagas de poder
// (p33), e o segundo concedido de Khalmyr entra numa delas — o passo da classe conta com ele. Sem vaga
// livre, o próximo é recusado dizendo o que fazer.
func TestAGrantedPowerBeyondTheDevotionTakesAPowerSlot(t *testing.T) {
	f, id := guerreiro(t)
	if refusal := powerCommand(t, f, id, devotionPath("khalmyr"), ""); refusal != "" {
		t.Fatalf("escolher o deus: %q", refusal)
	}
	for _, power := range []string{"coragem-total", "dom-da-verdade"} {
		if refusal := powerCommand(t, f, id, grantedPath(power), ""); refusal != "" {
			t.Fatalf("%s: %q", power, refusal)
		}
	}
	if got := storedGrantedPowers(t, f, id); !slices.Equal(got, []string{"coragem-total", "dom-da-verdade"}) {
		t.Fatalf("com vaga de poder livre, o segundo devia somar, e ficou %v", got)
	}
	screen := powerScreen(t, f, id)
	if step := choiceStepTitled(t, screen, "Guerreiro 3"); step.Tag != "1 de 2" {
		t.Errorf("o concedido a mais devia ocupar uma das duas vagas do guerreiro: o passo diz %q", step.Tag)
	}
	if !strings.Contains(html.UnescapeString(screen), "1 de 1 · +1 em vaga") {
		t.Error("a lista dos concedidos não diz que um deles ocupa vaga de poder")
	}
	// O passo da classe diz o que ocupa a vaga, e onde se muda: sem isso, "1 de 2" com nenhum poder marcado
	// na lista dele não se explica.
	if body := choiceStepBody(t, screen, "Guerreiro 3"); !strings.Contains(body, "poder concedido de Khalmyr") || !strings.Contains(body, "Devoção") {
		t.Errorf("o passo da classe não diz que um poder concedido ocupa a vaga: %q", body[:min(len(body), 300)])
	}

	if refusal := powerCommand(t, f, id, grantedPath("espada-justiceira"), ""); refusal != "" {
		t.Fatalf("o terceiro, na segunda vaga: %q", refusal)
	}
	refusal := powerCommand(t, f, id, grantedPath("reparar-injustica"), "")
	if !strings.Contains(refusal, "vaga") || !strings.Contains(refusal, "Reparar Injustiça") {
		t.Errorf("sem vaga livre, o quarto devia ser recusado citando a vaga e o poder, e veio %q", refusal)
	}
	if got := storedGrantedPowers(t, f, id); len(got) != 3 {
		t.Errorf("a recusa mexeu nos concedidos: %v", got)
	}
}

// Trocar de deus tira da ficha o que o deus novo não concede, por decisão do dono. O que ele também concede
// fica, e ocupa a vaga: Coragem Total é de Khalmyr e de Valkaria (p99, p105).
func TestChangingTheGodRemovesThePowersItDoesNotGrant(t *testing.T) {
	f := newSceneFixture(t)
	id := devotedTo(t, f, "Clérigo", "khalmyr")
	for _, power := range []string{"coragem-total", "dom-da-verdade"} {
		if refusal := powerCommand(t, f, id, grantedPath(power), ""); refusal != "" {
			t.Fatalf("%s: %q", power, refusal)
		}
	}
	if refusal := powerCommand(t, f, id, devotionPath("valkaria"), ""); refusal != "" {
		t.Fatalf("trocar: %q", refusal)
	}
	if got := storedGrantedPowers(t, f, id); !slices.Equal(got, []string{"coragem-total"}) {
		t.Errorf("trocar para Valkaria devia deixar só a Coragem Total, e ficou %v", got)
	}
	if step := choiceStepTitled(t, powerScreen(t, f, id), "Devoção"); step.Tag != "falta 1" {
		t.Errorf("com um dos dois de Valkaria, o passo diz %q", step.Tag)
	}
	if refusal := powerCommand(t, f, id, devotionPath("nenhum"), ""); refusal != "" {
		t.Fatalf("ficar sem deus: %q", refusal)
	}
	if got := storedGrantedPowers(t, f, id); len(got) != 0 {
		t.Errorf("sem deus, nenhum poder concedido fica, e ficou %v", got)
	}
}

// A ficha que já chega com o poder de outro deus, de antes desta regra, mostra-o e deixa tirar. Ele não
// ocupa a vaga do deus de agora.
func TestAPowerOfAnotherGodFromBeforeCanBeTakenOut(t *testing.T) {
	f := newSceneFixture(t)
	id := devotedTo(t, f, "Clérigo", "azgher")
	grantPowers(t, f, id, "dom-da-verdade")
	screen := powerScreen(t, f, id)
	if !strings.Contains(screen, "Dom da Verdade é de outro deus") {
		t.Error("o passo não avisa que o poder é de outro deus")
	}
	if step := choiceStepTitled(t, screen, "Devoção"); step.Tag != "falta 2" {
		t.Errorf("o poder de outro deus não ocupa vaga, e o passo diz %q", step.Tag)
	}
	if refusal := powerCommand(t, f, id, grantedPath("dom-da-verdade"), ""); refusal != "" {
		t.Fatalf("tirar: %q", refusal)
	}
	if got := storedGrantedPowers(t, f, id); len(got) != 0 {
		t.Errorf("tirar deixou %v", got)
	}
}

// Quem já tem deus não troca num toque: o passo diz o que muda, e pede confirmação. Sem deus não há o que
// avisar, e o toque já escolhe.
func TestChangingTheGodTellsWhatChangesAndAsks(t *testing.T) {
	f := newSceneFixture(t)
	fresh := seedCharacterAtLevel(t, f.s, f.player, "Fiel", "Clérigo", 1, 0, 0)
	if screen := html.UnescapeString(powerScreen(t, f, fresh)); strings.Contains(screen, "$devotion_target") {
		t.Error("sem deus, não há troca a confirmar")
	}

	id := devotedTo(t, f, "Clérigo", "khalmyr")
	if refusal := powerCommand(t, f, id, grantedPath("dom-da-verdade"), ""); refusal != "" {
		t.Fatalf("o poder: %q", refusal)
	}
	if refusal := powerCommand(t, f, id, grantedPath("coragem-total"), ""); refusal != "" {
		t.Fatalf("o poder: %q", refusal)
	}
	screen := html.UnescapeString(powerScreen(t, f, id))
	if !strings.Contains(screen, "$devotion_target = 'azgher'") {
		t.Error("tocar em outro deus devia abrir a confirmação")
	}
	for _, want := range []string{
		"Deus: Khalmyr → Azgher.",
		"Dom da Verdade e Coragem Total saem da ficha.",
		"Falta escolher 2 poderes concedidos de Azgher.",
	} {
		if !strings.Contains(screen, want) {
			t.Errorf("o aviso não diz %q", want)
		}
	}
	// Coragem Total também é de Valkaria (p105), e continua valendo depois da troca.
	if !strings.Contains(screen, "Coragem Total continua valendo: Valkaria também o concede.") {
		t.Error("o aviso não separa o poder que o novo deus também concede")
	}
	if !strings.Contains(screen, "Confirmar a troca") {
		t.Error("o aviso não tem o botão de confirmar")
	}
	if !strings.Contains(screen, "Deus: Khalmyr → Panteão.") || !strings.Contains(screen, "Panteão não recebe poder concedido.") {
		t.Error("o aviso do Panteão não diz que ele não concede nada")
	}
	if !strings.Contains(screen, "Khalmyr deixa de ser o deus da ficha.") || !strings.Contains(screen, "A devoção fica pendente.") {
		t.Error("o aviso de ficar sem deus não diz o que muda para um clérigo")
	}
}

// A migração guarda como lista o poder que cada ficha já tinha.
func TestTheMigrationKeepsTheGrantedPowerAsAList(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `CREATE TABLE characters (id INTEGER PRIMARY KEY, godPower TEXT NOT NULL DEFAULT '');
		INSERT INTO characters (id, godPower) VALUES (1, 'Dom da Verdade'), (2, '');`); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("../../infra/db/migrations/00025_god_powers_are_a_list.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, _, _ := strings.Cut(string(raw), "-- +goose Down")
	if _, err := db.ExecContext(ctx, up); err != nil {
		t.Fatalf("rodar a migração: %v", err)
	}
	for id, want := range map[int]string{1: `["Dom da Verdade"]`, 2: `[]`} {
		var got string
		if err := db.QueryRowContext(ctx, `SELECT godPowers FROM characters WHERE id = ?`, id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("ficha %d: %q, esperava %q", id, got, want)
		}
	}
}

// SAIR DO CLÉRIGO com os dois concedidos dele: a devoção do guerreiro dá um, e o outro passa a ocupar a vaga
// de poder do 2º nível de Guerreiro (p124). A lista diz isso, e não "2 de 1".
func TestLeavingTheClericKeepsTheSecondGrantedPowerInAPowerSlot(t *testing.T) {
	f := newSceneFixture(t)
	id := seedCharacterAtLevel(t, f.s, f.player, "Guerreiro", "Guerreiro", 2, 0, 0)
	if refusal := powerCommand(t, f, id, devotionPath("khalmyr"), ""); refusal != "" {
		t.Fatalf("escolher o deus: %q", refusal)
	}
	sheetGesture(t, f, fmt.Sprintf("/personagens/%d/classes/%s/entra", id, url.PathEscape("Clérigo")))
	for _, power := range []string{"coragem-total", "dom-da-verdade"} {
		if refusal := powerCommand(t, f, id, grantedPath(power), ""); refusal != "" {
			t.Fatalf("%s: %q", power, refusal)
		}
	}

	sheetGesture(t, f, fmt.Sprintf("/personagens/%d/nivel/%s/-1", id, url.PathEscape("Clérigo")))

	screen := html.UnescapeString(powerScreen(t, f, id))
	if !strings.Contains(screen, "1 de 1 · +1 em vaga") || strings.Contains(screen, ">2 de 1<") {
		t.Error("sem o Clérigo, a lista dos concedidos devia dizer que o segundo ocupa vaga de poder")
	}
	// Sem nenhum poder de Guerreiro escolhido, só o concedido enche a vaga: sem a regra, seria "0 de 1".
	if step := choiceStepTitled(t, powerScreen(t, f, id), "Guerreiro 2"); step.Tag != "feito" {
		t.Errorf("o segundo concedido devia ocupar a vaga do guerreiro 2: o passo diz %q", step.Tag)
	}
}

// Os botões do passo Devoção levam o ID do poder na rota, que é o que a ficha guarda: o de escolher, para o poder
// do deus, e o de tirar, para o de outro deus que ficou de antes. Os outros casos chamam a rota direto, e este é o
// que olha o botão que a pessoa toca.
func TestTheDevotionButtonsCarryThePowerID(t *testing.T) {
	f := newSceneFixture(t)
	id := devotedTo(t, f, "Clérigo", "azgher")
	grantPowers(t, f, id, "dom-da-verdade")
	screen := powerScreen(t, f, id)

	for _, route := range []string{"poder-concedido/dom-da-verdade", "poder-concedido/fulgor-solar"} {
		if !strings.Contains(screen, route) {
			t.Errorf("o passo Devoção não tem um botão para %s", route)
		}
	}
	if strings.Contains(screen, "poder-concedido/Dom") || strings.Contains(screen, "poder-concedido/Fulgor") {
		t.Error("um botão do passo Devoção ainda leva o nome do poder na rota")
	}
}
