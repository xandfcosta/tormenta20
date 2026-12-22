package api

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"t20engine/app"
	"t20engine/app/character"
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
		_, dto, err := sheet.Rebuilt(ctx, s.fixtureWrites(), s.catalogs, sheetID)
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

