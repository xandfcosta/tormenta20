package api

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// AS ESCOLAS DO BARDO E DO DRUIDA (p44, p61): "Escolha três escolas de magia. Uma vez feita, essa escolha
// não pode ser mudada. Você pode lançar magias arcanas [divinas, no druida] de 1º círculo que pertençam a
// essas escolas."
//
// A escolha mora no poder Magias (1º círculo) da classe, como a escolha contada do Especialista, e decide
// de que magias a ficha diz a CD — decisão do dono.

// schoolCaster é um personagem de 1º nível de `class`, o ÚNICO do jogador na mesa: a mesa desenha o primeiro
// personagem de quem olha, e um segundo faria a superfície Ações mostrar outra ficha.
func schoolCaster(t *testing.T, class string) (sceneFixture, int64) {
	t.Helper()
	s := newTestServer(t)
	gm := seedUser(t, s, "mestre@t.com")
	player := seedUser(t, s, "jogador@t.com")
	campaignID := seedCampaign(t, s, gm)
	sessionID := seedSession(t, s, campaignID)
	id, err := s.fixtureWrites().CreateCharacter(context.Background(), sqlcgen.CreateCharacterParams{
		OwnerId: player, Name: "Conjurador de escola", Origin: "artista", Level: 1,
		Charisma: 3, Wisdom: 3,
		Size: "Médio", Displacement: 9,
		Proficiencies: "[]", RaceAttributeChoices: "{}", SecondaryRaceChoices: "[]",
		OriginChoices: "[]", ClassChoices: "{}", CreatedAt: dbvalue.NowISO(), UpdatedAt: dbvalue.NowISO(),
	})
	if err != nil {
		t.Fatalf("semear o %s: %v", class, err)
	}
	seedClasse(t, s, id, class, 1)
	seedMember(t, s, campaignID, id)
	recordGenesisOf(t, s, id)
	return sceneFixture{s: s, gm: gm, player: player,
		campaignID: campaignID, sessionID: sessionID, charID: id}, id
}

const (
	bardSchoolsPath  = "escolha/class.bardo.magias-1-circulo/"
	druidSchoolsPath = "escolha/class.druida.magias-1-circulo/"
)

// TRÊS ESCOLAS, distintas, e a ficha avisa enquanto faltam: o bardo (p44) e o druida (p61) escolhem pelo mesmo gesto.
func TestTheBardAndTheDruidChooseThreeSchools(t *testing.T) {
	for _, c := range []struct{ class, path, power string }{
		{"Bardo", bardSchoolsPath, "class.bardo.magias-1-circulo"},
		{"Druida", druidSchoolsPath, "class.druida.magias-1-circulo"},
	} {
		t.Run(c.class, func(t *testing.T) {
			f, id := schoolCaster(t, c.class)
			stepTitle := c.class + " · Magias (1° círculo)"
			page := powerScreen(t, f, id)
			if step := choiceStepTitled(t, page, stepTitle); step.Tag != "0 de 3" {
				t.Errorf("sem escola escolhida, o passo das escolas diz %q", step.Tag)
			}
			// O BLOCO diz quantas de quantas e o que o livro diz da escolha, e não o rodapé das perícias do
			// Especialista, de quem ele empresta a forma.
			for _, want := range []string{`aria-label="Magias (1° círculo): Evocação"`, ">0 de 3<", "não pode ser mudada"} {
				if !strings.Contains(page, want) {
					t.Errorf("o bloco das escolas não tem %q", want)
				}
			}
			if strings.Contains(page, "Só as perícias treinadas") {
				t.Error("o bloco das escolas diz o rodapé das perícias do Especialista")
			}
			for _, school := range []string{"evocacao", "ilusao", "abjuracao"} {
				if refusal := powerCommand(t, f, id, c.path+school, ""); refusal != "" {
					t.Fatalf("escolher %s foi recusado: %q", school, refusal)
				}
			}
			if refusal := powerCommand(t, f, id, c.path+"necromancia", ""); !strings.Contains(refusal, "3 escolas") {
				t.Errorf("a quarta escola foi aceita, ou a recusa não diz o limite: %q", refusal)
			}
			if got := storedPowerChoices(t, f, id); got != `{"`+c.power+`":["evocacao","ilusao","abjuracao"]}` {
				t.Errorf("powerChoices gravado = %s", got)
			}
			if step := choiceStepTitled(t, powerScreen(t, f, id), stepTitle); step.Tag != "feito" {
				t.Errorf("com as três escolhidas, o passo das escolas diz %q", step.Tag)
			}
		})
	}
}

