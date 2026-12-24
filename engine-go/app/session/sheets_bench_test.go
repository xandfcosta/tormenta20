package session

import (
	"context"
	"slices"
	"sync"
	"testing"

	"t20engine/app/character"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// kaelID é a ficha do Kael, o único personagem da bancada.
const kaelID = 1

var primedCatalogs = sync.OnceValues(engine.PrimeEngineCatalogs)

func benchCatalogs() *engine.Catalogs {
	catalogs, err := primedCatalogs()
	if err != nil {
		panic(err)
	}
	return catalogs
}

// storeOverSheets é o store da mesa sobre as fichas do banco da bancada, sem ninguém olhando nenhuma.
func storeOverSheets(snapshots SessionSnapshots, gestureTx journal.GestureTx, newID func() string) *Store {
	return NewStore(snapshots, gestureTx, newID, benchCatalogs, func(context.Context, int64) {}, &events.Bus{})
}

func alwaysID(id string) func() string { return func() string { return id } }

// kaelInTheCast faz nascer o Kael, o personagem 1 da fila, e o põe no elenco da campanha da sessão: na mesa de verdade
// só entra na fila quem é do elenco, e é por ele que a sessão acha as mesas do personagem.
func kaelInTheCast(t *testing.T, gestureTx journal.GestureTx, queries *sqlcgen.Queries, ownerID, sessionID int64) {
	t.Helper()
	session, err := queries.GetSession(t.Context(), sessionID)
	if err != nil {
		t.Fatalf("ler a sessão %d: %v", sessionID, err)
	}
	kael, err := character.NewBirths(gestureTx, benchCatalogs()).Create(t.Context(), ownerID, "Kael", sheet.CreateBody{
		Name: "Kael", Races: []string{"humano"}, Origin: "batedor", Size: "Médio", Displacement: 9, Dexterity: 1,
		Classes: []sheet.ClassEntry{{ClassName: "Arcanista", Level: 5}},
	}, 5, nil, nil)
	if err != nil {
		t.Fatalf("fazer nascer o Kael: %v", err)
	}
	if kael != kaelID {
		t.Fatalf("o Kael é o personagem %d da fila, e nasceu %d", kaelID, kael)
	}
	if _, err := queries.CreateMember(t.Context(), sqlcgen.CreateMemberParams{
		Campaignid: session.Campaignid, Characterid: kael, Addedat: dbvalue.NowISO(),
	}); err != nil {
		t.Fatalf("pôr o Kael no elenco: %v", err)
	}
}

// onKael grava na ficha do Kael o que `decide` decidir, pelo caminho de todo comando: decide fora, e grava na
// transação.
func onKael(t *testing.T, gestureTx journal.GestureTx, decide func(*sheet.Decision) error) {
	t.Helper()
	opened, _, err := character.DecideOnSheet(t.Context(), gestureTx.Queries(t.Context()), benchCatalogs(), kaelID)
	if err != nil {
		t.Fatalf("abrir a ficha do Kael: %v", err)
	}
	if err := decide(opened.Decision); err != nil {
		t.Fatalf("montar a ficha do Kael: %v", err)
	}
	if err := gestureTx.Do(t.Context(), "montar a ficha do Kael", func(ctx context.Context) error {
		return character.RecordDecision(ctx, gestureTx.Queries(ctx), opened)
	}); err != nil {
		t.Fatalf("gravar a ficha do Kael: %v", err)
	}
}

// kaelSustainsHaste deixa o Kael sustentando a Velocidade, que a manutenção da vez dele cobra.
func kaelSustainsHaste(t *testing.T, gestureTx journal.GestureTx) {
	t.Helper()
	onKael(t, gestureTx, func(d *sheet.Decision) error {
		_, err := d.ApplySpellEffect("velocidade", sheet.SpellEffectWrite{Scope: "sustained", Cast: true})
		return err
	})
}

// kaelIsDying deixa a ficha do Kael com tudo o que o giro da vez lê: ele caiu a 0 PV e sangra, sustentava uma magia
// e tem os Reflexos de Combate.
func kaelIsDying(t *testing.T, gestureTx journal.GestureTx) {
	t.Helper()
	kaelSustainsHaste(t, gestureTx)
	onKael(t, gestureTx, func(d *sheet.Decision) error {
		powers := `["reflexos-de-combate"]`
		if err := d.WriteChoices(sheet.ChoiceWrite{ClassPowers: &powers}); err != nil {
			return err
		}
		dto, err := d.Sheet()
		if err != nil {
			return err
		}
		_, err = d.ShiftVitals(&dto, live.PtrInt64(-dto.HpCurrent), nil, 0)
		return err
	})
}

// kaelHasAShieldForOneTurn põe na ficha do Kael um efeito de "1 turno", o que a vez que acaba derruba.
func kaelHasAShieldForOneTurn(t *testing.T, gestureTx journal.GestureTx) {
	t.Helper()
	onKael(t, gestureTx, func(d *sheet.Decision) error {
		_, err := d.ApplySpellEffect("escudo-da-fe", sheet.SpellEffectWrite{Scope: engine.TurnScope()})
		return err
	})
}

// kaelNow é a ficha do Kael como está gravada.
func kaelNow(t *testing.T, gestureTx journal.GestureTx) sheet.CharacterDTO {
	t.Helper()
	dto, err := character.LoadRebuiltSheet(t.Context(), gestureTx.Queries(t.Context()), benchCatalogs(), kaelID)
	if err != nil {
		t.Fatalf("ler a ficha do Kael: %v", err)
	}
	return dto
}

// A VEZ NÃO PASSA QUANDO A FICHA NÃO PODE SER GRAVADA.
//
// O giro já engoliu esse erro: expirava o que pudesse, passava a vez e gravava a fila, e a mesa avançava com o efeito
// ainda ligado na ficha de alguém, sem ninguém saber. O banco é de verdade, e quem recusa é ele.
func TestTheTurnDoesNotPassWhenTheSheetWriteIsRefused(t *testing.T) {
	store, database, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)
	gestureTx := journal.NewGestureTx(database)
	kaelHasAShieldForOneTurn(t, gestureTx)
	before := stateNow(t, ctx, store, sessionID)

	if _, err := database.Writes.Exec(`CREATE TRIGGER disk_is_full BEFORE INSERT ON facts
		WHEN NEW.characterId IS NOT NULL BEGIN SELECT RAISE(ABORT, 'o disco encheu'); END`); err != nil {
		t.Fatalf("fazer o banco recusar a ficha: %v", err)
	}
	if _, err := store.NextTurn(ctx, sessionID); err == nil {
		t.Fatal("a ficha recusou a escrita e a vez passou mesmo assim")
	}
	after := stateNow(t, ctx, store, sessionID)
	if after.TurnIndex != before.TurnIndex || after.Round != before.Round {
		t.Errorf("a vez foi de %d/%d para %d/%d sobre uma gravação que falhou",
			before.Round, before.TurnIndex, after.Round, after.TurnIndex)
	}
	if len(kaelNow(t, gestureTx).ActiveEffects) != 1 {
		t.Error("o efeito caiu da ficha de uma vez que não passou")
	}

	// O CONTROLE: com o banco aceitando, a mesma vez passa e o efeito cai.
	if _, err := database.Writes.Exec(`DROP TRIGGER disk_is_full`); err != nil {
		t.Fatalf("esvaziar o disco: %v", err)
	}
	passed, err := store.NextTurn(ctx, sessionID)
	if err != nil {
		t.Fatalf("o controle falhou: %v", err)
	}
	if passed.TurnIndex == before.TurnIndex {
		t.Error("o controle falhou: a vez não andou")
	}
	if effects := kaelNow(t, gestureTx).ActiveEffects; len(effects) != 0 {
		t.Errorf("o controle falhou: o efeito de uma vez ficou na ficha: %+v", effects)
	}
}

