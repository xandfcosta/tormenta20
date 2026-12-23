package api

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"t20engine/app"
	"t20engine/app/character"
	"t20engine/domain/engine"
	"t20engine/serve/web/sheetui"
)

// AS PORTAS DA FICHA PARA A MESA CONFEREM QUEM PEDE (ADR 0017).
//
// O golpe, a manobra, o Mirar, a bola de fogo do encanto e a magia rolada saem da ficha e gravam na sessão. A
// rota da ficha confere o alcance antes de chamar, mas a trava mora em quem grava: o próximo chamador da mesma
// porta não teria de lembrar disso. E a porta propõe o golpe EM NOME DO DONO, então um terceiro que passasse por
// ela atacaria com o personagem de outro.
//
// Por que um mapa escrito à mão, e não a reflexão do `TestEverySheetCommandRefusesWhoDoesNotReachTheSheet`: as
// portas são as da interface `sheetui.Deps` que gravam na mesa, e a interface mistura leituras e gravações. A
// reflexão não sabe qual é qual.
func TestTheSheetPortsToTheTableRefuseWhoDoesNotReachTheSheet(t *testing.T) {
	f, barbaro, goblin := barbarianOnTurn(t)
	stranger := seedUser(t, f.s, "estranho@t.com")
	host := f.s.sheetHost()
	ctx := context.Background()
	them := app.Caller{ID: stranger}

	ports := map[string]func() error{
		"ProposeStrikeOnTable": func() error {
			return host.ProposeStrikeOnTable(ctx, them, barbaro, sheetui.ActionStrike{TargetEntryID: goblin})
		},
		"FireBlastOnTable": func() error {
			return host.FireBlastOnTable(ctx, them, barbaro, goblin, character.Blast{
				EnchantBlast: engine.EnchantBlast{ID: "flamejante", Name: "Bola de fogo"}, Total: 12,
			})
		},
		"AimOnTable": func() error { return host.AimOnTable(ctx, them, barbaro, goblin, "") },
		"PublishSpellCast": func() error {
			return host.PublishSpellCast(ctx, them, barbaro, character.SpellCast{Name: "Luz"})
		},
	}
	before := sessionSnapshot(t, f)
	for name, port := range ports {
		if err := port(); !errors.Is(err, app.ErrForbidden) {
			t.Errorf("%s com quem não alcança a ficha devolveu %v, e devia recusar com app.ErrForbidden", name, err)
		}
	}
	if after := sessionSnapshot(t, f); after != before {
		t.Errorf("as portas recusadas mudaram a sessão:\nantes  %s\ndepois %s", before, after)
	}
}

// sessionSnapshot é o estado da sessão em texto, para comparar o antes e o depois inteiros.
func sessionSnapshot(t *testing.T, f sceneFixture) string {
	t.Helper()
	state, err := f.s.sessions.State(context.Background(), f.sessionID)
	if err != nil {
		t.Fatalf("ler a sessão %d: %v", f.sessionID, err)
	}
	out, err := json.Marshal(state)
	if err != nil {
		t.Fatalf("serializar a sessão: %v", err)
	}
	return string(out)
}
