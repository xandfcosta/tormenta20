package api

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"t20engine/app"
	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// O que a POÇÃO faz.
//
// A decisão que mora no `domain/sheet/bag_consume.go`: catalisador é DECREMENTO INSTANTÂNEO
// até o motor de magias chegar. O que se prova aqui é o que a mesa observa — a
// poção some do inventário, o PV sobe e para no máximo, e o inventário é de quem
// o abriu. A conta do dado (2d4 → média 5) pertence ao `rollAverage`.

func seedConsumable(t *testing.T, s *Server, charID int64, catalogID, name string, qty int64) int64 {
	t.Helper()
	it, err := s.fixtureWrites().CreateItem(context.Background(), sqlcgen.CreateItemParams{
		Characterid: charID, Catalogid: sql.NullString{String: catalogID, Valid: true},
		Name: name, Quantity: qty, Slots: 0.5, Improvements: "[]", Createdat: dbvalue.NowISO(),
	})
	if err != nil {
		t.Fatalf("semear item %q: %v", name, err)
	}
	restartStartedTimelineOf(t, s, charID)
	return it.ID
}

// consumed é o que a mesa vê depois do consumo: a pilha, o PV e o efeito que o item deixou.
type consumed struct {
	Quantity  int64
	Removed   bool
	HpCurrent int64
	Effect    *sqlcgen.ListActiveEffectsByCharacterRow
}

// consumeItem chama o COMANDO direto, e não a rota, e lê a ficha depois dele.
//
// O que estes casos prendem nunca foi o transporte: é a baixa de UMA unidade, a
// cura presa no máximo, o efeito de cena e a porção diária. **Teste de regra
// vive junto da regra**, e o caminho é o MESMO que a Mochila da ficha usa — o
// `character.Commands.UseItem`, chamado direto pelos dois.
func consumeItem(t *testing.T, s *Server, charID, itemID int64, pv, pm *int64) (consumed, error) {
	t.Helper()
	ctx := context.Background()
	row, err := s.fixtureWrites().GetCharacter(ctx, charID)
	if err != nil {
		t.Fatalf("ler personagem %d: %v", charID, err)
	}
	if err := s.characterCommands().UseItem(ctx, app.Caller{ID: row.Ownerid}, charID, itemID, pv, pm); err != nil {
		return consumed{}, err
	}
	quantity, alive := itemQuantity(t, s, itemID)
	after := consumed{Quantity: quantity, Removed: !alive, HpCurrent: poolsOf(t, s, charID).HpCurrent}
	effects, err := s.fixtureWrites().ListActiveEffectsByCharacter(ctx, charID)
	if err != nil {
		t.Fatalf("ler os efeitos de %d: %v", charID, err)
	}
	if len(effects) > 0 {
		after.Effect = &effects[len(effects)-1]
	}
	return after, nil
}

func itemQuantity(t *testing.T, s *Server, itemID int64) (int64, bool) {
	t.Helper()
	row, err := s.fixtureWrites().GetItem(context.Background(), itemID)
	if err == sql.ErrNoRows {
		return 0, false
	}
	if err != nil {
		t.Fatalf("ler item %d: %v", itemID, err)
	}
	return row.Quantity, true
}

