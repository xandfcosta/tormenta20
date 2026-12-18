package api

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"t20engine/app"
	"t20engine/app/campaign"
	"t20engine/domain/book"
	"t20engine/domain/creature"
	"t20engine/serve/web/master"
)

// TODO GESTO DO ELENCO PASSA PELA TRAVA DE CAMPANHA.
//
// # O que a trava protege
//
// O id do NPC vem do CAMINHO ou do rascunho, e os dois são digitáveis. Sem ela,
// o mestre de uma mesa alcança o elenco de OUTRA — e o elenco guarda a
// preparação da campanha, que é o material mais privado que um mestre tem.
//
// Ela existia em dois lugares antes da ALE-353: na cena da Mesa e no
// `app/initiative`, com um comentário na cena avisando *"Duas cópias dariam duas
// travas, e a que envelhecesse seria a de menos uso"*. Hoje é uma, nos
// comandos e leituras do elenco da campanha.
//
// # Por que REFLEXÃO e não uma lista de quatro casos
//
// Porque a lista escrita à mão é o que envelhece. Um gesto NOVO no elenco — e
// vão nascer, porque o elenco ainda vai ganhar importar e exportar — entraria
// sem trava e sem nada acusar, que é o modo de falha desta família inteira.
//
// O critério é mecânico e não uma enumeração: **todo método exportado que
// recebe um `app.Caller` é um gesto autorizado**, e o caso o exercita com alguém
// que não é dono da campanha. Um método que não receba `app.Caller` aparece no
// relatório do denominador, para a decisão de deixá-lo de fora ser DITA e não
// esquecida — é o caso do `Cast`, que é leitura e cuja porta é gateada pela
// rota que a desenha.
func TestEveryCastGestureGoesThroughTheCampaignLock(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t.com")
	intruder := seedUser(t, s, "intruso@t.com")
	foreign := seedCampaign(t, s, owner)
	commands, reads := s.campaignCommands(), s.campaignReads()

	// Um NPC REAL na campanha alheia: sem ele, um gesto poderia recusar por
	// "não existe" e o caso leria isso como se fosse a trava. Ele nasce num
	// comando, como nasce pela Mesa: fora de um, gravar é erro.
	var npcID int64
	err := s.gestureTx.Do(context.Background(), "semear o npc", func(ctx context.Context) (err error) {
		npcID, err = commands.SaveNPC(ctx, app.Caller{ID: owner}, foreign, "Ogro do dono", aBookBlock(t))
		return err
	})
	if err != nil {
		t.Fatalf("semear o npc da campanha alheia: %v", err)
	}

	gestures := map[string]func() error{
		"SaveNPC": func() error {
			_, e := commands.SaveNPC(context.Background(), app.Caller{ID: intruder}, foreign,
				"Intruso", aBookBlock(t))
			return e
		},
		"RewriteNPC": func() error {
			return commands.RewriteNPC(context.Background(), app.Caller{ID: intruder}, foreign, npcID,
				"Renomeado pelo intruso", aBookBlock(t))
		},
		"EraseNPC": func() error {
			_, e := commands.EraseNPC(context.Background(), app.Caller{ID: intruder}, foreign, npcID)
			return e
		},
		"NPCBlock": func() error {
			_, _, e := reads.NPCBlock(context.Background(), app.Caller{ID: intruder}, foreign, npcID)
			return e
		},
		"CloneNPC": func() error {
			_, e := commands.CloneNPC(context.Background(), app.Caller{ID: intruder}, foreign, npcID, "Cópia")
			return e
		},
	}

	authorized, noCaller := gesturesTakingACaller(t)
	for _, name := range authorized {
		exercises, hasCase := gestures[name]
		if !hasCase {
			t.Errorf("o gesto %q do elenco recebe um `app.Caller` e este caso não o "+
				"exercita.\nTodo gesto autorizado tem de ser recusado para quem não é dono "+
				"da campanha — acrescente a linha no mapa acima.", name)
			continue
		}
		if err := exercises(); !errors.Is(err, app.ErrForbidden) {
			t.Errorf("o gesto %q aceitou um intruso: devolveu %v, e a trava devolve "+
				"`app.ErrForbidden`", name, err)
		}
	}

	// O DENOMINADOR, e ele tem duas metades. A primeira: um elenco que perdesse
	// os métodos daria zero gestos e o laço acima passaria sobre nada.
	if len(authorized) < 5 {
		t.Fatalf("a reflexão achou só %d gestos autorizados no elenco — "+
			"ou eles sumiram, ou o critério do `app.Caller` deixou de casar", len(authorized))
	}
	// A segunda: o que ficou de FORA aparece, para a decisão ser dita.
	t.Logf("gestos autorizados: %v | sem `app.Caller` (leitura): %v", authorized, noCaller)
	if len(noCaller) != 1 || noCaller[0] != "Cast" {
		t.Errorf("o elenco tem %v sem `app.Caller`, e só a leitura `Cast` devia estar aí.\n"+
			"Um gesto que ESCREVE sem receber quem pede não tem como ser recusado.", noCaller)
	}
}

// aBookBlock é o bloco do Ogro, copiado do verbete como a cena faz.
//
// Escrever um bloco à mão aqui faria o caso reprovar na VALIDAÇÃO e não na
// trava — foi o que aconteceu na primeira corrida, e a mensagem dizia "o tipo
// não é um dos tipos de criatura do livro".
func aBookBlock(t *testing.T) creature.Block {
	t.Helper()
	v := book.EntryByID("ogro")
	if v == nil {
		t.Fatal("o ogro saiu do bestiário — o caso precisa de um verbete de verdade")
	}
	return master.CopyOfEntry(*v)
}

// gesturesTakingACaller separa os métodos do ELENCO — os comandos e as leituras da campanha que falam de NPC —
// pelos que recebem `app.Caller`, que é a marca de "este gesto é autorizado".
func gesturesTakingACaller(t *testing.T) (withCaller, noCaller []string) {
	t.Helper()
	oCaller := reflect.TypeOf(app.Caller{})
	var methods []reflect.Method
	for _, kind := range []reflect.Type{reflect.TypeOf(campaign.Commands{}), reflect.TypeOf(campaign.Reads{})} {
		for i := 0; i < kind.NumMethod(); i++ {
			if m := kind.Method(i); strings.Contains(m.Name, "NPC") || m.Name == "Cast" {
				methods = append(methods, m)
			}
		}
	}
	for _, m := range methods {
		asks := false
		for a := 1; a < m.Type.NumIn(); a++ {
			if m.Type.In(a) == oCaller {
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
