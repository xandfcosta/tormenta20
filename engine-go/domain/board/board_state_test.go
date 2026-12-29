package board

import (
	"fmt"
	"strings"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"testing"
)

// O tabuleiro tático da sessão. O que se prova aqui é o que alguém na
// mesa notaria quebrar: peça que sai da grade, peça escondida que vaza para o
// jogador, e "adicionar grupo" duplicando quem já está no tabuleiro.

func boardCounter() func() string {
	n := 0
	return func() string { n++; return fmt.Sprintf("t%d", n) }
}

func openBoard(t *testing.T) *BoardState {
	t.Helper()
	return NewBoard("t1", "Taverna do Javali", "stone")
}

// O plano NÃO tem bordas: quadrado negativo é lugar legítimo, e é para lá que a
// cena cresce quando o mestre empurra a briga para a esquerda.
func TestBoardHasNoEdges(t *testing.T) {
	b := openBoard(t)
	id := boardCounter()

	if err := AddToken(b, BoardToken{Label: "Batedor", X: -40, Y: -12}, id); err != nil {
		t.Errorf("coordenada negativa recusada num plano infinito: %v", err)
	}
	if err := AddToken(b, BoardToken{Label: "Ogro", Footprint: 2, X: 999, Y: 4}, id); err != nil {
		t.Errorf("peça longe da origem recusada: %v", err)
	}
}

// O limite de sanidade não é borda do mapa: é o guarda contra o cliente que
// manda lixo, porque um número absurdo estoura a serialização e a tela de todo
// mundo na mesa.
func TestAbsurdCoordinatesAreRefused(t *testing.T) {
	b := openBoard(t)
	id := boardCounter()

	if err := AddToken(b, BoardToken{Label: "Lixo", X: boardCoordLimit + 1}, id); err == nil {
		t.Error("coordenada absurda foi aceita")
	}
	if err := AddToken(b, BoardToken{Label: "Lixo", Y: -(boardCoordLimit + 1)}, id); err == nil {
		t.Error("coordenada absurda negativa foi aceita")
	}
	if len(b.Tokens) != 0 {
		t.Errorf("a peça recusada entrou assim mesmo: %+v", b.Tokens)
	}
}

func TestBoardVersionRisesOnEveryAcceptedChange(t *testing.T) {
	b := openBoard(t)
	id := boardCounter()
	start := b.Version

	_ = AddToken(b, BoardToken{Label: "Goblin"}, id)
	afterAdding := b.Version
	if afterAdding <= start {
		t.Error("adicionar peça não moveu a versão")
	}
	// Recusa NÃO conta: uma versão que sobe sem o estado mudar faria o cliente
	// descartar broadcast bom.
	_ = AddToken(b, BoardToken{Label: "Lixo", X: boardCoordLimit + 1}, id)
	if b.Version != afterAdding {
		t.Error("uma mutação RECUSADA mexeu na versão")
	}
	RemoveToken(b, "t1")
	if b.Version <= afterAdding {
		t.Error("remover peça não moveu a versão")
	}
}

// A peça escondida some INTEIRA da cópia do jogador. É a assimetria deliberada
// em relação ao `hpHidden` da iniciativa, onde a linha sobrevive sem os números:
// aqui a existência da peça é a emboscada.
func TestHiddenTokenVanishesForPlayers(t *testing.T) {
	b := openBoard(t)
	id := boardCounter()
	_ = AddToken(b, BoardToken{Label: "Bandido", X: 1, Y: 1}, id)
	_ = AddToken(b, BoardToken{Label: "Assassino na viga", X: 2, Y: 2, Hidden: true}, id)

	forPlayer := BoardForRole("player", b)

	if len(forPlayer.Tokens) != 1 || forPlayer.Tokens[0].Label != "Bandido" {
		t.Errorf("o jogador recebeu %d peças: %+v", len(forPlayer.Tokens), forPlayer.Tokens)
	}
	if forGM := BoardForRole("gm", b); len(forGM.Tokens) != 2 {
		t.Errorf("o mestre perdeu a própria emboscada: %d peças", len(forGM.Tokens))
	}
	// Papel desconhecido cai em jogador: errar para o lado que MOSTRA seria
	// vazar por omissão.
	if len(BoardForRole("", b).Tokens) != 1 {
		t.Error("papel vazio recebeu o tabuleiro inteiro")
	}
	if len(b.Tokens) != 2 {
		t.Error("a redação mexeu no tabuleiro original — o mestre perderia a peça")
	}
}

