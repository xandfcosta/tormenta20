package api

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"testing"

	"t20engine/app/session"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

func seedSession(t *testing.T, s *Server, campaignID int64) int64 {
	t.Helper()
	sess, err := s.fixtureWrites().CreateSession(context.Background(), sqlcgen.CreateSessionParams{
		Campaignid: campaignID, Sessionnumber: 1, Title: sql.NullString{String: "S", Valid: true},
		Createdat: dbvalue.NowISO(), Updatedat: dbvalue.NowISO(),
	})
	if err != nil {
		t.Fatalf("seed session: %v", err)
	}
	restartSessionTimelineOf(t, s, sess.ID)
	return sess.ID
}

func TestStorePersistLoadRoundTrip(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	sid := seedSession(t, s, seedCampaign(t, s, seedUser(t, s, "gm@t.com")))
	store := s.sessions

	if _, err := store.State(ctx, sid); err != nil {
		t.Fatalf("initial Load: %v", err)
	}
	// A cena precisa estar iniciada para o turno andar.
	if _, err := opensTheSceneIn(context.Background(), store, sid, live.SceneAction); err != nil {
		t.Fatalf("live.StartScene: %v", err)
	}
	if _, err := store.AddInitiativeEntry(context.Background(), sid, npc("Goblin", 15)); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if _, err := store.NextTurn(context.Background(), sid); err != nil {
		t.Fatalf("NextTurn: %v", err)
	}
	// Nenhuma gravação é pedida: a mutação já gravou (ALE-371).
	loaded, err := store.State(ctx, sid)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if len(loaded.Initiative) != 1 || loaded.Initiative[0].Label != "Goblin" {
		t.Errorf("initiative=%+v, want one Goblin", loaded.Initiative)
	}
	if loaded.Round != 1 || loaded.TurnIndex != 0 {
		t.Errorf("round=%d turnIndex=%d, want 1/0", loaded.Round, loaded.TurnIndex)
	}
}

func TestStoreHydrateFromBlob(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	sid := seedSession(t, s, seedCampaign(t, s, seedUser(t, s, "gm@t.com")))
	blob := `{"initiative":[{"id":"x","label":"Boss","initiative":9,"type":"npc"}],"round":2,"turnIndex":0}`
	if err := s.fixtureWrites().ResetSessionTracker(ctx, sqlcgen.ResetSessionTrackerParams{
		RuntimeState: blob, UpdatedAt: dbvalue.NowISO(), ID: sid,
	}); err != nil {
		t.Fatalf("seed blob: %v", err)
	}
	restartSessionTimelineOf(t, s, sid)
	loaded, err := s.sessions.State(ctx, sid)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(loaded.Initiative) != 1 || loaded.Initiative[0].Label != "Boss" || loaded.Round != 2 {
		t.Errorf("hydrated %+v, want Boss/round 2", loaded)
	}
	// Aqui morava a afirmação de que um blob SEM cena reabre em cena quando há
	// turno em curso — a dedução que existia para os blobs de antes da cena
	// tipada. Ela saiu com a retrocompatibilidade: os dados desta casa são de
	// desenvolvimento, e manter o remendo era carregar uma regra para um blob
	// que ninguém tem (ALE-365).
}

// UM BLOB SEM CENA NÃO INVENTA UMA. A sessão que terminou o combate na semana
// passada reabre fora de cena — e fora de cena a fila não vai para a mesa, que
// é a trava do `RedactForPlayers`. O caso é barato e prende a ponta que
// importa: nada acorda em cena sem o mestre mandar.
func TestABlobWithoutATurnInventsNoScene(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	sid := seedSession(t, s, seedCampaign(t, s, seedUser(t, s, "gm@t.com")))
	blob := `{"initiative":[{"id":"x","label":"Boss","initiative":9,"type":"npc"}],"round":0,"turnIndex":-1}`
	if err := s.fixtureWrites().ResetSessionTracker(ctx, sqlcgen.ResetSessionTrackerParams{
		RuntimeState: blob, UpdatedAt: dbvalue.NowISO(), ID: sid,
	}); err != nil {
		t.Fatalf("seed blob: %v", err)
	}
	restartSessionTimelineOf(t, s, sid)
	loaded, err := s.sessions.State(ctx, sid)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.InScene() {
		t.Error("blob sem turno acordou em cena — a fila iria para a mesa sem o mestre mandar")
	}
}

