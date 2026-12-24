package api

import (
	"context"
	"slices"
	"testing"

	"t20engine/app"
	"t20engine/app/boards"
	"t20engine/app/session"
	"t20engine/domain/board"
	"t20engine/domain/live"
	"t20engine/infra/events"
)

// O QUE ANDA ENTRE DECIDIR E GRAVAR FAZ O GESTO DECIDIR DE NOVO. A intercalação é forçada: a porta que o gesto chama ao
// decidir faz, só na primeira vez, o que a outra pessoa faria nessa janela.

// ENCERRAR A CENA com a campanha ou a própria aba mudando no meio: a cena vai ao acervo como a mesa a deixou por
// último, e a aba fecha.
func TestEndingASceneDecidesAgainWhenSomethingMovedMeanwhile(t *testing.T) {
	cases := []struct {
		name       string
		meanwhile  func(t *testing.T, f sceneFixture)
		wantPieces int
	}{
		{"a campanha ganhou um lugar", func(t *testing.T, f sceneFixture) {
			if _, err := f.s.campaignCommands().CreatePlace(t.Context(), masterOf(t, f.s, f.campaignID), f.campaignID, "Cripta", "stone"); err != nil {
				t.Fatalf("criar o lugar no meio: %v", err)
			}
		}, 1},
		{"a aba ganhou uma peça", func(t *testing.T, f sceneFixture) { mapToken(t, f, "Lobo", 2, 2) }, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newSceneFixture(t)
			opened := f.seedOpenBoard(t, "stone")
			mapToken(t, f, "Ogro", 1, 1)
			decisions, pieces := 0, 0

			left, err := f.s.boards.EndScene(t.Context(), f.sessionID, opened.ID,
				func(ctx context.Context, scene *board.BoardState) (func(context.Context) error, error) {
					decisions, pieces = decisions+1, len(scene.Tokens)
					record, err := f.s.campaignCommands().ArchivePlace(ctx, masterOf(t, f.s, f.campaignID), f.campaignID, scene)
					if decisions == 1 {
						c.meanwhile(t, f)
					}
					return record, err
				})

			if err != nil || left != 0 {
				t.Fatalf("encerrar devolveu %d abas e %v; esperava nenhuma e sem erro", left, err)
			}
			if decisions != 2 {
				t.Errorf("o encerrar decidiu %d vezes; a gravação tinha de recusar a primeira", decisions)
			}
			if pieces != c.wantPieces {
				t.Errorf("a cena guardada tem %d peças; esperava %d, as que estavam na mesa ao fechar", pieces, c.wantPieces)
			}
			archived := 0
			for _, place := range f.s.campaignReads().Places(t.Context(), f.campaignID) {
				if place.Name == opened.Place {
					archived++
				}
			}
			if archived != 1 {
				t.Errorf("a cena está %d vezes no acervo; esperava uma", archived)
			}
		})
	}
}

// DOIS "ENCERRAR" JUNTOS NA ABA PADRÃO fecham UMA cena: o segundo pediu a mesma, e não a que sobrou.
func TestTwoEndingsOfTheDefaultTabCloseOnlyOne(t *testing.T) {
	f := newSceneFixture(t)
	first := f.seedOpenBoard(t, "stone")
	second := f.seedOpenBoard(t, "stone")
	raced := false

	left, err := f.s.boards.EndScene(t.Context(), f.sessionID, defaultTab,
		func(ctx context.Context, _ *board.BoardState) (func(context.Context) error, error) {
			if !raced {
				raced = true
				if err := closesTheTab(ctx, f.s.boards, f.sessionID, first.ID); err != nil {
					t.Fatalf("o outro encerrar: %v", err)
				}
			}
			return func(context.Context) error { return nil }, nil
		})

	if err != nil || left != 1 {
		t.Errorf("sobraram %d abas e o erro foi %v; esperava 1 e nenhum", left, err)
	}
	if ids, _ := f.s.boards.OpenBoardIDs(t.Context(), f.sessionID); !slices.Equal(ids, []string{second.ID}) {
		t.Errorf("ficaram abertas %v; esperava só a segunda, %s", ids, second.ID)
	}
}