func TestPopulateBoardIsIdempotent(t *testing.T) {
	b := openBoard(t)
	id := boardCounter()
	st := live.EmptyRuntimeState()
	entryID := ContadorDeIds()
	_ = live.AddEntry(st, npc("Ogro", 12), entryID)
	_ = live.AddEntry(st, npc("Bandido", 8), entryID)

	if placed := PopulateBoard(b, st, id, nil, unmeasured); placed != 2 {
		t.Errorf("primeira chamada colocou %d peças, esperado 2", placed)
	}
	if placed := PopulateBoard(b, st, id, nil, unmeasured); placed != 0 {
		t.Errorf("segunda chamada colocou %d peças — quem já está no tabuleiro duplicou", placed)
	}
	if len(b.Tokens) != 2 {
		t.Errorf("o tabuleiro ficou com %d peças", len(b.Tokens))
	}
	// Ninguém empilhado: duas peças no mesmo quadrado seriam uma peça invisível.
	if b.Tokens[0].X == b.Tokens[1].X && b.Tokens[0].Y == b.Tokens[1].Y {
		t.Errorf("as duas peças nasceram no mesmo quadrado: %+v", b.Tokens)
	}
}

/*
Duplicar peça: "mais um zumbi" é a operação mais repetida ao montar encontro.

A convenção do nome é "espécie + número", e o desenho COLORE por espécie — uma
cópia que numere errado nasce pintada como outra criatura.
*/

func tabuleiroCom(labels ...string) *BoardState {
	b := NewBoard("t1", "Cripta", "stone")
	for i, label := range labels {
		b.Tokens = append(b.Tokens, BoardToken{
			ID: fmt.Sprintf("t%d", i), Label: label, X: i, Y: 0, Footprint: 1, Kind: "npc",
		})
	}
	return b
}

func TestTheCopyGetsTheNextFreeNumber(t *testing.T) {
	cases := []struct {
		name       string
		scene      []string
		duplicates string
		want       string
	}{
		{"a fila continua", []string{"Zumbi 1", "Zumbi 2"}, "Zumbi 1", "Zumbi 3"},
		// Menor livre e não maior+1: tirado o Zumbi 2, a próxima cópia volta a
		// ser o Zumbi 2 e a numeração continua colada.
		{"o buraco é preenchido", []string{"Zumbi 1", "Zumbi 3"}, "Zumbi 3", "Zumbi 2"},
		// A peça SEM número ocupa o 1: um "Ogro 1" ninguém distingue do "Ogro".
		{"o sem número vira o 1", []string{"Ogro"}, "Ogro", "Ogro 2"},
		// A ARMADILHA: número no meio do nome não é instância.
		{"número no meio não conta", []string{"Recruta Nv1 Simples"}, "Recruta Nv1 Simples", "Recruta Nv1 Simples 2"},
		// Espécies diferentes não disputam número.
		{"outra espécie não atrapalha", []string{"Zumbi 1", "Goblin 2"}, "Zumbi 1", "Zumbi 2"},
	}
	for _, tc := range cases {
		b := tabuleiroCom(tc.scene...)
		target := ""
		for _, token := range b.Tokens {
			if token.Label == tc.duplicates {
				target = token.ID
			}
		}
		if err := DuplicateToken(b, target, nil, novoIDFixo()); err != nil {
			t.Fatalf("%s: duplicar: %v", tc.name, err)
		}
		dup := b.Tokens[len(b.Tokens)-1]
		if dup.Label != tc.want {
			t.Errorf("%s: a cópia se chama %q, esperado %q", tc.name, dup.Label, tc.want)
		}
	}
}