// O REFRESH TIRA OS DOIS POÇOS DA FICHA — máximo e atual.
//
// # O que ele deixou de fazer
//
// Refrescar só os tetos. O atual era declarado intocável, e o resultado é que a
// fila só andava quando o gesto passava POR ELA: sete sítios mudam o poço de um
// personagem e cinco são da FICHA — os botões ±PV, a poção, a conjuração, a
// postura e o descanso pedido pelo jogador. Nenhum deles chegava à linha, e o
// mestre escolhia alvo por um número de antes (ALE-358).
//
// # A entrada nunca foi a autoridade
//
// Com personagem atrás, o `DeltaVitals` e o `CorrectEntry` escrevem na FICHA, e a
// linha não guarda o número. Preenchê-la no desenho não apaga decisão nenhuma.
//
// # Os dois sentidos, e o NPC
//
// O caso percorre stale ALTO e stale BAIXO, porque um refresh que só aparasse
// para baixo passaria no primeiro e deixaria o segundo parado — que é
// exatamente o defeito de onde ele veio. E afirma que o NPC NÃO é tocado: ali
// não há ficha atrás, e o rastreador é o registro.
func TestStoreRefreshTakesBothPoolsFromTheSheet(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	gm := seedUser(t, s, "gm@t.com")
	sid := seedSession(t, s, seedCampaign(t, s, gm))
	charID := seedCharacterAtLevel(t, s, gm, "A", "Guerreiro", 1, 3, 0)
	onSheet := poolsOf(t, s, charID)
	store := s.sessions
	if _, err := store.State(ctx, sid); err != nil {
		t.Fatalf("Load: %v", err)
	}

	cases := []struct {
		name         string
		hpMax, hpCur int64
	}{
		{"stale ALTO (a linha acha que ele tem mais do que tem)",
			onSheet.HpMax * 2, onSheet.HpCurrent + 9},
		{"stale BAIXO (a linha acha que ele apanhou mais do que apanhou)",
			1, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			emptyTheQueue(t, store, sid)
			e := sheetCombatant("A", 12, charID)
			hpMax, hpCur := tc.hpMax, tc.hpCur
			e.HpMax, e.HpCurrent = &hpMax, &hpCur
			if _, err := store.AddInitiativeEntry(context.Background(), sid, e); err != nil {
				t.Fatalf("Add: %v", err)
			}
			// O NPC entra JUNTO: a fronteira só é medida quando os dois estão na
			// mesma fila passando pelo mesmo refresh.
			minion := live.InitiativeEntry{Label: "Goblin", Initiative: 9, Type: "npc"}
			minionHP, minionMax := int64(4), int64(11)
			minion.HpCurrent, minion.HpMax = &minionHP, &minionMax
			if _, err := store.AddInitiativeEntry(context.Background(), sid, minion); err != nil {
				t.Fatalf("Add npc: %v", err)
			}

			after, err := store.RefreshCharacterVitals(ctx, sid)
			if err != nil {
				t.Fatalf("refrescar os poços: %v", err)
			}

			row := rowLabelled(t, after, "A")
			if live.DerefOr(row.HpMax, -1) != onSheet.HpMax ||
				live.DerefOr(row.HpCurrent, -1) != onSheet.HpCurrent {
				t.Errorf("a linha ficou em %d/%d e a ficha está em %d/%d",
					live.DerefOr(row.HpCurrent, -1), live.DerefOr(row.HpMax, -1),
					onSheet.HpCurrent, onSheet.HpMax)
			}
			if live.DerefOr(row.MpCurrent, -1) != onSheet.MpCurrent {
				t.Errorf("o PM da linha ficou em %d e a ficha está em %d",
					live.DerefOr(row.MpCurrent, -1), onSheet.MpCurrent)
			}

			ofMinion := rowLabelled(t, after, "Goblin")
			if live.DerefOr(ofMinion.HpCurrent, -1) != 4 || live.DerefOr(ofMinion.HpMax, -1) != 11 {
				t.Errorf("o NPC saiu em %d/%d e devia estar intocado em 4/11 — "+
					"não há ficha atrás dele, e ali o rastreador É o registro",
					live.DerefOr(ofMinion.HpCurrent, -1), live.DerefOr(ofMinion.HpMax, -1))
			}
		})
	}
}