// spellDCOnTheTable é o que a linha de conjurar diz da CD da magia `name` na superfície Ações: o número, ou
// "—".
func spellDCOnTheTable(t *testing.T, f sceneFixture, name string) string {
	t.Helper()
	standard := entre(t, acoesDaMesa(t, f), "Ação padrão", "Ação de movimento")
	found := regexp.MustCompile(`Conjurar · ` + regexp.QuoteMeta(name) + `.*?CD (\d+|—)`).FindStringSubmatch(standard)
	if found == nil {
		t.Fatalf("a linha de conjurar %s não diz a CD:\n%s", name, recorte(standard))
	}
	return found[1]
}

// A CD SEGUE AS ESCOLAS E A TRADIÇÃO DE QUEM CONJURA: o bardo lança arcanas das escolas dele (p44), o druida, divinas
// (p61), e o verbete não lista a magia para nenhum dos dois. A Explosão de Chamas é arcana de evocação; o Santuário,
// divino de abjuração.
//
// O arcanista é o CONTROLE: ele lança toda arcana (p37) sem escolher escola, e uma regra que pegasse todo poder com
// escolha de escola, como o Especialista em Escola, tiraria a CD dele.
func TestTheSpellDCFollowsTheSchoolsAndTheTradition(t *testing.T) {
	for _, c := range []struct {
		name, class, school string
		spellID, spell      string
		hasDC               bool
	}{
		{"bardo de evocação, arcana de evocação", "Bardo", bardSchoolsPath + "evocacao", "explosao-de-chamas", "Explosão de Chamas", true},
		{"bardo de ilusão, arcana de evocação", "Bardo", bardSchoolsPath + "ilusao", "explosao-de-chamas", "Explosão de Chamas", false},
		{"druida de abjuração, divina de abjuração", "Druida", druidSchoolsPath + "abjuracao", "santuario", "Santuário", true},
		{"bardo de abjuração, divina de abjuração", "Bardo", bardSchoolsPath + "abjuracao", "santuario", "Santuário", false},
		{"arcanista sem escola, arcana de evocação", "Arcanista", "", "explosao-de-chamas", "Explosão de Chamas", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, id := schoolCaster(t, c.class)
			if c.school != "" {
				if refusal := powerCommand(t, f, id, c.school, ""); refusal != "" {
					t.Fatalf("escolher a escola %s: %q", c.school, refusal)
				}
			}
			learnSpell(t, f, c.spellID)
			if got := spellDCOnTheTable(t, f, c.spell); (got != "—") != c.hasDC {
				t.Errorf("%s diz CD %s; a CD tinha de estar lá: %v", c.spell, got, c.hasDC)
			}
		})
	}
}

// TIRAR UMA CLASSE PERGUNTA A MESMA COISA: a magia que outra classe da ficha lança não segura ninguém. O
// bardo de evocação lança a Bola de Fogo, que o verbete lista só para o Arcanista, e por isso o Guerreiro
// que ele tem ao lado sai.
func TestTheBardsSchoolSpellDoesNotHoldAnotherClass(t *testing.T) {
	f := newSceneFixture(t)
	id := seedCharacterAtLevel(t, f.s, f.player, "Menestrel guerreiro", "Bardo", 3, 0, 0)
	if refusal := powerCommand(t, f, id, bardSchoolsPath+"evocacao", ""); refusal != "" {
		t.Fatalf("escolher evocação: %q", refusal)
	}
	if refusal := enterClass(t, f, id, "Guerreiro"); refusal != "" {
		t.Fatalf("entrar no Guerreiro: %q", refusal)
	}
	learn(t, f, id, "bola-de-fogo")
	if refusal := stepClass(t, f, id, "Guerreiro", -1); refusal != "" {
		t.Errorf("a Bola de Fogo, que o bardo lança, segurou o Guerreiro: %q", refusal)
	}
}