// SEM LAÇO a cópia é um PEÃO MUDO: leva o corpo e deixa os dois vínculos para
// trás, que é o certo para cenário e para a peça que vai entrar na fila depois.
func TestTheCopyTakesTheBodyAndNotTheLink(t *testing.T) {
	b := tabuleiroCom("Zumbi 1")
	entry := "e7"
	var character int64 = 42
	b.Tokens[0].EntryID = &entry
	b.Tokens[0].CharacterID = &character
	b.Tokens[0].Footprint = 2
	b.Tokens[0].Hidden = true

	if err := DuplicateToken(b, "t0", nil, novoIDFixo()); err != nil {
		t.Fatalf("duplicar: %v", err)
	}

	dup := b.Tokens[len(b.Tokens)-1]
	if dup.EntryID != nil || dup.CharacterID != nil {
		t.Errorf("a cópia levou o vínculo junto: entryId=%v characterId=%v", dup.EntryID, dup.CharacterID)
	}
	if dup.Footprint != 2 {
		t.Errorf("a cópia nasceu com tamanho %d, esperado 2", dup.Footprint)
	}
	// O segundo zumbi da emboscada também está escondido.
	if !dup.Hidden {
		t.Error("a cópia de uma peça escondida nasceu visível")
	}
}

// COM LAÇO a cópia entra na fila junto: os dois zumbis compartilham a linha, e
// por isso a mesma barra de PV.
//
// O eixo é a LINHA e não a ficha: o `board_view` indexa a barra por `entryId`
// (`saude[*t.EntryID]`), então é a linha que decide se um dano aparece nas duas
// peças ou só numa. Um zumbi sequer TEM ficha — NPC entra na fila com
// `characterId` nulo por construção.
func TestTheCopyWithALoopSharesTheQueueLine(t *testing.T) {
	b := tabuleiroCom("Zumbi 1")
	entry := "e7"
	b.Tokens[0].EntryID = &entry

	row := live.InitiativeEntry{ID: "e7", Label: "Zumbi", Type: "npc"}
	if err := DuplicateToken(b, "t0", &row, novoIDFixo()); err != nil {
		t.Fatalf("duplicar: %v", err)
	}

	dup := b.Tokens[len(b.Tokens)-1]
	if dup.EntryID == nil || *dup.EntryID != "e7" {
		t.Errorf("a cópia aponta para a linha %v, esperado e7 — sem ela não há barra de PV", dup.EntryID)
	}
}

// O LAÇO manda nos DOIS vínculos, e a ficha vem da LINHA e não da original.
//
// É o que mantém peça e linha coerentes quando a cópia ganha uma linha NOVA: a
// linha nova de um NPC não tem ficha, e herdar o `characterId` da original ali
// daria uma peça que diz ser de um personagem que a fila dela não conhece —
// posse e deslocamento (os dois que o `characterId` decide) sairiam de uma ficha
// que não é a daquele combatente.
func TestTheCopyTakesTheSheetFromTheLineAndNotFromTheOriginal(t *testing.T) {
	b := tabuleiroCom("Arwen")
	entry := "e1"
	var fromOriginal int64 = 42
	b.Tokens[0].EntryID = &entry
	b.Tokens[0].CharacterID = &fromOriginal

	// A linha nova é de NPC: sem ficha.
	row := live.InitiativeEntry{ID: "e9", Label: "Zumbi 2", Type: "npc"}
	if err := DuplicateToken(b, "t0", &row, novoIDFixo()); err != nil {
		t.Fatalf("duplicar: %v", err)
	}

	dup := b.Tokens[len(b.Tokens)-1]
	if dup.CharacterID != nil {
		t.Errorf("a cópia levou a ficha %d da original, e a linha dela não tem ficha nenhuma", *dup.CharacterID)
	}
	if dup.EntryID == nil || *dup.EntryID != "e9" {
		t.Errorf("a cópia aponta para %v, esperado a linha nova e9", dup.EntryID)
	}
}