// emptyTheQueue esvazia a iniciativa entre os casos, para o segundo não medir a
// linha que o primeiro deixou.
func emptyTheQueue(t *testing.T, store *session.Store, sid int64) {
	t.Helper()
	for _, e := range stateOf(t, store, sid).Initiative {
		if _, err := store.RemoveInitiativeEntry(context.Background(), sid, e.ID); err != nil {
			t.Fatalf("limpar a fila: %v", err)
		}
	}
}

// rowLabelled acha a entrada pelo rótulo e FALHA se ela sumiu: entrada ausente e
// entrada intocada se parecem quando a asserção lê um zero.
func rowLabelled(t *testing.T, st *live.SessionRuntimeState, label string) live.InitiativeEntry {
	t.Helper()
	for _, e := range st.Initiative {
		if e.Label == label {
			return e
		}
	}
	t.Fatalf("a linha %q não está na fila", label)
	return live.InitiativeEntry{}
}

// A GRAVAÇÃO QUE FALHA RECUSA O COMANDO.
//
// Aqui moravam dois casos sobre a marca `Dirty` — a gravação saía depois, podia
// falhar, e a tela acendia um aviso. Eles saíram com o mecanismo: hoje a
// mutação grava dentro dela, e o que o disco recusa não chega a existir para a
// mesa (ALE-371).
func TestAMutationThatCannotBeWrittenIsRefusedAndLeavesNoTrace(t *testing.T) {
	s := newTestServer(t)
	sid := seedSession(t, s, seedCampaign(t, s, seedUser(t, s, "gm@t.com")))
	store := s.sessions
	if _, err := store.AddInitiativeEntry(context.Background(), sid, npc("Ogro", 19)); err != nil {
		t.Fatalf("o controle falhou: pôr o ogro na fila deu %v", err)
	}

	_ = s.pools.Close() // o disco some no meio da sessão

	if _, err := store.AddInitiativeEntry(context.Background(), sid, npc("Goblin", 12)); err == nil {
		t.Error("a gravação falhou e o comando passou: a mesa veria uma linha que o banco não tem")
	}
	// SEM BANCO, A MESA NÃO SE LÊ: ela vem sempre do retrato gravado, e a cópia em memória que serviria a
	// fila velha saiu (decisão do dono). Recusar é melhor que inventar uma fila que ninguém confirma.
	if _, err := store.State(context.Background(), sid); err == nil {
		t.Error("o banco sumiu e a mesa ainda se leu: ela veio de uma cópia que não é o retrato gravado")
	}
}