func TestConsumeDecrementsExactlyOneAndHeals(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	// 12/20 de PV com bálsamo (2d4, média 5) cabe SEM encostar no teto: é o
	// caso que separa "curou" de "curou até o máximo", que o teste ao lado pega.
	char := seedCharacterAtLevel(t, s, owner, "Guerreiro", "Guerreiro", 1, 8, 0)
	item := seedConsumable(t, s, char, "balsamo-restaurador", "Bálsamo restaurador", 3)

	used, errUse := consumeItem(t, s, char, item, nil, nil)

	if errUse != nil {
		t.Fatalf("o consumo foi recusado: %v", errUse)
	}
	if used.Quantity != 2 || used.Removed {
		t.Fatalf("o resultado diz quantidade %d removido=%v, esperado 2 e falso", used.Quantity, used.Removed)
	}
	if used.HpCurrent != 17 {
		t.Fatalf("PV = %d, esperado 17 (12 + os 5 de média de 2d4)", used.HpCurrent)
	}
	// O que o resultado diz e o que o banco guarda têm de ser a mesma coisa: a
	// ficha recarrega do banco, e um resultado otimista que mentisse só
	// apareceria no F5 da próxima sessão.
	if qty, alive := itemQuantity(t, s, item); !alive || qty != 2 {
		t.Fatalf("no banco: quantidade %d viva=%v, esperado 2 e vivo", qty, alive)
	}
}

func TestConsumeLastUnitRemovesTheItem(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	char := seedCharacterAtLevel(t, s, owner, "Guerreiro", "Guerreiro", 1, 8, 0)
	item := seedConsumable(t, s, char, "balsamo-restaurador", "Bálsamo restaurador", 1)

	used, errUse := consumeItem(t, s, char, item, nil, nil)

	if errUse != nil {
		t.Fatalf("o consumo foi recusado: %v", errUse)
	}
	if !used.Removed {
		t.Fatalf("a última unidade devia sair da mochila, veio %+v", used)
	}
	if _, alive := itemQuantity(t, s, item); alive {
		t.Fatal("a última unidade continua no banco — a mochila mostraria uma poção que não existe")
	}
}

func TestConsumeClampsGainAtMaximum(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	char := seedCharacterAtLevel(t, s, owner, "Guerreiro", "Guerreiro", 1, 2, 0)
	item := seedConsumable(t, s, char, "balsamo-restaurador", "Bálsamo restaurador", 1)

	used, errUse := consumeItem(t, s, char, item, nil, nil)
	if errUse != nil {
		t.Fatalf("o consumo foi recusado: %v", errUse)
	}

	if used.HpCurrent != 20 {
		t.Fatalf("PV = %d, esperado 20: 18 + 5 não pode passar do máximo", used.HpCurrent)
	}
}

func TestConsumeUsesRolledValueWhenTheTableRolls(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	char := seedCharacterAtLevel(t, s, owner, "Guerreiro", "Guerreiro", 3, 20, 0)
	item := seedConsumable(t, s, char, "balsamo-restaurador", "Bálsamo restaurador", 1)

	// A média é o padrão de quem não quer rolar; quem rola manda o resultado.
	rolledHP := int64(8)
	used, errUse := consumeItem(t, s, char, item, &rolledHP, nil)
	if errUse != nil {
		t.Fatalf("o consumo foi recusado: %v", errUse)
	}

	if used.HpCurrent != 18 {
		t.Fatalf("PV = %d, esperado 18 (10 + o 8 rolado na mesa)", used.HpCurrent)
	}
}

func TestConsumeCreatesTheSceneEffect(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	char := seedCharacterAtLevel(t, s, owner, "Bardo", "Bardo", 1, 2, 0)
	item := seedConsumable(t, s, char, "cosmetico", "Cosmético", 1)

	used, errUse := consumeItem(t, s, char, item, nil, nil)
	if errUse != nil {
		t.Fatalf("o consumo foi recusado: %v", errUse)
	}

	if used.Effect == nil {
		t.Fatal("o cosmético dura a cena inteira e não devolveu efeito nenhum")
	}
	if used.Effect.Scope != "scene" || used.Effect.Catalogid != "cosmetico" {
		t.Fatalf("efeito = %+v, esperado escopo de cena para o cosmético", used.Effect)
	}
}

// Não há caso aqui para o 403 de quem não é dono da mochila, e é de propósito:
// a POSSE é do TRANSPORTE, e a cena da ficha a prende no próprio comando — o
// `characterFor` é o gargalo único por onde toda rota de personagem passa. Uma
// regra, uma camada.

