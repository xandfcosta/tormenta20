package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

func arcanista(t *testing.T) (sceneFixture, int64) { return arcanistaDeNivel(t, 9) }

// arcanistaDeNivel existe porque o NÍVEL é o dado que muda a regra em duas
// fatias: o 9º é a conjuradora comum, e o 20º é a única que tem a Alta Arcana
// (p39). Uma bancada por nível daria duas cópias da mesma ficha.
func arcanistaDeNivel(t *testing.T, level int64) (sceneFixture, int64) {
	t.Helper()
	f := newSceneFixture(t)
	id, err := f.s.fixtureWrites().CreateCharacter(context.Background(), sqlcgen.CreateCharacterParams{
		OwnerId: f.player, Name: "Conjuradora", Origin: "charlatao", Level: level,
		Strength: 0, Dexterity: 2, Constitution: 2, Intelligence: 4, Wisdom: 1, Charisma: 1,
		Size: "Médio", Displacement: 9,
		Proficiencies: "[]", RaceAttributeChoices: "{}", SecondaryRaceChoices: "[]",
		OriginChoices: "[]", ClassChoices: `{"Arcanista":{"caminho":"bruxo"}}`,
		CreatedAt: dbvalue.NowISO(), UpdatedAt: dbvalue.NowISO(),
	})
	if err != nil {
		t.Fatalf("semear a conjuradora: %v", err)
	}
	seedClasse(t, f.s, id, "Arcanista", level)
	// O poço vem do catálogo e a ficha nasce CHEIA: sem esta passada pelo funil
	// as quatro colunas ficariam com o que o INSERT inventou, e a tela leria um
	// número que o agregado não confirma (ALE-355).
	seedMember(t, f.s, f.campaignID, id)
	recordGenesisOf(t, f.s, id)
	arrangePools(t, f.s, id, func(pools sheet.Pools) (sheet.Pools, error) {
		pools.HpCurrent, pools.MpCurrent = pools.HpMax, pools.MpMax
		return pools, nil
	})
	return f, id
}

func spellScreen(t *testing.T, f sceneFixture, id int64) string {
	t.Helper()
	return sheetTabOpen(t, f, id, "spells")
}

func spell(t *testing.T, f sceneFixture, id int64, path string) int {
	t.Helper()
	target := fmt.Sprintf("/personagens/%d/magias/%s?tab=spells", id, path)
	return f.requests(t, f.player, http.MethodPost, target, "").Code
}

// spellRefusal é a frase da regra que barrou o comando, ou "".
func spellRefusal(t *testing.T, f sceneFixture, id int64, path string) string {
	t.Helper()
	target := fmt.Sprintf("/personagens/%d/magias/%s?tab=spells", id, path)
	return sceneRefusal(f.requests(t, f.player, http.MethodPost, target, "").Body.String())
}

func spellbook(t *testing.T, f sceneFixture, id int64) map[string]bool {
	t.Helper()
	rows, err := f.s.fixtureWrites().ListSpellsByCharacter(context.Background(), id)
	if err != nil {
		t.Fatalf("ler o grimório: %v", err)
	}
	outside := map[string]bool{}
	for _, l := range rows {
		outside[l.Catalogspellid] = l.Prepared != 0
	}
	return outside
}

// APRENDER, MEMORIZAR E ESQUECER, nessa ordem. O mago com a Luz no grimório memoriza uma de duas (p37).
func TestASpellEntersTheSpellbookIsMemorizedAndLeaves(t *testing.T) {
	f, id := mago(t, "luz")

	if got := spell(t, f, id, "aprende/bola-de-fogo"); got != http.StatusOK {
		t.Fatalf("aprender respondeu %d", got)
	}
	if grimoire := spellbook(t, f, id); !hasKey(grimoire, "bola-de-fogo") {
		t.Fatal("a magia não entrou no grimório")
	}

	spell(t, f, id, "memoriza/bola-de-fogo")
	if grimoire := spellbook(t, f, id); !grimoire["bola-de-fogo"] {
		t.Error("o toque não memorizou a magia")
	}
	spell(t, f, id, "memoriza/bola-de-fogo")
	if grimoire := spellbook(t, f, id); grimoire["bola-de-fogo"] {
		t.Error("o segundo toque não desmemorizou: o comando manda o ESTADO em vez da magia")
	}

	spell(t, f, id, "esquece/bola-de-fogo")
	if grimoire := spellbook(t, f, id); hasKey(grimoire, "bola-de-fogo") {
		t.Error("a magia sobreviveu ao esquecer")
	}
}