// O PV do rastreador É o PV da ficha. Escrever num blob à parte e ler da ficha
// faz a MESMA tela mostrar 52/95 na iniciativa e 57/95 no card do grupo.
func TestTrackerVitalsAreTheCharactersVitals(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	gm := seedUser(t, s, "gm@t.com")
	charID := seedCharacterAtLevel(t, s, gm, "A", "Guerreiro", 3, 10, 4) // hp 20/30, mp 5/10
	sid := seedSession(t, s, seedCampaign(t, s, gm))
	store := s.sessions
	if _, err := store.State(ctx, sid); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, err := store.AddInitiativeEntry(context.Background(), sid, sheetCombatant("A", 12, charID)); err != nil {
		t.Fatalf("Add: %v", err)
	}
	entryID := stateOf(t, store, sid).Initiative[0].ID

	snap, err := store.DeltaVitals(context.Background(), sid, entryID, live.PtrInt64(-8), live.PtrInt64(-2), 0)
	if err != nil {
		t.Fatalf("delta: %v", err)
	}

	// Sem espera: a gravação é o caminho, não um espelho assíncrono.
	if pool := poolsOf(t, s, charID); pool.HpCurrent != 12 || pool.MpCurrent != 3 {
		t.Errorf("ficha = %d/%d PV-PM, esperado 12/3", pool.HpCurrent, pool.MpCurrent)
	}
	// A linha não guarda cópia nenhuma, e quem a desenha lê o que a ficha gravou — os dois números da tela são um só.
	if row := snap.Initiative[0]; row.HpCurrent != nil || row.HpMax != nil || row.MpCurrent != nil || row.MpMax != nil {
		t.Errorf("a linha de quem tem ficha guardou PV e PM: %+v", row)
	}
	got := drawnQueueOf(t, store, sid)[0]
	if live.DerefOr(got.HpCurrent, -1) != 12 || live.DerefOr(got.MpCurrent, -1) != 3 {
		t.Errorf("a fila desenha %d/%d, esperado o da ficha (12/3)",
			live.DerefOr(got.HpCurrent, -1), live.DerefOr(got.MpCurrent, -1))
	}
}

// A pancada da sessão drena PV TEMPORÁRIOS antes dos reais, como a da ficha
// sempre fez: sem isso, quem está sob Armadura Arcana paga direto nos PV reais.
func TestTrackerDamageDrainsTemporaryPoolsFirst(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	gm := seedUser(t, s, "gm@t.com")
	charID := seedCharacterAtLevel(t, s, gm, "A", "Guerreiro", 3, 10, 4)
	seedTempHpPool(t, s, charID, 5)
	sid := seedSession(t, s, seedCampaign(t, s, gm))
	store := s.sessions
	if _, err := store.State(ctx, sid); err != nil {
		t.Fatalf("Load: %v", err)
	}
	hp, hpm := int64(20), int64(30)
	e := sheetCombatant("A", 12, charID)
	e.HpCurrent, e.HpMax = &hp, &hpm
	if _, err := store.AddInitiativeEntry(context.Background(), sid, e); err != nil {
		t.Fatalf("Add: %v", err)
	}
	entryID := stateOf(t, store, sid).Initiative[0].ID

	if _, err := store.DeltaVitals(context.Background(), sid, entryID, live.PtrInt64(-8), nil, 0); err != nil {
		t.Fatalf("delta: %v", err)
	}

	// 5 absorvidos pelo pool, 3 nos PV reais.
	if pool := poolsOf(t, s, charID); pool.HpCurrent != 17 {
		t.Errorf("PV = %d, esperado 17 (o pool de 5 absorveu antes)", pool.HpCurrent)
	}
	rows, _ := s.fixtureWrites().ListActiveEffectsByCharacter(ctx, charID)
	if len(sheet.ParseTempHpPools(rows)) != 0 {
		t.Errorf("o pool tinha de ter sido gasto, sobrou %+v", sheet.ParseTempHpPools(rows))
	}
}

// seedTempHpPool cria um pool de PV temporários como o que uma magia deixa.
func seedTempHpPool(t *testing.T, s *Server, charID int64, amount int) {
	t.Helper()
	mods := fmt.Sprintf(`[{"target":{"k":"tempHp"},"amount":%d,"bonusType":"untyped"}]`, amount)
	if _, err := s.fixtureWrites().CreateActiveEffect(context.Background(), sqlcgen.CreateActiveEffectParams{
		Characterid: charID, Catalogid: "armadura-arcana", Scope: "scene",
		Modifiers: mods, Createdat: dbvalue.NowISO(),
	}); err != nil {
		t.Fatalf("semear pool temporário: %v", err)
	}
	restartStartedTimelineOf(t, s, charID)
}

// Mutações concorrentes na mesma sessão não podem correr entre si (rode com
// `-race`) e todas têm de chegar.
func TestStoreConcurrentMutations(t *testing.T) {
	s := newTestServer(t)
	sid := seedSession(t, s, seedCampaign(t, s, seedUser(t, s, "gm@t.com")))
	store := s.sessions

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			_, _ = store.AddInitiativeEntry(context.Background(), sid, npc("m", n))
		}(i)
	}
	wg.Wait()
	if got := len(stateOf(t, store, sid).Initiative); got != 20 {
		t.Errorf("entries=%d, want 20", got)
	}
}