func TestConsumeRefusesWhatIsNotConsumable(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	char := seedCharacterAtLevel(t, s, owner, "Guerreiro", "Guerreiro", 1, 8, 0)
	item := seedConsumable(t, s, char, "espada-longa", "Espada longa", 1)

	used, errUse := consumeItem(t, s, char, item, nil, nil)

	if errUse == nil {
		t.Fatalf("status = — e não foi recusado (consumo %+v)", used)
	}
	if _, alive := itemQuantity(t, s, item); !alive {
		t.Fatal("a espada sumiu da mochila ao ser recusada")
	}
}

func TestConsumeRefusesTheSecondPortionOfTheDay(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	char := seedCharacterAtLevel(t, s, owner, "Guerreiro", "Guerreiro", 5, 30, 0)
	item := seedConsumable(t, s, char, "macarrao-de-yuvalin", "Macarrão de Yuvalin", 2)

	if _, first := consumeItem(t, s, char, item, nil, nil); first != nil {
		t.Fatalf("a primeira porção falhou: %v", first)
	}

	_, second := consumeItem(t, s, char, item, nil, nil)

	if second == nil {
		t.Fatal("a segunda porção passou: o catálogo marca este prato como uma vez por dia")
	}
	if qty, _ := itemQuantity(t, s, item); qty != 1 {
		t.Fatalf("quantidade = %d, esperado 1: a porção recusada não pode ter sido comida", qty)
	}
}

// O prato que não soma nada também é uma vez por dia: sem modificador, só o `OncePerDay` faz o consumo gravar o
// marcador do dia, e sem o marcador a mesa comeria o mesmo prato a manhã inteira.
func TestConsumeRefusesTheSecondPortionOfADishThatAddsNothing(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	char := seedCharacterAtLevel(t, s, owner, "Guerreiro", "Guerreiro", 5, 30, 0)
	item := seedConsumable(t, s, char, "prato-aventureiro", "Prato do aventureiro", 2)

	if _, first := consumeItem(t, s, char, item, nil, nil); first != nil {
		t.Fatalf("a primeira porção falhou: %v", first)
	}

	_, second := consumeItem(t, s, char, item, nil, nil)

	if !errors.Is(second, sheet.ErrDailyPortion) {
		t.Fatalf("a segunda porção deu %v, e não a recusa da porção diária: o livro marca este prato como uma vez por dia", second)
	}
	if qty, _ := itemQuantity(t, s, item); qty != 1 {
		t.Fatalf("quantidade = %d, esperado 1: a porção recusada não pode ter sido comida", qty)
	}
}

func TestConsumeAllowsThePortionAgainAfterTheDayEnds(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	char := seedCharacterAtLevel(t, s, owner, "Guerreiro", "Guerreiro", 5, 30, 0)
	item := seedConsumable(t, s, char, "macarrao-de-yuvalin", "Macarrão de Yuvalin", 2)

	consumeItem(t, s, char, item, nil, nil)
	// A outra metade da regra: o marcador é de ESCOPO DE DIA, e encerrar o dia
	// o limpa. Sem isto, o conserto acima teria trocado "come o dia inteiro"
	// por "nunca mais come" — que é pior, porque some sem aviso.
	//
	// Chama o HELPER de domínio e não a rota HTTP: o que este teste protege é o
	// marcador do consumível, e a rota carrega uma autorização que não é assunto
	// dele — ela pede um MESTRE em sessão viva, e montar uma mesa aqui só para
	// encerrar um dia mediria a regra errada.
	if status, err := s.tableRules().endDay(context.Background(), AuthUser{ID: owner}, char); err != nil {
		t.Fatalf("encerrar o dia falhou: %d (%v)", status, err)
	}

	_, errUse := consumeItem(t, s, char, item, nil, nil)

	if errUse != nil {
		t.Fatalf("o consumo foi recusado: %v", errUse)
	}
}