// UMA MAGIA INVENTADA NÃO ENTRA no grimório.
func TestAnInventedSpellDoesNotEnterTheSpellbook(t *testing.T) {
	f, id := arcanista(t)
	if spellRefusal(t, f, id, "aprende/bola-de-neve-magica") == "" {
		t.Error("uma magia que não existe foi aprendida sem uma palavra na tela")
	}
	if len(spellbook(t, f, id)) != 0 {
		t.Error("a recusa gravou assim mesmo")
	}
}

// CONJURAR COBRA O PM, e a conta é a do servidor.
func TestCastingChargesTheMp(t *testing.T) {
	f, id := arcanista(t)
	spell(t, f, id, "aprende/bola-de-fogo")

	before := pm(t, f, id)
	if got := spell(t, f, id, "conjura/bola-de-fogo"); got != http.StatusOK {
		t.Fatalf("conjurar respondeu %d", got)
	}
	after := pm(t, f, id)
	// Bola de Fogo é de 2º círculo, e o 2º custa 3 PM (Tabela 4-1, livro p170).
	if before-after != 3 {
		t.Errorf("a conjuração cobrou %d PM, quer 3 (base do 2º círculo)", before-after)
	}
}

func pm(t *testing.T, f sceneFixture, id int64) int64 {
	t.Helper()
	return poolsOf(t, f.s, id).MpCurrent
}

// SEM PM, A CONJURAÇÃO É RECUSADA e nada é cobrado.
func TestWithoutMpTheCastIsRefused(t *testing.T) {
	f, id := arcanista(t)
	spell(t, f, id, "aprende/bola-de-fogo")
	arrangePools(t, f.s, id, func(p sheet.Pools) (sheet.Pools, error) {
		p.MpCurrent = 1
		return p, nil
	})

	if refusal := spellRefusal(t, f, id, "conjura/bola-de-fogo"); !strings.Contains(refusal, "faltam PM") {
		t.Errorf("a recusa por PM não chegou à tela: %q", refusal)
	}
	if pm := pm(t, f, id); pm != 1 {
		t.Errorf("a recusa mexeu no PM assim mesmo: sobrou %d", pm)
	}
}

// O PAINEL CHEGA NA TELA, com o grimório e o catálogo.
func TestTheSpellsPanelDrawsTheSpellbookAndTheCatalog(t *testing.T) {
	f, id := arcanista(t)
	spell(t, f, id, "aprende/bola-de-fogo")
	screen := spellScreen(t, f, id)

	// O GRIMÓRIO é a lista por círculo, com a conta de cada um; o Aprender
	// abre o catálogo num diálogo.
	for _, want := range []string{
		"1 aprendida",
		`<div class="ds-list-head"><span>2º círculo</span><span>1</span></div>`,
		`aria-label="Conjurar Bola de Fogo"`,
		`commandfor="spell-learn"`,
		"Aprender magia",
	} {
		if !strings.Contains(screen, want) {
			t.Errorf("a tela não tem %s", want)
		}
	}
	// O CATÁLOGO sai inteiro, menos o que já se sabe. Conta o BOTÃO, e não a rota: a magia acima do círculo
	// aparece com o Aprender trancado, sem rota.
	if strings.Count(screen, `aria-label="Aprender `) < 150 {
		t.Errorf("o catálogo desenhou %d opções de aprender, e são ~197",
			strings.Count(screen, `aria-label="Aprender `))
	}
	if strings.Contains(screen, "/magias/aprende/bola-de-fogo") {
		t.Error("uma magia JÁ aprendida continua ofertada no catálogo")
	}
}