// COLAR pousa onde se está OLHANDO, e não colado na original.
//
// É a diferença inteira para o duplicar: o colar existe para pôr a cópia longe,
// noutra parte do mapa ou noutra aba.
func TestThePasteLandsOnTheGivenSquare(t *testing.T) {
	b := tabuleiroCom("Zumbi 1")
	b.Tokens[0].X, b.Tokens[0].Y = 0, 0
	template := b.Tokens[0]

	if err := PasteToken(b, template, nil, 12, 7, novoIDFixo()); err != nil {
		t.Fatalf("colar: %v", err)
	}

	dup := b.Tokens[len(b.Tokens)-1]
	if dup.X != 12 || dup.Y != 7 {
		t.Errorf("a cópia pousou em (%d,%d), esperado (12,7)", dup.X, dup.Y)
	}
	if dup.Label == "Zumbi 1" {
		t.Error("a cópia ficou com o mesmo nome — dois 'Zumbi 1' no mesmo mapa")
	}
}

// A cópia colada NÃO herda o "de onde veio".
//
// Aquilo é a memória do último pouso DESTA peça, e uma que nasce agora não tem
// para onde voltar. Colando entre abas seria pior: o voltar mandaria a cópia
// para um quadrado de OUTRO mapa.
func TestThePastedCopyHasNowhereToGoBackTo(t *testing.T) {
	b := tabuleiroCom("Ogro")
	b.Tokens[0].CameFrom = &engine.Square{X: 3, Y: 4}
	template := b.Tokens[0]

	if err := PasteToken(b, template, nil, 9, 9, novoIDFixo()); err != nil {
		t.Fatalf("colar: %v", err)
	}

	if dup := b.Tokens[len(b.Tokens)-1]; dup.CameFrom != nil {
		t.Errorf("a cópia nasceu com um voltar para (%d,%d), onde ela nunca esteve",
			dup.CameFrom.X, dup.CameFrom.Y)
	}
}

// A casa OCUPADA empurra a cópia para a vizinha: pousar em cima esconde a de
// baixo sem dizer nada.
func TestThePasteDoesNotLandOnTopOfAnother(t *testing.T) {
	b := tabuleiroCom("Zumbi 1")
	b.Tokens[0].X, b.Tokens[0].Y = 5, 5
	template := b.Tokens[0]

	if err := PasteToken(b, template, nil, 5, 5, novoIDFixo()); err != nil {
		t.Fatalf("colar: %v", err)
	}

	dup := b.Tokens[len(b.Tokens)-1]
	if dup.X == 5 && dup.Y == 5 {
		t.Error("a cópia pousou em cima da original, e uma some debaixo da outra")
	}
}

// Ao LADO, e não em cima nem na fileira de entrada: quem duplica o zumbi do
// canto do mapa espera o irmão dele ali do lado.
func TestTheCopyIsBornBesideAndNotOnTop(t *testing.T) {
	b := tabuleiroCom("Zumbi 1")
	b.Tokens[0].X, b.Tokens[0].Y = 30, 12

	if err := DuplicateToken(b, "t0", nil, novoIDFixo()); err != nil {
		t.Fatalf("duplicar: %v", err)
	}

	dup := b.Tokens[len(b.Tokens)-1]
	if dup.X == 30 && dup.Y == 12 {
		t.Error("a cópia nasceu em cima do original")
	}
	if abs(dup.X-30) > 1 || abs(dup.Y-12) > 1 {
		t.Errorf("a cópia nasceu em (%d,%d), longe do original (30,12)", dup.X, dup.Y)
	}
}

func novoIDFixo() func() string {
	n := 0
	return func() string {
		n++
		return fmt.Sprintf("copia%d", n)
	}
}

/*
O lugar marcado no mapa.

Nem tudo que importa é criatura ou móvel: a armadilha, a porta que range, o
ponto de encontro. Até aqui o mestre só tinha a saída de criar uma PEÇA
`object`, e peça ocupa quadrado, entra na conta de quem o gabarito pega e vira
alvo. O marcador aponta e mais nada.
*/

