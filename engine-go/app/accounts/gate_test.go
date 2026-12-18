package accounts

import (
	"testing"
	"time"

	"t20engine/infra/config"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// DUAS GARANTIAS DA SESSÃO, e as duas vieram do `serve/api` junto com a regra
// (ALE-349). Nenhuma das duas precisa de banco: assinar e conferir só usam a
// configuração.

// sessionReads monta as leituras das contas SEM banco. Assinar e conferir não
// tocam em `queries` nem em `db`, e é por isso que este caso não paga uma
// migração.
func sessionReads(secret string) Reads {
	return NewReads(journal.GestureTx{}, config.Config{
		JWTSecret: secret, JWTExpiresIn: "7d", CookieName: "t20_session",
	})
}

// A ida e volta — assinar e conferir o próprio token — é exercitada por TODA
// chamada autenticada da suíte, centenas de vezes por corrida, e por isso não
// tem caso próprio. O que nenhum caminho feliz cobre é a RECUSA de um token
// assinado com outro segredo.
func TestASessionSignedWithAnotherSecretIsRefused(t *testing.T) {
	tok, err := sessionReads("real").SignSession(sqlcgen.User{ID: 1, Email: "x@y.com"})
	if err != nil {
		t.Fatalf("assinar a sessão: %v", err)
	}
	if _, err := sessionReads("forjado").UserOfSession(tok); err == nil {
		t.Fatal("uma sessão assinada com outro segredo foi aceita")
	}
}

// O `parseExpiry` é parser escrito à mão, com dois recuos para o padrão — vazio
// e número inválido. Um `JWT_EXPIRES_IN` malformado caindo em silêncio para sete
// dias é o tipo de coisa que ninguém descobre olhando.
func TestParseExpiry(t *testing.T) {
	cases := map[string]time.Duration{
		"7d":  7 * 24 * time.Hour,
		"12h": 12 * time.Hour,
		"30m": 30 * time.Minute,
		"":    sessionTTL,
		"abc": sessionTTL,
	}
	for entry, want := range cases {
		if came := parseExpiry(entry); came != want {
			t.Errorf("parseExpiry(%q) = %v, esperado %v", entry, came, want)
		}
	}
}