// seedSustained liga um efeito que cobra mana por turno, como Velocidade deixa.
func seedSustained(t *testing.T, s *Server, charID int64, spellID string) {
	t.Helper()
	if _, err := s.fixtureWrites().CreateActiveEffect(context.Background(), sqlcgen.CreateActiveEffectParams{
		Characterid: charID, Catalogid: spellID, Scope: "sustained",
		Modifiers: "[]", Createdat: dbvalue.NowISO(),
	}); err != nil {
		t.Fatalf("semear sustentada: %v", err)
	}
	restartStartedTimelineOf(t, s, charID)
}

// ENTRAR NA VEZ PAGA 1 PM POR SUSTENTADA (T20 p227), e a que não for paga CAI.
//
// O caso é de INTEGRAÇÃO porque o que ele prende é a COSTURA: a decisão mora no
// `engine.PaySustained`, os efeitos moram na ficha, o mana também, e quem junta os três é o avanço do turno.
func TestEnteringYourTurnPaysForEachSustainedAbility(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	gm := seedUser(t, s, "gm@t.com")
	charID := seedCharacterAtLevel(t, s, gm, "A", "Arcanista", 3, 10, 4)
	seedSustained(t, s, charID, "velocidade")
	sid := seedSession(t, s, seedCampaign(t, s, gm))
	store := s.sessions
	if _, err := store.State(ctx, sid); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, err := opensTheSceneIn(context.Background(), store, sid, live.SceneAction); err != nil {
		t.Fatalf("começar a cena: %v", err)
	}
	if _, err := store.AddInitiativeEntry(context.Background(), sid, sheetCombatant("A", 12, charID)); err != nil {
		t.Fatalf("Add: %v", err)
	}
	before := poolsOf(t, s, charID).MpCurrent

	after, err := store.NextTurn(context.Background(), sid)
	if err != nil {
		t.Fatalf("entrar na vez: %v", err)
	}

	if now := poolsOf(t, s, charID).MpCurrent; now != before-1 {
		t.Errorf("a sustentada cobra 1 PM da FICHA: era %d e ficou %d", before, now)
	}
	statement := after.Scene.Upkeep
	if statement == nil {
		t.Fatal("a faixa não tem o que dizer: a manutenção não deixou extrato")
	}
	if statement.Cost != 1 || len(statement.Paid) != 1 || statement.Paid[0] != "Velocidade" {
		t.Errorf("o extrato diz %+v, quero 1 PM pago por Velocidade", statement)
	}
	// E a FILA mostra o mana da ficha: os dois números da tela são um só.
	if mp := live.DerefOr(drawnQueueOf(t, store, sid)[0].MpCurrent, -1); mp != before-1 {
		t.Errorf("a fila mostra %d PM e a ficha tem %d", mp, before-1)
	}
}

