package api

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"t20engine/app"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// OS EFEITOS ATIVOS MUDAM COM FATO. O efeito aplicado de novo reescreve o mesmo id; a magia conjurada abre com os
// aprimoramentos e as cargas, e gastar uma é outro fato; a montaria chamada aponta para o efeito que a mantém, e
// encerrá-lo desmonta; a duração que acaba leva o efeito com as linhas dele; a porção do dia não se toma duas
// vezes. A linha do tempo refaz as tabelas da ficha.
func TestTheActiveEffectsChangeWithAFactAndTheEndedPresenceDismounts(t *testing.T) {
	f := newSceneFixture(t)
	// A MONTARIA CHAMADA é o cavalo da Autoridade Feudal, que vem com o efeito que a chama (p54).
	f.charID = seedCharacterAtLevel(t, f.s, f.player, "Cavaleiro", "Cavaleiro", 6, 0, 0)
	seedPowerChoices(t, f.s, f.charID, `["`+feudalAuthorityCall+`"]`, `{"`+feudalAuthorityCall+`":["cavalo"]}`)
	inGesture := playerGestureOf(t, f)
	fury := sheet.EffectLine{Source: "power", CatalogID: feudalAuthorityCall, Scope: "scene", Modifiers: "[]"}
	var presence, again sqlcgen.ListActiveEffectsByCharacterRow
	inGesture("chamar a montaria", appliesEffect(f.s, f.charID, fury, &presence))
	fury.Modifiers = `[{"target":{"k":"defense"},"amount":2,"bonusType":"untyped"}]`
	inGesture("chamar de novo", appliesEffect(f.s, f.charID, fury, &again))
	if again.ID != presence.ID || again.Createdat != presence.Createdat {
		t.Fatalf("aplicar de novo abriu outra linha: %+v e %+v", presence, again)
	}
	inGesture("conjurar a lança", sheetDecided(f.s, f.charID, func(d *sheet.Decision, _ *sheet.CharacterDTO) error {
		_, err := d.ApplySpellEffect("lanca-ignea-de-aleph", sheet.SpellEffectWrite{Scope: "sustained", Cast: true, Charges: 3})
		return err
	}))
	inGesture("gastar um dardo", sheetDecided(f.s, f.charID, func(d *sheet.Decision, dto *sheet.CharacterDTO) error {
		at := slices.IndexFunc(dto.ActiveEffects, func(e sheet.EffectDTO) bool { return e.CatalogID == "lanca-ignea-de-aleph" })
		if at < 0 {
			return fmt.Errorf("a lança conjurada não está na ficha: %+v", dto.ActiveEffects)
		}
		return d.SetEffectCharges(dto.ActiveEffects[at].ID, 2)
	}))
	if err := f.s.characterCommands().Mount(t.Context(), app.Caller{ID: f.player}, f.charID, feudalAuthorityCall+":cavalo"); err != nil {
		t.Fatalf("montar o cavalo chamado: %v", err)
	}
	if mounts, err := f.s.fixtureWrites().GetCharacterMount(t.Context(), f.charID); err != nil || len(mounts) != 1 {
		t.Fatalf("montar o cavalo chamado deixou a montaria %v (%v)", mounts, err)
	}
	inGesture("encerrar a montaria", sheetDecided(f.s, f.charID, effectsEnded(presence.ID)))
	if mounts, err := f.s.fixtureWrites().GetCharacterMount(t.Context(), f.charID); err != nil || len(mounts) != 0 {
		t.Fatalf("encerrar o efeito da montaria deixou o personagem montado em %v (%v)", mounts, err)
	}
	inGesture("a sustentação acaba", sheetDecided(f.s, f.charID, func(d *sheet.Decision, _ *sheet.CharacterDTO) error {
		return d.ExpireEffects("sustained")
	}))
	potion := sheet.EffectLine{Source: "consumable", CatalogID: "pocao", Scope: "day", Modifiers: "[]"}
	inGesture("tomar a porção", sheetDecided(f.s, f.charID, func(d *sheet.Decision, _ *sheet.CharacterDTO) error {
		return d.ApplyEffect(potion)
	}))

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "power-choices-set", "level-choices-placed",
		"effect-applied", "effect-applied", "effect-applied", "effect-charges-set",
		"mounted", "dismounted", "effects-ended", "effects-expired", "effect-applied"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}