// Ele nasce ESCONDIDO e some inteiro da cópia do jogador — a mesma redação da
// peça, e não uma segunda política.
func TestTheHiddenMarkerVanishesForThePlayer(t *testing.T) {
	b := NewBoard("t1", "Cripta", "crypt")
	if err := AddMarker(b, BoardMarker{X: 2, Y: 3, Text: "1A", Color: "carmim", Hidden: true}, novoIDFixo()); err != nil {
		t.Fatalf("marcar: %v", err)
	}
	if err := AddMarker(b, BoardMarker{X: 5, Y: 5, Text: "B", Color: "ouro"}, novoIDFixo()); err != nil {
		t.Fatalf("marcar: %v", err)
	}

	fromTable := BoardForRole("player", b)

	if len(b.Markers) != 2 {
		t.Fatalf("o mestre ficou com %d marcadores", len(b.Markers))
	}
	if len(fromTable.Markers) != 1 || fromTable.Markers[0].Text != "B" {
		t.Errorf("a mesa recebeu %+v; o escondido tinha de sumir inteiro", fromTable.Markers)
	}
}

// O rótulo tem DUAS letras, cortadas em runas: "Ê2A" não pode virar meio
// caractere na tela.
func TestTheMarkerFitsInTwoLetters(t *testing.T) {
	b := NewBoard("t1", "Cripta", "crypt")
	if err := AddMarker(b, BoardMarker{X: 0, Y: 0, Text: "Ê2A", Color: "azul"}, novoIDFixo()); err != nil {
		t.Fatalf("marcar: %v", err)
	}

	if got := b.Markers[0].Text; got != "Ê2" {
		t.Errorf("o rótulo ficou %q, esperado %q", got, "Ê2")
	}
}

// A cor vem de um conjunto FECHADO: ela vira classe na tela, e aceitar qualquer
// string deixaria o cliente escrever CSS no estado da mesa.
func TestTheMarkerColorComesFromAClosedSet(t *testing.T) {
	b := NewBoard("t1", "Cripta", "crypt")
	if err := AddMarker(b, BoardMarker{X: 0, Y: 0, Text: "X", Color: "url(javascript:alert(1))"}, novoIDFixo()); err != nil {
		t.Fatalf("marcar: %v", err)
	}

	if got := b.Markers[0].Color; got != "ouro" {
		t.Errorf("a cor virou %q; fora do conjunto ela tem de cair no padrão", got)
	}
	// E o mesmo vale ao ALTERAR: o patch não é uma porta de trás.
	outside := "vermelho-do-cliente"
	if err := UpdateMarker(b, b.Markers[0].ID, MarkerPatch{Color: &outside}); err != nil {
		t.Fatalf("alterar: %v", err)
	}
	if got := b.Markers[0].Color; got != "ouro" {
		t.Errorf("o patch escreveu a cor %q", got)
	}
	// O CONTROLE: a cor do conjunto entra, ao marcar e ao alterar. Sem ele, um conjunto que recusasse tudo passaria.
	if err := AddMarker(b, BoardMarker{X: 1, Y: 0, Text: "Y", Color: "azul"}, novoIDFixo()); err != nil {
		t.Fatalf("marcar em azul: %v", err)
	}
	if got := b.Markers[1].Color; got != "azul" {
		t.Errorf("marcado em azul, ficou %q", got)
	}
	green := "verde"
	if err := UpdateMarker(b, b.Markers[0].ID, MarkerPatch{Color: &green}); err != nil {
		t.Fatalf("pintar de verde: %v", err)
	}
	if got := b.Markers[0].Color; got != "verde" {
		t.Errorf("pintado de verde, ficou %q", got)
	}
}

// Revelar é o gesto seguinte a marcar, e é o que a mesa vê mudar.
func TestRevealingTheMarkerHandsItToTheTable(t *testing.T) {
	b := NewBoard("t1", "Cripta", "crypt")
	if err := AddMarker(b, BoardMarker{X: 1, Y: 1, Text: "A", Color: "ouro", Hidden: true}, novoIDFixo()); err != nil {
		t.Fatalf("marcar: %v", err)
	}
	visible := false

	if err := UpdateMarker(b, b.Markers[0].ID, MarkerPatch{Hidden: &visible}); err != nil {
		t.Fatalf("revelar: %v", err)
	}

	if len(BoardForRole("player", b).Markers) != 1 {
		t.Error("revelado, o marcador continuou fora da cópia da mesa")
	}
}

