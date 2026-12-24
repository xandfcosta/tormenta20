package api

import (
	"context"
	"encoding/json"
	"t20engine/app/character"
	"testing"
)

// O GESTO DECIDE SOBRE A FICHA QUE A TELA DESENHA: a ficha montada da linha do tempo (`character.LoadRebuiltSheet`) é a mesma
// que a montada das tabelas (`character.LoadSheet`), em toda ficha da semente.
//
// Roda sobre a semente pela razão do `TestTheBatchPoolsMatchTheOneByOnePools`: quem separa os dois produtores é
// o DADO — o item encantado com escolha, a dose, o efeito com carga, a forma selvagem, o multiclasse —, e o
// elenco da semente já tem esses casos.
func TestTheRebuiltSheetIsTheSheetTheScreenDraws(t *testing.T) {
	s := newTestServer(t)
	applySeedFile(t, s)
	ctx := context.Background()

	compared := 0
	for _, c := range allCharacters(t, s) {
		fromTables, err := character.LoadSheet(ctx, s.fixtureWrites(), s.catalogs, c)
		if err != nil {
			t.Fatalf("carregar %q das tabelas: %v", c.Name, err)
		}
		rebuilt, err := character.LoadRebuiltSheet(ctx, s.fixtureWrites(), s.catalogs, c.ID)
		if err != nil {
			t.Fatalf("carregar %q da linha do tempo: %v", c.Name, err)
		}
		want, _ := json.Marshal(fromTables)
		got, _ := json.Marshal(rebuilt)
		compared++
		if string(got) != string(want) {
			t.Errorf("%q (id %d): a ficha refeita difere da das tabelas.\nrefeita:  %s\ntabelas:  %s",
				c.Name, c.ID, got, want)
		}
	}
	if compared < 10 {
		t.Fatalf("o guarda comparou só %d fichas — a semente não chegou ao banco", compared)
	}
}

// O ESTADO DE JOGO da ficha refeita é o das tabelas. A semente não tem nenhum — ela é o elenco montado, não
// jogado —, e por isso este caso o escreve cru e recomeça a linha do tempo por ele: o que se mede é o produtor
// das linhas, e não os decisores que as gravariam. Os ids passam do 9 ao 10 e as chaves de texto vêm fora de
// ordem, que é onde a ordem da chave em texto da ficha refeita difere da ordem das consultas.
func TestThePlayStateOfTheRebuiltSheetIsTheOneOnTheTables(t *testing.T) {
	f := newSceneFixture(t)
	id := f.charID
	for _, statement := range []string{
		`INSERT INTO active_effects (id, characterId, source, catalogId, scope, modifiers, createdAt)
		 VALUES (9, ?1, 'spell', 'a', 'scene', '[]', '2026-12-17T10:00:00.000Z'),
		        (10, ?1, 'spell', 'b', 'scene', '[]', '2026-12-17T10:00:00.000Z')`,
		`INSERT INTO effect_cast_augments (effectId, augments) VALUES (10, '[]'), (9, '[]')`,
		`INSERT INTO effect_charges (effectId, remaining) VALUES (10, 2), (9, 1)`,
		`INSERT INTO character_conditionals (characterId, conditionalId) VALUES (?1, 'z'), (?1, 'a')`,
		`INSERT INTO character_active_conditions (characterId, conditionId) VALUES (?1, 'fatigado'), (?1, 'abalado')`,
		`INSERT INTO character_power_uses (characterId, powerId, scope, used)
		 VALUES (?1, 'z', 'day', 1), (?1, 'a', 'scene', 2), (?1, 'a', 'day', 3)`,
		`INSERT INTO character_stances (characterId, powerId, steps, pmPaid) VALUES (?1, 'z', 1, 2), (?1, 'a', 0, 1)`,
		`INSERT INTO character_riding (characterId, partner) VALUES (?1, 'cavalo')`,
		`INSERT INTO character_wild_shape (characterId, form, tier, damageType, movement, pmPaid)
		 VALUES (?1, 'feroz', 'normal', 'corte', '', 3)`,
		`INSERT INTO character_wild_shape_primal (characterId, secondForm, weaponFrom, sizeFrom)
		 VALUES (?1, 'veloz', 'feroz', 'veloz')`,
		`INSERT OR REPLACE INTO character_damage (characterId, hpDamage, mpSpent) VALUES (?1, 3, 1)`,
	} {
		if _, err := f.s.pools.Writes.Exec(statement, id); err != nil {
			t.Fatalf("semear o estado de jogo: %v\n%s", err, statement)
		}
	}
	restartTimelineOf(t, f.s, id)

	ctx := context.Background()
	row, err := f.s.fixtureWrites().GetCharacter(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	fromTables, err := character.LoadSheet(ctx, f.s.fixtureWrites(), f.s.catalogs, row)
	if err != nil {
		t.Fatal(err)
	}
	rebuilt, err := character.LoadRebuiltSheet(ctx, f.s.fixtureWrites(), f.s.catalogs, id)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := json.Marshal(fromTables)
	got, _ := json.Marshal(rebuilt)
	if string(got) != string(want) {
		t.Errorf("o estado de jogo da ficha refeita difere do das tabelas.\nrefeita:  %s\ntabelas:  %s", got, want)
	}
	// O DENOMINADOR: a semeadura não ter chegado à ficha e as duas portas concordarem no vazio se parecem.
	if fromTables.WildShape == nil || fromTables.Mount == "" || len(fromTables.ActiveEffects) != 2 ||
		len(fromTables.PowerUses) != 3 || fromTables.HpCurrent == fromTables.HpMax {
		t.Fatalf("a ficha das tabelas não tem o estado de jogo semeado: %s", want)
	}
}
