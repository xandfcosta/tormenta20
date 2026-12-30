package api

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"t20engine/app"
	"t20engine/app/campaign"
	"t20engine/domain/board"
	"t20engine/domain/book"
	"t20engine/domain/creature"
	"t20engine/serve/web/master"
)

// TODO COMANDO DA CAMPANHA PASSA PELA TRAVA DE CAMPANHA, antes da transação dele (ADR 0014).
//
// # O que a trava protege
//
// O id da campanha, do NPC e do lugar vêm do CAMINHO ou do rascunho, e todos são digitáveis. Sem ela, o mestre de
// uma mesa alcança a preparação de OUTRA — o elenco, o acervo de lugares, as regras —, que é o material mais privado
// que um mestre tem.
//
// A trava mora no COMANDO, e não na cena que o chama: a cena que conferisse o dono antes de chamar deixaria o
// próximo chamador do mesmo comando responsável por lembrar disso. Foi o que aconteceu com os lugares, que a aba
// Lugares, o rascunho e a Mesa conferiam cada um por conta própria.
//
// # Por que REFLEXÃO e não uma lista de casos
//
// Porque a lista escrita à mão é o que envelhece. O critério é mecânico: **todo método exportado de
// `campaign.Commands` recebe um `app.Caller`**, e o caso o exercita com alguém que não é dono da campanha. O que
// não recebe está em `commandsWithoutACaller`, com o motivo; um comando novo que não receba e não esteja lá
// reprova pelo nome. Das leituras, entram as do elenco, que também recebem quem pede: as outras são autorizadas
// pela cena que as desenha.
func TestEveryCampaignCommandGoesThroughTheCampaignLock(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t.com")
	intruder := seedUser(t, s, "intruso@t.com")
	foreign := seedCampaign(t, s, owner)
	commands, reads := s.campaignCommands(), s.campaignReads()
	ctx := context.Background()
	them := app.Caller{ID: intruder}

	// Um NPC e um lugar REAIS na campanha alheia: sem eles, um gesto poderia recusar por "não existe" e o caso
	// leria isso como se fosse a trava. O NPC nasce num comando, como nasce pela Mesa: fora de um, gravar é erro.
	var npcID int64
	err := s.gestureTx.Do(ctx, "semear o npc", func(ctx context.Context) (err error) {
		npcID, err = commands.SaveNPC(ctx, app.Caller{ID: owner}, foreign, "Ogro do dono", aBookBlock(t))
		return err
	})
	if err != nil {
		t.Fatalf("semear o npc da campanha alheia: %v", err)
	}
	crypt, err := commands.CreatePlace(ctx, app.Caller{ID: owner}, foreign, "Cripta do dono", "crypt")
	if err != nil {
		t.Fatalf("semear o lugar da campanha alheia: %v", err)
	}

	gestures := map[string]func() error{
		"SaveNPC": func() error {
			_, e := commands.SaveNPC(ctx, them, foreign, "Intruso", aBookBlock(t))
			return e
		},
		"RewriteNPC": func() error {
			return commands.RewriteNPC(ctx, them, foreign, npcID, "Renomeado pelo intruso", aBookBlock(t))
		},
		"EraseNPC": func() error {
			_, e := commands.EraseNPC(ctx, them, foreign, npcID)
			return e
		},
		"NPCBlock": func() error {
			_, _, e := reads.NPCBlock(ctx, them, foreign, npcID)
			return e
		},
		"CloneNPC": func() error {
			_, _, e := commands.CloneNPC(ctx, them, foreign, npcID, "Cópia")
			return e
		},
		"Rename": func() error { return commands.Rename(ctx, them, foreign, "Tomada", "") },
		"RotateInvite": func() error {
			_, e := commands.RotateInvite(ctx, them, foreign)
			return e
		},
		"Delete": func() error { return commands.Delete(ctx, them, foreign) },
		"CreateNumberedSession": func() error {
			_, e := commands.CreateNumberedSession(ctx, them, foreign, 1,
				sql.NullString{String: "Invasão", Valid: true}, sql.NullString{})
			return e
		},
		"NewSession": func() error {
			_, e := commands.NewSession(ctx, them, foreign, "Invasão")
			return e
		},
		"SaveIgnoredRules": func() error {
			_, e := commands.SaveIgnoredRules(ctx, them, foreign, nil)
			return e
		},
		"SaveTableImprovement": func() error {
			_, _, e := commands.SaveTableImprovement(ctx, them, foreign, campaign.TableImprovementDraft{Name: "Intrusa"})
			return e
		},
		"RemoveTableImprovement": func() error {
			_, e := commands.RemoveTableImprovement(ctx, them, foreign, "qualquer")
			return e
		},
		"SaveTableRule": func() error {
			_, _, e := commands.SaveTableRule(ctx, them, foreign, campaign.TableRuleDraft{Name: "Intrusa"})
			return e
		},
		"FlipTableRule": func() error {
			_, e := commands.FlipTableRule(ctx, them, foreign, "qualquer")
			return e
		},
		"RemoveTableRule": func() error {
			_, e := commands.RemoveTableRule(ctx, them, foreign, "qualquer")
			return e
		},
		"CreatePlace": func() error {
			_, e := commands.CreatePlace(ctx, them, foreign, "Cripta invadida", "crypt")
			return e
		},
		"EditPlace": func() error {
			_, e := commands.EditPlace(ctx, them, foreign, crypt.ID, func(*board.BoardState) error { return nil })
			return e
		},
		"DropPictureFromPlaces": func() error {
			return commands.DropPictureFromPlaces(ctx, them, foreign, "qualquer")
		},
		"RemovePlace": func() error { return commands.RemovePlace(ctx, them, foreign, crypt.ID) },
		"ArchivePlace": func() error {
			_, e := commands.ArchivePlace(ctx, them, foreign, &board.BoardState{Version: 1, Place: "Cripta do dono"})
			return e
		},
	}

	authorized, noCaller := campaignGestures()
	for _, name := range authorized {
		exercises, hasCase := gestures[name]
		if !hasCase {
			t.Errorf("o gesto %q da campanha recebe um `app.Caller` e este caso não o exercita.\n"+
				"Todo gesto autorizado tem de ser recusado para quem não é dono da campanha — acrescente a "+
				"linha no mapa acima.", name)
			continue
		}
		if err := exercises(); !errors.Is(err, app.ErrForbidden) {
			t.Errorf("o gesto %q aceitou um intruso: devolveu %v, e a trava devolve `app.ErrForbidden`",
				name, err)
		}
	}

	// O DENOMINADOR, e ele tem duas metades. A primeira: uma campanha que perdesse os métodos daria zero gestos e
	// o laço acima passaria sobre nada.
	if len(authorized) < len(gestures) {
		t.Errorf("a reflexão achou só %d gestos autorizados, e o mapa exercita %d: ou um gesto deixou de receber "+
			"`app.Caller`, ou o critério deixou de casar", len(authorized), len(gestures))
	}
	// A segunda: o comando que não recebe quem pede só fica de fora com o motivo escrito.
	for _, name := range noCaller {
		if _, said := commandsWithoutACaller[name]; !said {
			t.Errorf("o comando %q da campanha não recebe `app.Caller`, e um comando que ESCREVE sem receber quem "+
				"pede não tem como recusar um intruso.\nFaça-o receber `app.Caller` e conferir o dono dentro da "+
				"transação, ou, se quem autoriza é outro, ponha-o em `commandsWithoutACaller` dizendo quem.", name)
		}
	}
	for name := range commandsWithoutACaller {
		if !slices.Contains(noCaller, name) {
			t.Errorf("%q está em `commandsWithoutACaller`, mas não é mais um comando sem `app.Caller`: tire-o "+
				"da lista", name)
		}
	}
}