// SEM MANA A SUSTENTADA CAI, e ela some da ficha: "se não o fizer, a habilidade
// termina" (p227). Um efeito de pé devendo PM seria a pior das duas saídas.
func TestWithoutManaTheSustainedAbilityEnds(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	gm := seedUser(t, s, "gm@t.com")
	charID := seedCharacterAtLevel(t, s, gm, "A", "Arcanista", 3, 10, 4)
	seedSustained(t, s, charID, "velocidade")
	sid := seedSession(t, s, seedCampaign(t, s, gm))
	store := s.sessions
	if _, err := store.State(ctx, sid); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, err := opensTheSceneIn(context.Background(), store, sid, live.SceneAction); err != nil {
		t.Fatalf("começar a cena: %v", err)
	}
	if _, err := store.AddInitiativeEntry(context.Background(), sid, sheetCombatant("A", 12, charID)); err != nil {
		t.Fatalf("Add: %v", err)
	}
	entryID := stateOf(t, store, sid).Initiative[0].ID
	// Zera o mana pelo caminho de verdade, e o CONTROLE vem junto: sem isto o
	// teste mediria uma ficha cheia e passaria verde sobre nada.
	if _, err := store.DeltaVitals(context.Background(), sid, entryID, nil, live.PtrInt64(-99), 0); err != nil {
		t.Fatalf("zerar o mana: %v", err)
	}
	if mp := poolsOf(t, s, charID).MpCurrent; mp != 0 {
		t.Fatalf("o controle falhou: a ficha ficou com %d PM em vez de 0", mp)
	}

	after, err := store.NextTurn(context.Background(), sid)
	if err != nil {
		t.Fatalf("entrar na vez: %v", err)
	}

	statement := after.Scene.Upkeep
	if statement == nil || len(statement.Dropped) != 1 || statement.Dropped[0] != "Velocidade" {
		t.Fatalf("o extrato diz %+v, quero Velocidade caída", statement)
	}
	effects, err := s.fixtureWrites().ListActiveEffectsByCharacter(ctx, charID)
	if err != nil {
		t.Fatalf("listar efeitos: %v", err)
	}
	for _, e := range effects {
		if e.Catalogid == "velocidade" {
			t.Error("a sustentada não paga continua na ficha")
		}
	}
}

// CAIR A 0 PV ENCERRA AS SUSTENTADAS, com o mana cheio.
//
// É por aqui que a cláusula da p227 — "a morte de um personagem não afeta suas
// habilidades (EXCETO sustentadas)" — chega ao app: manter é uma AÇÃO LIVRE no
// início do turno (p227) e a 0 PV "você cai inconsciente" (p236), então quem
// está no chão não paga. O poço do app tem piso em zero, e lá dentro morrer e
// sangrar ocupam o mesmo número.
func TestFallingToZeroHitPointsEndsTheSustainedAbilities(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	gm := seedUser(t, s, "gm@t.com")
	charID := seedCharacterAtLevel(t, s, gm, "A", "Arcanista", 3, 10, 4)
	seedSustained(t, s, charID, "velocidade")
	sid := seedSession(t, s, seedCampaign(t, s, gm))
	store := s.sessions
	if _, err := store.State(ctx, sid); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, err := opensTheSceneIn(context.Background(), store, sid, live.SceneAction); err != nil {
		t.Fatalf("começar a cena: %v", err)
	}
	if _, err := store.AddInitiativeEntry(context.Background(), sid, sheetCombatant("A", 12, charID)); err != nil {
		t.Fatalf("Add: %v", err)
	}
	entryID := stateOf(t, store, sid).Initiative[0].ID
	// A EXATAMENTE 0: desde a ALE-366 o PV desce abaixo de zero, e uma pancada
	// enorme mataria — o caso aqui é cair, não morrer.
	standing := poolsOf(t, s, charID).HpCurrent
	if _, err := store.DeltaVitals(context.Background(), sid, entryID, live.PtrInt64(-standing), nil, 0); err != nil {
		t.Fatalf("derrubar: %v", err)
	}
	// O CONTROLE, e ele é a metade que importa: o mana tem de estar CHEIO,
	// senão o teste passaria verde pela outra razão (falta de PM).
	pool := poolsOf(t, s, charID)
	if pool.HpCurrent != 0 || pool.MpCurrent == 0 {
		t.Fatalf("o controle falhou: PV %d (quero 0) e PM %d (quero >0)", pool.HpCurrent, pool.MpCurrent)
	}

	after, err := store.NextTurn(context.Background(), sid)
	if err != nil {
		t.Fatalf("entrar na vez: %v", err)
	}

	statement := after.Scene.Upkeep
	if statement == nil || len(statement.Dropped) != 1 || statement.Dropped[0] != "Velocidade" {
		t.Fatalf("o extrato diz %+v, quero Velocidade caída", statement)
	}
	if !statement.Unconscious {
		t.Error("a razão é estar no chão, e não falta de mana — a faixa diz frases diferentes")
	}
	if statement.Cost != 0 {
		t.Errorf("quem está inconsciente não gasta PM, e gastou %d", statement.Cost)
	}
	if mp := poolsOf(t, s, charID).MpCurrent; mp != pool.MpCurrent {
		t.Errorf("o mana foi de %d para %d, e não devia ter saído do lugar", pool.MpCurrent, mp)
	}
}

