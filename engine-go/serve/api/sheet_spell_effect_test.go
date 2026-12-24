package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"t20engine/app"
	"t20engine/app/character"
	"t20engine/domain/sheet"
	"t20engine/infra/journal"
)

// O EFEITO DA MAGIA NA FICHA (ver GLOSSARY, **efeito da magia**): uma linha por magia, a duração que a conjuração
// deu, e a manutenção só de quem conjurou. A escrita em si é provada no `app/character`; aqui ficam os gestos.

// spellRowsOf são as linhas em vigor da magia na ficha, pela duração gravada.
func spellRowsOf(t *testing.T, s *Server, characterID int64, spellID string) []string {
	t.Helper()
	rows, err := s.fixtureWrites().ListActiveEffectsByCharacter(context.Background(), characterID)
	if err != nil {
		t.Fatalf("listar efeitos da ficha %d: %v", characterID, err)
	}
	var scopes []string
	for _, r := range rows {
		if r.Catalogid == spellID {
			scopes = append(scopes, r.Scope)
		}
	}
	return scopes
}

// spellRowIs confere que o id que o Aplicar devolveu é o da linha gravada da magia (ADR 0016): a reescrita devolve
// o da linha que já existia, e a nova, o que a gravação cunhou, e não o id da decisão.
func spellRowIs(t *testing.T, s *Server, characterID int64, spellID string, effectID int64) {
	t.Helper()
	rows, err := s.fixtureWrites().ListActiveEffectsByCharacter(context.Background(), characterID)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Catalogid == spellID && row.ID == effectID {
			return
		}
	}
	t.Errorf("aplicar %q devolveu o id %d, que não é o de nenhuma linha gravada da magia", spellID, effectID)
}

// O APRIMORAMENTO QUE MUDA A DURAÇÃO chega à linha do Aplicar: a Velocidade conjurada de cena e aplicada de cena
// fica de cena, sem manutenção; a Camuflagem Ilusória aplicada antes e conjurada sustentada fica UMA linha, e
// sustentada.
func TestTheAugmentedDurationReachesTheAppliedSpell(t *testing.T) {
	s := newCastServer(t)
	owner := seedUser(t, s, "duracao@t20.local")
	arcanist := seedCaster(t, s, owner, "Arcanista", 9, 40, "velocidade")
	learnPrepared(t, s, arcanist, "camuflagem-ilusoria")
	commands, caller := s.characterCommands(), app.Caller{ID: owner}
	ctx := journal.WithActor(context.Background(), owner)

	// O aprimoramento 0 da Velocidade muda a duração para cena.
	if err := castSpell(t, s, owner, arcanist, "velocidade", `{"augments":[{"augmentIndex":0,"stacks":1}]}`); err != nil {
		t.Fatalf("conjurar a Velocidade de cena: %v", err)
	}
	haste, err := commands.ApplySpellBuff(ctx, caller, arcanist, "velocidade", "cena")
	if err != nil {
		t.Fatalf("aplicar a Velocidade de cena: %v", err)
	}
	spellRowIs(t, s, arcanist, "velocidade", haste)
	if got := spellRowsOf(t, s, arcanist, "velocidade"); len(got) != 1 || got[0] != "scene" {
		t.Errorf("a Velocidade de cena ficou nas linhas %v; want uma, de cena", got)
	}
	if upkeep := sustainedBy(t, s, arcanist); len(upkeep) != 0 {
		t.Errorf("a Velocidade de cena cobra manutenção: %v", upkeep)
	}

	camouflage, err := commands.ApplySpellBuff(ctx, caller, arcanist, "camuflagem-ilusoria", "")
	if err != nil {
		t.Fatalf("aplicar a Camuflagem Ilusória: %v", err)
	}
	spellRowIs(t, s, arcanist, "camuflagem-ilusoria", camouflage)
	// O aprimoramento 0 da Camuflagem Ilusória muda a duração para sustentada.
	if err := castSpell(t, s, owner, arcanist, "camuflagem-ilusoria", `{"augments":[{"augmentIndex":0,"stacks":1}]}`); err != nil {
		t.Fatalf("conjurar a Camuflagem Ilusória sustentada: %v", err)
	}
	if got := spellRowsOf(t, s, arcanist, "camuflagem-ilusoria"); len(got) != 1 || got[0] != "sustained" {
		t.Errorf("a Camuflagem Ilusória ficou nas linhas %v; want uma, sustentada", got)
	}

	t.Run("a duração que a magia não tem é recusada", func(t *testing.T) {
		_, err := commands.ApplySpellBuff(ctx, caller, arcanist, "velocidade", "dia")
		if err == nil || !strings.Contains(err.Error(), "Velocidade") {
			t.Errorf("aplicar a Velocidade de um dia devolveu %v; want a recusa nomeando a magia", err)
		}
	})
}

// QUEM RECEBE NÃO SUSTENTA: o aliado que aplica a Velocidade na própria ficha não paga a manutenção, que é de quem
// conjurou, nem fica impedido de receber a Oração de outro conjurador (decisão do dono).
func TestTheAllyWhoReceivesASustainedSpellDoesNotSustainIt(t *testing.T) {
	f, ally := fighterFixture(t)
	for _, path := range []string{"aplica/velocidade", "aplica/oracao"} {
		if rec := effect(t, f, ally, path); rec.Code != http.StatusOK || sceneRefusal(rec.Body) != "" {
			t.Fatalf("o aliado aplicar %s respondeu %d: %s", path, rec.Code, sceneRefusal(rec.Body))
		}
	}
	if upkeep := sustainedBy(t, f.s, ally); len(upkeep) != 0 {
		t.Errorf("o aliado paga a manutenção de %v; quem paga é quem conjurou", upkeep)
	}
}

// sustainedBy são os efeitos que a manutenção do turno cobraria desta ficha.
func sustainedBy(t *testing.T, s *Server, characterID int64) []sheet.EffectDTO {
	t.Helper()
	dto, err := character.LoadRebuiltSheet(t.Context(), s.gestureTx.Queries(t.Context()), s.catalogs, characterID)
	if err != nil {
		t.Fatalf("ler a ficha %d: %v", characterID, err)
	}
	return sheet.SustainedBy(dto)
}

// O APLICAR OFERECE AS DURAÇÕES DA MAGIA: a do verbete e a que o aprimoramento dá. A esfera do Campo de Força não
// é duração do bônus, porque ela não dá os PV temporários (p183).
func TestTheApplyOffersTheDurationsTheAugmentGives(t *testing.T) {
	f, id := fighterFixture(t)
	// O diálogo do Aplicar mora fora da seção da aba, então a página inteira é o recorte.
	page := effectScreen(t, f, id)
	for _, want := range []string{
		`aria-label="Aplicar magia: Velocidade"`,
		`aria-label="Aplicar magia: Velocidade · cena"`,
		`/efeitos/aplica/velocidade?tab=conditionals&amp;duracao=cena`,
		`aria-label="Aplicar magia: Camuflagem Ilusória · sustentada"`,
		`aria-label="Aplicar magia: Oração · cena"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("o Aplicar magia não oferece %s", want)
		}
	}
	if strings.Contains(page, `Aplicar magia: Campo de Força · sustentada`) {
		t.Error("o Aplicar oferece o Campo de Força sustentado, e a esfera não dá os PV temporários")
	}
}