// A MESA LEVA À FICHA O QUE A VEZ COBRA: quem entra na vez sustentando paga o PM na própria ficha, e o extrato diz o
// nome da magia.
func TestTheUpkeepOfTheTurnLeavesTheSheet(t *testing.T) {
	store, database, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)
	gestureTx := journal.NewGestureTx(database)
	kaelSustainsHaste(t, gestureTx)
	before := kaelNow(t, gestureTx).MpCurrent

	after, err := store.NextTurn(ctx, sessionID)
	if err != nil {
		t.Fatalf("passar a vez ao Kael: %v", err)
	}
	upkeep := after.Scene.Upkeep
	if upkeep == nil || len(upkeep.Paid) != 1 || upkeep.Paid[0] != "Velocidade" {
		t.Errorf("o extrato da manutenção é %+v, e devia dizer que pagou a Velocidade", upkeep)
	}
	if now := kaelNow(t, gestureTx).MpCurrent; now != before-1 {
		t.Errorf("a ficha foi de %d para %d PM; a manutenção de uma sustentada é 1", before, now)
	}
}

// O SANGRANDO QUE O MESTRE MARCOU ATRAVESSA O GASTO DE MANA, e a cura o tira (p236).
func TestSpendingManaKeepsTheBleedingAndHealingStopsIt(t *testing.T) {
	_, database, _, _, _ := journaledStore(t)
	gestureTx := journal.NewGestureTx(database)
	shifts := func(hp, mp *int64) {
		t.Helper()
		onKael(t, gestureTx, func(d *sheet.Decision) error {
			dto, err := d.Sheet()
			if err != nil {
				return err
			}
			_, err = d.ShiftVitals(&dto, hp, mp, 0)
			return err
		})
	}
	shifts(live.PtrInt64(-3), nil)
	onKael(t, gestureTx, func(d *sheet.Decision) error {
		return d.ChangeConditions([]string{engine.ConditionBleeding}, nil)
	})

	shifts(nil, live.PtrInt64(-1))
	if now := kaelNow(t, gestureTx).ActiveConditions; !slices.Contains(now, engine.ConditionBleeding) {
		t.Errorf("gastar 1 PM tirou o Sangrando que o mestre marcou: %v", now)
	}
	shifts(live.PtrInt64(1), nil)
	if now := kaelNow(t, gestureTx).ActiveConditions; slices.Contains(now, engine.ConditionBleeding) {
		t.Errorf("curar 1 PV deixou o Sangrando: %v", now)
	}
}