// seedEffectWithScope semeia um efeito com a duração pedida, pelo caminho do
// banco — o que se está medindo é a EXPIRAÇÃO, e não a conjuração.
func seedEffectWithScope(t *testing.T, s *Server, charID int64, catalogID, scope string) {
	t.Helper()
	if _, err := s.fixtureWrites().CreateActiveEffect(context.Background(), sqlcgen.CreateActiveEffectParams{
		Characterid: charID, Catalogid: catalogID, Scope: scope,
		Modifiers: "[]", Createdat: dbvalue.NowISO(),
	}); err != nil {
		t.Fatalf("semear o efeito %q de duração %q: %v", catalogID, scope, err)
	}
	restartStartedTimelineOf(t, s, charID)
}

// scopesOf devolve a duração de cada efeito que sobrou na ficha.
func scopesOf(t *testing.T, s *Server, charID int64) []string {
	t.Helper()
	rows, err := s.fixtureWrites().ListActiveEffectsByCharacter(context.Background(), charID)
	if err != nil {
		t.Fatalf("listar efeitos: %v", err)
	}
	var scopes []string
	for _, l := range rows {
		scopes = append(scopes, l.Scope)
	}
	return scopes
}

// A VEZ QUE ACABA LEVA O QUE DURAVA UMA VEZ, e a vez é a EM CURSO e não a de
// quem recebeu o efeito.
//
// O Escudo da Fé dura "1 turno" (p192) e é conjurado por REAÇÃO, que "pode
// ocorrer mesmo fora do seu turno" (p233) — então ancorar a duração em quem
// recebe daria a um alvo que ainda não jogou uma rodada inteira de escudo. Por
// isso o alvo aqui é o SEGUNDO da fila: quem gira a vez é o primeiro, e o
// efeito do segundo tem de cair junto.
//
// É caso de INTEGRAÇÃO porque o que se prende é a COSTURA: a duração é do
// motor, o efeito mora na ficha, e quem os junta é o avanço do turno.
func TestTheTurnThatEndsTakesTheEffectsThatLastOneTurn(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	gm := seedUser(t, s, "gm@t.com")
	first := seedCharacterAtLevel(t, s, gm, "A", "Arcanista", 3, 10, 4)
	target := seedCharacterAtLevel(t, s, gm, "B", "Arcanista", 3, 10, 4)
	seedEffectWithScope(t, s, target, "escudo-da-fe", "turn")
	// O CONTROLE: um efeito de CENA na mesma ficha. Sem ele, um `DELETE` largo
	// demais passaria verde — "não sobrou nada" e "expirou o certo" se parecem
	// quando só há uma linha.
	seedEffectWithScope(t, s, target, "armadura-arcana", "scene")
	sid := seedSession(t, s, seedCampaign(t, s, gm))
	store := s.sessions
	if _, err := store.State(ctx, sid); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, err := opensTheSceneIn(context.Background(), store, sid, live.SceneAction); err != nil {
		t.Fatalf("começar a cena: %v", err)
	}
	if _, err := store.AddInitiativeEntry(context.Background(), sid, sheetCombatant("A", 20, first)); err != nil {
		t.Fatalf("Add A: %v", err)
	}
	if _, err := store.AddInitiativeEntry(context.Background(), sid, sheetCombatant("B", 10, target)); err != nil {
		t.Fatalf("Add B: %v", err)
	}
	if got := scopesOf(t, s, target); len(got) != 2 {
		t.Fatalf("o controle falhou: a ficha começou com %v, quero os dois efeitos", got)
	}

	if _, err := store.NextTurn(context.Background(), sid); err != nil {
		t.Fatalf("girar a vez: %v", err)
	}

	got := scopesOf(t, s, target)
	if len(got) != 1 || got[0] != "scene" {
		t.Errorf("sobraram os efeitos %v, e o giro da vez leva só o de duração `turn`", got)
	}
}
