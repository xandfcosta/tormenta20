package api

import (
	"slices"
	"testing"

	"t20engine/infra/events"
)

// A MESA AO VIVO PRECISA SABER QUE A FICHA MUDOU.
//
// O mestre aplica "Caído" num PC pela ficha do combatente, e o motor deriva Defesa e perícias da condição: sem o
// aviso, os dois veem números diferentes do mesmo personagem, sem nada na tela dizendo que discordam. O fluxo da Mesa
// assina as fichas que desenha, e por isso o que se prende é QUEM o aviso alcança: quem olha a ficha que mudou, e
// ninguém mais — uma ficha salva não manda a casa inteira reler.
func TestTheSheetThatChangedReachesOnlyWhoWatchesIt(t *testing.T) {
	s := newTestServer(t)
	hero, other := twoHeroes(t, s)
	watchesHero, stopHero := s.bus.Subscribe(events.OfCharacter(hero))
	defer stopHero()
	watchesOther, stopOther := s.bus.Subscribe(events.OfCharacter(other))
	defer stopOther()

	s.sheetRules().characterChanged(t.Context(), hero)

	if got := published(watchesHero); !slices.Contains(got, events.Event(events.CharacterChanged{CharacterID: hero})) {
		t.Errorf("quem olha a ficha que mudou recebeu %v, e devia receber o aviso dela", got)
	}
	if got := published(watchesOther); len(got) != 0 {
		t.Errorf("quem olha a outra ficha recebeu %v, e nada nela mudou", got)
	}
}

// published são os avisos que chegaram a quem assinou, sem esperar por outros: quem publica o faz antes de responder.
func published(subscription events.Subscription) []events.Event {
	var received []events.Event
	for {
		select {
		case ev := <-subscription.C:
			received = append(received, ev)
		default:
			return received
		}
	}
}

// twoHeroes semeia dois personagens: o que muda e um outro, que não pode receber o aviso dele.
func twoHeroes(t *testing.T, s *Server) (int64, int64) {
	t.Helper()
	owner := seedUser(t, s, "jogador@t.com")
	return seedCharacterAtLevel(t, s, owner, "Heroi", "Guerreiro", 1, 12, 10),
		seedCharacterAtLevel(t, s, owner, "Outro", "Guerreiro", 1, 12, 10)
}
