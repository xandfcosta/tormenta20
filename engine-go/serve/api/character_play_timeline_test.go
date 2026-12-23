package api

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// OS SITUACIONAIS, OS USOS E AS POSTURAS MUDAM COM FATO, e só o que muda vira fato. Ligar o que já está ligado
// não aconteceu; a duração que acaba desliga só o que estava ligado; o uso leva a conta como ficou, e o fim da
// duração a zera; a postura em pé leva o situacional dela, e o descanso derruba as duas. A linha do tempo refaz as
// tabelas da ficha.
func TestTheConditionalsUsesAndStancesChangeWithAFact(t *testing.T) {
	f := newSceneFixture(t)
	inGesture := playerGestureOf(t, f)
	id := f.charID
	decided := func(decide func(*sheet.Decision) error) func(context.Context) error {
		return sheetDecided(f.s, id, func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return decide(d) })
	}
	ritualOn := decided(func(d *sheet.Decision) error { return d.TurnConditionalOn("ritual") })
	inGesture("ligar o ritual", ritualOn)
	inGesture("ligar de novo", ritualOn)
	powerAttack := engine.FlagGroupID("ataque-poderoso")
	inGesture("ligar o ataque poderoso", decided(func(d *sheet.Decision) error { return d.TurnConditionalOn(powerAttack) }))
	inGesture("conjurar gasta o ritual", decided(func(d *sheet.Decision) error { return d.TurnConditionalOff("ritual") }))
	inGesture("a vez acaba", sheetDecided(f.s, id, func(d *sheet.Decision, _ *sheet.CharacterDTO) error {
		return d.ExpireConditionals(f.s.catalogs, engine.SwitchEndsTurn)
	}))
	powerUsed := sheetDecided(f.s, id, func(d *sheet.Decision, _ *sheet.CharacterDTO) error {
		return d.UsePower("class.barbaro.furia", "scene")
	})
	inGesture("usar o poder", powerUsed)
	inGesture("usar de novo", powerUsed)
	uses, err := f.s.fixtureWrites().ListCharacterPowerUses(t.Context(), id)
	if err != nil || len(uses) != 1 || uses[0].Used != 2 {
		t.Fatalf("dois usos de cena deviam contar 2: %+v (%v)", uses, err)
	}
	stanceEntered := func(powerID string, steps int) func(context.Context) error {
		return sheetDecided(f.s, id, func(d *sheet.Decision, dto *sheet.CharacterDTO) error {
			return d.EnterStance(dto, powerID, steps, 0)
		})
	}
	inGesture("entrar na fúria", stanceEntered("class.barbaro.furia", 1))
	inGesture("entrar na guarda", stanceEntered("guarda", 0))
	guardLeft := decided(func(d *sheet.Decision) error { return d.LeaveStance("guarda") })
	inGesture("sair da guarda", guardLeft)
	inGesture("sair de novo", guardLeft)
	inGesture("a cena acaba", sheetDecided(f.s, id, func(d *sheet.Decision, _ *sheet.CharacterDTO) error {
		if err := d.DropStances(); err != nil {
			return err
		}
		return d.ResetPowerUses("scene")
	}))
	if on, err := f.s.fixtureWrites().ListCharacterConditionals(t.Context(), id); err != nil || len(on) != 0 {
		t.Fatalf("o fim da cena devia deixar todos os situacionais desligados: %v (%v)", on, err)
	}

	var payload string
	if err := f.s.pools.Writes.QueryRow(`SELECT payload FROM facts WHERE characterId = ? AND kind = 'conditionals-expired'`,
		id).Scan(&payload); err != nil {
		t.Fatalf("ler o fato do fim da vez: %v", err)
	}
	var expired sheet.ConditionalsExpired
	if err := json.Unmarshal([]byte(payload), &expired); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(expired.Conditionals, []string{powerAttack}) {
		t.Fatalf("o fim da vez devia expirar só o que estava ligado: %v", expired.Conditionals)
	}

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "conditional-turned-on", "conditional-turned-on", "conditional-turned-off",
		"conditionals-expired", "power-used", "power-used", "stance-entered", "stance-entered", "stance-left",
		"stances-dropped", "power-uses-reset"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}