// QUEM NÃO CONJURA não recebe o botão nem o catálogo do Capítulo 4.
func TestWhoDoesNotCastDoesNotGetTheCatalog(t *testing.T) {
	f, id := fighterFixture(t)
	screen := spellScreen(t, f, id)

	// O botão e o diálogo que ele abre: a conjuradora do caso acima tem os
	// dois, e é ela o controle de que o canal existe.
	if strings.Contains(screen, `commandfor="spell-learn"`) || strings.Contains(screen, `id="spell-learn"`) {
		t.Error("um guerreiro recebeu o botão de aprender magia")
	}
	if strings.Contains(screen, "/magias/aprende/") {
		t.Error("o catálogo inteiro viajou para quem não pode aprender nada")
	}
	if !strings.Contains(screen, "não conjura por classe") {
		t.Error("a aba não diz por que está vazia")
	}
}

// A MAGIA QUE UM PODER ENSINOU aparece mesmo para quem não conjura por classe.
//
// O Totem Espiritual do bárbaro (livro p42) escolhe um animal e cada animal
// ensina uma magia. Ela não mora no grimório — não se aprende nem se esquece —,
// e sem este bloco o jogador do bárbaro não teria onde ler o efeito dela.
func TestASpellGrantedByAPowerShowsForWhoDoesNotCast(t *testing.T) {
	f := newSceneFixture(t)
	id, err := f.s.fixtureWrites().CreateCharacter(context.Background(), sqlcgen.CreateCharacterParams{
		OwnerId: f.player, Name: "Totemista", Origin: "batedor", Level: 3,
		Strength: 4, Dexterity: 1, Constitution: 3, Intelligence: 0, Wisdom: 1, Charisma: 0,
		Size: "Médio", Displacement: 9,
		Proficiencies: "[]", RaceAttributeChoices: "{}", SecondaryRaceChoices: "[]",
		OriginChoices: "[]", ClassChoices: "{}",
		CreatedAt: dbvalue.NowISO(), UpdatedAt: dbvalue.NowISO(),
	})
	if err != nil {
		t.Fatalf("semear o totemista: %v", err)
	}
	seedClasse(t, f.s, id, "Bárbaro", 3)
	recordGenesisOf(t, f.s, id)
	seedPowerChoices(t, f.s, id, "[]", `{"class.barbaro.totem-espiritual":["corvo"]}`)

	screen := spellScreen(t, f, id)
	if !strings.Contains(screen, "Visão Mística") {
		t.Error("a magia do corvo não chegou à tela")
	}
	if !strings.Contains(screen, "Totem Espiritual") {
		t.Error("a tela não diz de onde a magia veio")
	}
	// CONTROLE: ela não virou uma linha do grimório, que teria os comandos de
	// preparar e esquecer — nenhum dos dois se aplica a uma concedida.
	if strings.Contains(screen, "/magias/esquece/") {
		t.Error("a concedida virou linha do grimório: dá para esquecê-la")
	}
}