// ── OS TETOS QUE O ESTADO CARREGA EM TODO BROADCAST (ALE-315) ────────────────
//
// O `MaxTokens` e o `boardMaxMarkers` não tinham teste NENHUM, e são os
// dois de maior consequência dos quatro do tabuleiro. A diferença para o traço e
// o retângulo está na docstring deles: aqueles recusam UM GESTO grande demais;
// estes dois seguram o ESTADO, que é gravado e que **todo broadcast carrega**.
//
// O que se prova aqui é a FRONTEIRA, e não "absurdo é recusado": o teto entra no
// número, então um teto trocado por outro tem de reprovar. É a lição que a
// ALE-311 registrou sobre esperado que não prende.

// O 200 sai da docstring — *"vinte tokens é uma mesa cheia; 200 é um acidente"* —
// e a frase carrega o valor ofensor, que é o que a casa cobra de toda recusa.
func TestTheBoardAcceptsTwoHundredTokensAndRefusesTheNextOne(t *testing.T) {
	b := NewBoard("b", "Cripta", "stone")
	nextID := boardCounter()

	// AS 200 PRIMEIRAS ENTRAM. Sem esta metade, um teto trocado por 1 passaria
	// no caso de baixo — "a 201ª é recusada" é verdade também quando a 2ª é.
	for i := 0; i < 200; i++ {
		if err := AddToken(b, BoardToken{Label: "Goblin", X: i % 40, Y: i / 40}, nextID); err != nil {
			t.Fatalf("a peça %d de 200 foi recusada: %v", i+1, err)
		}
	}
	if len(b.Tokens) != 200 {
		t.Fatalf("o tabuleiro ficou com %d peças, e as 200 entraram", len(b.Tokens))
	}

	err := AddToken(b, BoardToken{Label: "A gota d'água", X: 0, Y: 0}, nextID)
	if err == nil {
		t.Fatal("a 201ª peça entrou — sem teto o estado cresce sem limite, e TODO broadcast o carrega")
	}
	// A FRASE, e não só o erro: ela diz quantas há e qual é o teto, porque quem
	// a lê está no meio de uma sessão.
	if !strings.Contains(err.Error(), "200 peças") || !strings.Contains(err.Error(), "teto 200") {
		t.Errorf("a recusa saiu %q, sem o número de peças ou sem o teto", err)
	}
	if len(b.Tokens) != 200 {
		t.Errorf("a recusa mexeu no tabuleiro: ficou com %d peças", len(b.Tokens))
	}
}

// TestTheBoardAcceptsOneHundredMarkersAndRefusesTheNextOne: o irmão, e o teto é
// outro de propósito — marcador é anotação, peça é gente.
func TestTheBoardAcceptsOneHundredMarkersAndRefusesTheNextOne(t *testing.T) {
	b := NewBoard("b", "Cripta", "stone")
	nextID := boardCounter()

	for i := 0; i < 100; i++ {
		if err := AddMarker(b, BoardMarker{X: i % 20, Y: i / 20}, nextID); err != nil {
			t.Fatalf("o marcador %d de 100 foi recusado: %v", i+1, err)
		}
	}
	if len(b.Markers) != 100 {
		t.Fatalf("o tabuleiro ficou com %d marcadores, e os 100 entraram", len(b.Markers))
	}

	err := AddMarker(b, BoardMarker{X: 0, Y: 0}, nextID)
	if err == nil {
		t.Fatal("o 101º marcador entrou — o estado inteiro viaja em todo broadcast")
	}
	if !strings.Contains(err.Error(), "100 marcadores") || !strings.Contains(err.Error(), "teto 100") {
		t.Errorf("a recusa saiu %q, sem o número ou sem o teto", err)
	}
	if len(b.Markers) != 100 {
		t.Errorf("a recusa mexeu no tabuleiro: ficou com %d marcadores", len(b.Markers))
	}
}