// commandsWithoutACaller são os comandos da campanha que não recebem quem pede, e quem os autoriza.
var commandsWithoutACaller = map[string]string{
	"RecordMissingGeneses": "o boot, que não tem conta",
	"HandOverCampaigns":    "a exclusão de conta, que só o admin faz (accounts.Commands.Delete)",
	"Open":                 "ninguém: quem abre a campanha é o dono dela",
	"Seat":                 "o convite da campanha, que o comando confere",
}

// aBookBlock é o bloco do Ogro, copiado do verbete como a cena faz.
//
// Escrever um bloco à mão aqui faria o caso reprovar na VALIDAÇÃO e não na trava — foi o que aconteceu na
// primeira corrida, e a mensagem dizia "o tipo não é um dos tipos de criatura do livro".
func aBookBlock(t *testing.T) creature.Block {
	t.Helper()
	v := book.EntryByID("ogro")
	if v == nil {
		t.Fatal("o ogro saiu do bestiário — o caso precisa de um verbete de verdade")
	}
	return master.CopyOfEntry(*v)
}

// campaignGestures separa os gestos da campanha — todo comando, e as leituras do elenco — pelos que recebem
// `app.Caller`, que é a marca de "este gesto é autorizado". A leitura do elenco sem `app.Caller` é o `Cast`,
// cuja porta é gateada pela rota que a desenha, e não entra.
func campaignGestures() (withCaller, noCaller []string) {
	caller := reflect.TypeOf(app.Caller{})
	var methods []reflect.Method
	commands := reflect.TypeOf(campaign.Commands{})
	for i := 0; i < commands.NumMethod(); i++ {
		methods = append(methods, commands.Method(i))
	}
	reads := reflect.TypeOf(campaign.Reads{})
	for i := 0; i < reads.NumMethod(); i++ {
		if m := reads.Method(i); strings.Contains(m.Name, "NPC") {
			methods = append(methods, m)
		}
	}
	for _, m := range methods {
		asks := false
		for a := 1; a < m.Type.NumIn(); a++ {
			if m.Type.In(a) == caller {
				asks = true
				break
			}
		}
		if asks {
			withCaller = append(withCaller, m.Name)
		} else {
			noCaller = append(noCaller, m.Name)
		}
	}
	return withCaller, noCaller
}