// O ID DO BLOCO COPIADO levado no meio pelo NPC de OUTRA campanha: a cópia decide outro. O da mesma campanha não
// provaria a conferência do id, porque a linha do tempo dela já anda e recusa antes.
func TestTheCopiedBlockTakesAnotherIDWhenTheirsIsTaken(t *testing.T) {
	f := newSceneFixture(t)
	block := seedsNPC(t, f.s, f.campaignID, "Zumbi", `{`+minimalBlock+`}`)
	if _, err := f.s.sessions.AddInitiativeEntry(t.Context(), f.sessionID, live.InitiativeEntry{
		Label: "Zumbi", Initiative: 10, Type: "npc", CreatureID: &block,
	}); err != nil {
		t.Fatalf("semear a linha: %v", err)
	}
	f.seedOpenBoard(t, "stone")
	id, _ := tokenOnTheQueue(t, f, "Zumbi")
	commands, gm := f.s.campaignCommands(), app.Caller{ID: f.gm}
	elsewhere := seedCampaign(t, f.s, f.gm)
	var taken int64
	var decided []int64

	_, err := boards.NewGestures(f.s.boards, f.s.sessions, session.Access{}).Copy(t.Context(), boards.CopyRequest{
		SessionID: f.sessionID, Bond: boards.BondOwnBlock, Template: *board.FindToken(nowBoard(t, f), id),
		CloneBlock: func(ctx context.Context, row live.InitiativeEntry, name string) (int64, func(context.Context) error, error) {
			cloneID, record, err := commands.CloneNPC(ctx, gm, f.campaignID, *row.CreatureID, name)
			decided = append(decided, cloneID)
			if taken == 0 {
				var saveErr error
				if taken, saveErr = commands.SaveNPC(ctx, gm, elsewhere, "Goblin", aBookBlock(t)); saveErr != nil {
					t.Fatalf("o outro NPC: %v", saveErr)
				}
			}
			return cloneID, record, err
		},
	})

	if err != nil {
		t.Fatalf("a cópia não se refez: %v", err)
	}
	if len(decided) != 2 || decided[0] != taken || decided[1] == taken {
		t.Errorf("a cópia decidiu os ids %v, e o %d foi levado no meio", decided, taken)
	}
	if other, err := f.s.fixtureWrites().GetCampaignCreature(t.Context(), taken); err != nil || other.Name != "Goblin" {
		t.Errorf("o NPC que levou o id ficou %q (%v); a cópia gravou por cima dele", other.Name, err)
	}
}

// firstLoadThen é o retrato que faz `then` logo depois da primeira aba refeita por ele.
type firstLoadThen struct {
	boards.BoardSnapshots
	then func()
	done *bool
}

func (s firstLoadThen) Load(ctx context.Context, sessionID int64, boardID string) (*boards.RebuiltBoard, error) {
	rebuilt, err := s.BoardSnapshots.Load(ctx, sessionID, boardID)
	if !*s.done {
		*s.done = true
		s.then()
	}
	return rebuilt, err
}

// A REMEDIDA EM DUAS ABAS com uma delas mudando no meio acerta as duas, e não perde a peça que entrou.
func TestRemeasuringTwoTabsDecidesAgainWhenOneMoved(t *testing.T) {
	f := newSceneFixture(t)
	heroID := int64(7)
	tabs := []*board.BoardState{f.seedOpenBoard(t, "stone"), f.seedOpenBoard(t, "stone")}
	for _, tab := range tabs {
		if _, err := f.s.boards.AddToken(t.Context(), f.sessionID, tab.ID,
			board.BoardToken{Label: "Herói", X: 1, Y: 1, CharacterID: &heroID}); err != nil {
			t.Fatalf("pôr a peça: %v", err)
		}
	}
	store := boards.NewStore(f.s.gestureTx, firstLoadThen{
		BoardSnapshots: boards.NewSnapshots(f.s.gestureTx), done: new(bool),
		then: func() { mapToken(t, f, "Lobo", 2, 2) },
	}, live.NewUUID, &events.Bus{})

	if err := store.RemeasureCharacter(t.Context(), f.sessionID, heroID, board.TokenMovement{Squares: 9}); err != nil {
		t.Fatalf("medir de novo: %v", err)
	}

	for i, tab := range tabs {
		now := boardRead(f.s.boards.Get(t.Context(), f.sessionID, tab.ID))
		if now.Tokens[0].SpeedSquares != 9 {
			t.Errorf("na aba %d o herói ficou com %d quadrados; esperava 9", i+1, now.Tokens[0].SpeedSquares)
		}
		if want := 2 - i; len(now.Tokens) != want {
			t.Errorf("a aba %d ficou com %d peças; esperava %d", i+1, len(now.Tokens), want)
		}
	}
}