// O EFEITO DE OUTRA FICHA NÃO SE MEXE POR ESTA. A mudança de linha apaga e grava pela chave do efeito, e o fato
// sairia na linha do tempo da ficha errada: encerrar ou gastar a carga do efeito de outra ficha é recusado, com o
// id. E o efeito que já saiu não sai de novo: encerrá-lo outra vez é recusado, e não deixa fato.
func TestTheEffectDecidersRefuseAnotherSheetsEffectAndTheGoneOne(t *testing.T) {
	f := newSceneFixture(t)
	other := seedCharacter(t, f.s, f.player, "Outro")
	gesture := func(what string, work func(context.Context) error) error {
		return f.s.gestureTx.Do(journal.WithActor(t.Context(), f.player), what, work)
	}
	line := sheet.EffectLine{Source: "power", CatalogID: "class.x.fervor", Scope: "scene", Modifiers: "[]"}
	var foreign, own sqlcgen.ListActiveEffectsByCharacterRow
	if err := gesture("efeito da outra ficha", appliesEffect(f.s, other, line, &foreign)); err != nil {
		t.Fatal(err)
	}
	if err := gesture("efeito desta ficha", appliesEffect(f.s, f.charID, line, &own)); err != nil {
		t.Fatal(err)
	}

	for what, decide := range map[string]func(*sheet.Decision, *sheet.CharacterDTO) error{
		"encerrar":       effectsEnded(foreign.ID),
		"gastar a carga": func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.SetEffectCharges(foreign.ID, 1) },
	} {
		if err := gesture(what, sheetDecided(f.s, f.charID, decide)); err == nil || !strings.Contains(err.Error(), strconv.FormatInt(foreign.ID, 10)) {
			t.Errorf("%s o efeito %d da outra ficha por esta deu %v; devia recusar com o id", what, foreign.ID, err)
		}
	}
	endsOwn := sheetDecided(f.s, f.charID, effectsEnded(own.ID))
	if err := gesture("encerrar o desta ficha", endsOwn); err != nil {
		t.Fatal(err)
	}
	if err := gesture("encerrar de novo", endsOwn); err == nil {
		t.Error("encerrar o efeito que já saiu passou; devia recusar")
	}

	if left, err := f.s.fixtureWrites().ListActiveEffectsByCharacter(t.Context(), other); err != nil || len(left) != 1 {
		t.Fatalf("o efeito da outra ficha devia ficar: %v (%v)", left, err)
	}
	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	if want := []string{"character-genesis", "effect-applied", "effects-ended"}; !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem %v, want %v", kinds, want)
	}
}

// effectsEnded é a decisão de encerrar os efeitos `ids` da ficha.
func effectsEnded(ids ...int64) func(*sheet.Decision, *sheet.CharacterDTO) error {
	return func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.EndEffects(ids...) }
}

// appliesEffect é o gesto que põe o efeito na ficha pela decisão dela, e guarda em `row` a linha como ficou.
func appliesEffect(
	s *Server, characterID int64, line sheet.EffectLine, row *sqlcgen.ListActiveEffectsByCharacterRow,
) func(context.Context) error {
	apply := sheetDecided(s, characterID, func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.ApplyEffect(line) })
	return func(ctx context.Context) error {
		if err := apply(ctx); err != nil {
			return err
		}
		effects, err := s.gestureTx.Queries(ctx).ListActiveEffectsByCharacter(ctx, characterID)
		if err != nil {
			return err
		}
		at := slices.IndexFunc(effects, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool {
			return e.Catalogid == line.CatalogID && e.Scope == line.Scope
		})
		if at < 0 {
			return fmt.Errorf("o efeito %s não ficou na ficha %d", line.CatalogID, characterID)
		}
		*row = effects[at]
		return nil
	}
}