// O APRIMORAMENTO FORA DE ALCANCE aparece TRANCADO, e não some.
//
// Some-lo faria a lista parecer menor do que o livro diz que é; e a fronteira
// não é o cadeado — o servidor recusa o mesmo pedido, com guarda próprio em
// `domain/sheet/spell_augment_price_test.go`.
func TestAnAugmentOutOfReachShowsLocked(t *testing.T) {
	// Nível 5 abre o 2º círculo; a Invisibilidade tem aprimoramento de 3º.
	f := newSceneFixture(t)
	id := seedCharacterAtLevel(t, f.s, f.player, "Aprendiz", "Arcanista", 5, 0, 0)
	spell(t, f, id, "aprende/invisibilidade")

	screen := spellScreen(t, f, id)
	if !strings.Contains(screen, "exige o 3º círculo") {
		t.Error("o aprimoramento fora de alcance não diz que está trancado")
	}
	// A Invisibilidade tem QUATRO aprimoramentos e três exigem círculo (3º, 3º e
	// 4º). Contar é o CONTROLE: uma tela que trancasse tudo também conteria a
	// frase acima, e uma que não trancasse nada nunca chegaria aqui.
	//
	// Eram três e dois até a ALE-340: faltava no catálogo a ESFERA de
	// invisibilidade (p195, +3 PM, 3º círculo), que é um dos dois aprimoramentos
	// exclusivos não-truque do livro. Este guarda foi quem acusou a correção.
	if locked := strings.Count(screen, "exige o"); locked != 3 {
		t.Errorf("a tela trancou %d aprimoramentos, quer 3 (3º, 3º e 4º círculo)", locked)
	}
}

// A ALTA ARCANA CORTA O QUE A CONJURAÇÃO COBRA (ALE-428, p39).
//
// O motor tem caso próprio para a REGRA — a ordem das três operações e o piso
// —, e o que este prende é a LIGAÇÃO: quem conjura precisa dizer de que lista a
// magia vem, e um chamador que esqueça a tradição faz o capstone sumir sem
// erro nenhum. É a fronteira entre `app/character/cast.go` e o motor.
func TestTheHighArcanaCutsWhatTheCastCharges(t *testing.T) {
	f, id := arcanistaDeNivel(t, 20)
	spell(t, f, id, "aprende/bola-de-fogo")

	before := pm(t, f, id)
	if got := spell(t, f, id, "conjura/bola-de-fogo"); got != http.StatusOK {
		t.Fatalf("conjurar respondeu %d", got)
	}
	// Bola de Fogo é de 2º círculo e custa 3 PM (Tabela 4-1, p170). Metade de 3
	// é 1: a divisão TRUNCA, e o livro pede o arredondamento para baixo.
	if spent := before - pm(t, f, id); spent != 1 {
		t.Errorf("a conjuração cobrou %d PM do arcanista de 20º, e a Alta Arcana "+
			"corta os 3 do 2º círculo pela metade: 1", spent)
	}
}

// E O DIÁLOGO DIZ QUEM ESTÁ CORTANDO.
//
// A prévia do custo soma `base + aprimoramentos` no cliente e NÃO aplica
// modificador nenhum — é aproximação declarada, com o servidor como autoridade
// (ver `costPreview`). Com um fator de metade a diferença passa a ser de 2×, e
// um número grande que ninguém explica é pior do que um número grande.
//
// A saída é INFORMAR e não calcular (decisão do dono, 2026-10-16): a conta
// continua num lugar só, e a tela diz o que vai acontecer com ela.
func TestTheCastDialogSaysWhoCutsTheCost(t *testing.T) {
	f, id := arcanistaDeNivel(t, 20)
	spell(t, f, id, "aprende/bola-de-fogo")

	tela := spellScreen(t, f, id)
	if !strings.Contains(tela, "Alta Arcana") {
		t.Errorf("o diálogo de conjurar anuncia o custo cheio e não diz que a Alta "+
			"Arcana o corta — o servidor vai cobrar metade:\n%s", recorte(tela))
	}
	if !strings.Contains(tela, "pela metade") {
		t.Errorf("a frase não diz QUANTO o corte vale:\n%s", recorte(tela))
	}

	// O CONTROLE, e sem ele "verde" e "não mediu" são a mesma cor: a
	// conjuradora de 9º não tem o capstone, e o diálogo dela não promete corte
	// nenhum.
	f9, id9 := arcanistaDeNivel(t, 9)
	spell(t, f9, id9, "aprende/bola-de-fogo")
	if tela9 := spellScreen(t, f9, id9); strings.Contains(tela9, "pela metade") {
		t.Error("o diálogo da conjuradora de 9º promete um corte que ela não tem")
	}
}
