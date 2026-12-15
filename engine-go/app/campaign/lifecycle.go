package campaign

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"

	"t20engine/domain/engine"
	"t20engine/infra/events"
	"t20engine/infra/journal"

	"t20engine/app"
	"t20engine/app/session"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/secret"
)

// Lifecycle é o CICLO DE VIDA de uma campanha: abrir, renomear, cunhar o link
// de convite, escolher quais regras opcionais valem e APAGAR.
//
// Cada método faz a mesma sequência, e é ela que define a camada: AUTORIZA,
// decide, grava. A trava é a MESMA do ciclo da sessão (`session.Access`), e não
// uma segunda — ver o `doc.go` do pacote.
//
// Irmão do `session.Lifecycle` de propósito, e com os mesmos verbos: uma
// campanha e uma sessão são coisas diferentes com o mesmo formato de gesto, e
// dois nomes para isso fariam quem lê procurar a diferença onde não há.
// SessionsForgotten é o que apagar uma CAMPANHA precisa do ciclo da sessão, e é
// UM método: tirar da memória o que uma sessão que deixou de existir deixou.
//
// Aqui moravam os dois stores — o da fila e o do tabuleiro —, e eles existiam
// para as DUAS linhas que este pacote escrevia à mão. Pedir o gesto em vez dos
// objetos fez a sequência morar num lugar só e tirou a dependência deste pacote
// em `app/boards`, que era de uma chamada (ALE-377).
type SessionsForgotten interface {
	ForgetSession(sessionID int64)
}

type Lifecycle struct {
	gestureTx journal.GestureTx
	access    session.Access
	sessions  SessionsForgotten
	// catalogs é o catálogo de AGORA, perguntado a cada gesto e não guardado: ele pode ser trocado depois de o
	// ciclo nascer. A regra da mesa o pede para ler o que cada ficha escolhe sob o próprio deus.
	catalogs func() *engine.Catalogs
	// bus leva o ATO da campanha a quem está na Mesa: o fluxo dela só se redesenha quando um evento avisa.
	bus *events.Bus
}

func NewLifecycle(
	gestureTx journal.GestureTx, lock session.Access, sessions SessionsForgotten,
	catalogs func() *engine.Catalogs, bus *events.Bus,
) Lifecycle {
	return Lifecycle{gestureTx: gestureTx, access: lock, sessions: sessions, catalogs: catalogs, bus: bus}
}

// announced publica o ato quando a gravação deu certo, e devolve o erro dela. A Mesa só se redesenha
// quando um evento avisa: a gravação que não publica deixa a tela parada (o
// `TestEveryWriteTheTableShowsPublishesItsEvent` a acusa).
func (l Lifecycle) announced(ctx context.Context, err error, ev events.Event) error {
	if err == nil {
		journal.Publish(ctx, l.bus, ev)
	}
	return err
}

// Open abre uma mesa, e ela nasce COM link de convite.
//
// O `CreateCampaign` gerado pelo sqlc NÃO escreve o `inviteToken`, e uma mesa
// com a coluna nula não aceita ninguém: o `Seat` recusa já no
// `!c.Invitetoken.Valid`, antes de olhar o que a pessoa digitou.
//
// Cunhar AQUI e não no `INSERT` é o que garante que os dois caminhos passem por
// isto — a cena de campanhas e a rota JSON que o e2e usa como fixture. É um
// `UPDATE` logo depois do `INSERT` e não uma coluna com `DEFAULT` porque o
// token é aleatório de verdade (`crypto/rand`), e o SQLite não tem de onde
// tirar isso.
//
// NÃO é transação: o pior caso é uma mesa sem link, e ele tem conserto pela
// tela (`RotateInvite`). Abrir mesa não AUTORIZA nada — quem está autenticado
// abre a própria.
func (l Lifecycle) Open(
	ctx context.Context, owner int64, name, description string,
) (int64, error) {
	now := dbvalue.NowISO()
	c, err := l.gestureTx.Queries(ctx).CreateCampaign(ctx, sqlcgen.CreateCampaignParams{
		Ownerid: owner, Name: name, Description: textOrNull(description),
		Createdat: now, Updatedat: now,
	})
	if err != nil {
		return 0, fmt.Errorf("abrir a campanha %q de %d: %w", name, owner, err)
	}
	if _, err := l.mintInvite(ctx, c.ID); err != nil {
		return 0, err
	}
	return c.ID, nil
}

// Rename grava o nome e a descrição.
//
// # Por que um `UPDATE` escrito à mão, e não uma consulta gerada
//
// Estas duas colunas não têm query no sqlc, e esta camada É onde uma escrita
// sem consulta gerada pode morar — foi por não haver este lugar que ela vivia
// no `serve/api`, montada por um construtor genérico de `SET`. Com esta fatia
// aquele construtor perde o ÚLTIMO chamador. O conserto definitivo é escrever a
// consulta no `query.sql` e regerar; até lá o SQL está aqui, inteiro e visível
// — a mesma decisão que o `session.Rename` e o `character.SaveCustomItem`
// tomaram.
func (l Lifecycle) Rename(
	ctx context.Context, who app.Caller, campaignID int64, name, description string,
) error {
	if _, err := l.access.OwnedCampaign(ctx, who, campaignID); err != nil {
		return err
	}
	if _, err := l.gestureTx.Conn(ctx).ExecContext(ctx,
		"UPDATE campaigns SET name = ?, description = ?, updatedAt = ? WHERE id = ?",
		name, nullOrText(description), dbvalue.NowISO(), campaignID,
	); err != nil {
		return fmt.Errorf("gravar o texto da campanha %d: %w", campaignID, err)
	}
	return nil
}

// RotateInvite cunha um link novo e INVALIDA o anterior.
//
// É o mesmo gesto para três coisas, e é por isso que ele tem um nome só: a mesa
// que nasce, a mesa antiga que nunca teve link, e o mestre que quer cortar quem
// já tem o link na mão.
//
// Cunhar link é DAR ACESSO à mesa, então a trava é a do dono e não a de membro.
func (l Lifecycle) RotateInvite(
	ctx context.Context, who app.Caller, campaignID int64,
) (string, error) {
	if _, err := l.access.OwnedCampaign(ctx, who, campaignID); err != nil {
		return "", err
	}
	return l.mintInvite(ctx, campaignID)
}

// mintInvite é a cunhagem sem trava, para o nascimento — que não tem dono a
// conferir porque acabou de escolher um.
func (l Lifecycle) mintInvite(ctx context.Context, campaignID int64) (string, error) {
	token, err := secret.Token()
	if err != nil {
		return "", err
	}
	if _, err := l.gestureTx.Queries(ctx).SetInviteToken(ctx, sqlcgen.SetInviteTokenParams{
		InviteToken: sql.NullString{String: token, Valid: true},
		UpdatedAt:   dbvalue.NowISO(), ID: campaignID,
	}); err != nil {
		return "", fmt.Errorf("cunhar o convite da campanha %d: %w", campaignID, err)
	}
	return token, nil
}

// InviteOf é o link de uma mesa, ou "" quando ela não tem um.
//
// Vazio é estado NORMAL e não erro — campanhas antigas nasceram sem link, e o
// que a tela faz com isso é oferecer o botão de gerar.
func (l Lifecycle) InviteOf(ctx context.Context, campaignID int64) string {
	c, err := l.gestureTx.Queries(ctx).GetCampaign(ctx, campaignID)
	if err != nil || !c.Invitetoken.Valid {
		return ""
	}
	return c.Invitetoken.String
}

// IgnoredRules são as regras opcionais que o mestre DESLIGOU nesta campanha.
//
// Devolve fatia vazia e nunca nula: `null` e `[]` chegam diferentes no JSON e
// quem lê teria de tratar os dois.
func (l Lifecycle) IgnoredRules(ctx context.Context, campaignID int64) []string {
	ignored, err := l.gestureTx.Queries(ctx).ListIgnoredRulesForCampaign(ctx, campaignID)
	if err != nil || ignored == nil {
		return []string{}
	}
	return ignored
}

// SaveIgnoredRules troca o conjunto INTEIRO, limpa e reinsere, e carimba as fichas da mesa no mesmo gesto:
// a carga muda a CONTA de cada uma sem tocar na linha dela, e o carimbo é o que faz a ficha aberta na Mesa se
// reler. Devolve as fichas carimbadas, para quem chama avisá-las.
//
// Substituição e não delta de propósito — o conjunto é pequeno e fechado, e
// mandar o estado final faz a operação ser idempotente. Um delta reenviado
// alternaria a regra duas vezes, que é exatamente o que um clique repetido numa
// conexão ruim produz.
func (l Lifecycle) SaveIgnoredRules(
	ctx context.Context, who app.Caller, campaignID int64, rules []string,
) ([]int64, error) {
	var stamped []int64
	err := l.gestureTx.Do(ctx, "ligar a regra opcional", func(ctx context.Context) error {
		if err := l.replaceIgnoredRules(ctx, who, campaignID, rules); err != nil {
			return err
		}
		var err error
		stamped, err = l.stampTableSheets(ctx, campaignID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return stamped, nil
}

func (l Lifecycle) replaceIgnoredRules(ctx context.Context, who app.Caller, campaignID int64, rules []string) error {
	if _, err := l.access.OwnedCampaign(ctx, who, campaignID); err != nil {
		return err
	}
	if err := l.gestureTx.Queries(ctx).ClearIgnoredRulesForCampaign(ctx, campaignID); err != nil {
		return fmt.Errorf("limpar as regras ignoradas da campanha %d: %w", campaignID, err)
	}
	now := dbvalue.NowISO()
	for _, rule := range rules {
		if err := l.gestureTx.Queries(ctx).IgnoreRuleInCampaign(ctx, sqlcgen.IgnoreRuleInCampaignParams{
			Campaignid: campaignID, Rule: rule, Updatedat: now,
		}); err != nil {
			return fmt.Errorf("desligar a regra %q na campanha %d: %w", rule, campaignID, err)
		}
	}
	// A carga muda a ficha de cada um da campanha, e quem está com a Mesa aberta só sabe pelo evento.
	journal.Publish(ctx, l.bus, events.OptionalRulesChanged{CampaignID: campaignID})
	return nil
}

// textOrNull traduz o vazio da tela para o NULO do banco.
//
// Os dois querem dizer "sem descrição", e a diferença importa numa direção só:
// gravar string vazia faria a coluna distinguir "não escreveu" de "apagou o que
// tinha", e a tela não oferece essa diferença a ninguém.
func textOrNull(text string) sql.NullString {
	if t := strings.TrimSpace(text); t != "" {
		return sql.NullString{String: t, Valid: true}
	}
	return sql.NullString{}
}

// nullOrText é o mesmo para um `ExecContext`, que quer `nil` e não um
// `sql.NullString` inválido.
func nullOrText(text string) any {
	if ns := textOrNull(text); ns.Valid {
		return ns.String
	}
	return nil
}

// Delete apaga a campanha, e ESQUECE o estado em memória das sessões antes.
//
// # A ordem É o gesto
//
// Apagar a campanha leva as sessões por CASCATA, e depois disso não há mais como
// perguntar quais eram. Invertida, a lista volta vazia, ninguém é esquecido, e o
// que cada sessão deixou em memória (a numeração dos quadros, a lente, a aba
// escolhida) fica pendurado numa sessão que não existe.
//
// Ela morava num handler, entre dois comentários que a explicavam — e uma
// invariante de sequência que depende de quem chama lembrar dela é uma
// invariante que se perde na segunda vez. Aqui ela não tem como ser esquecida
// (ALE-359), e o `TestDeletingACampaignForgetsItsSessionsFirst` a prende.
//
// # Esquecer é MELHOR ESFORÇO, apagar não é
//
// Se a listagem das sessões falhar, o esquecimento não acontece e a linha é
// apagada assim mesmo: o usuário pediu para apagar, e recusar por causa de um
// mapa em memória seria trocar o gesto dele por um detalhe de processo. O preço
// é estado obsoleto até o reinício, e ele está dito no log.
func (l Lifecycle) Delete(ctx context.Context, who app.Caller, campaignID int64) error {
	if _, err := l.access.OwnedCampaign(ctx, who, campaignID); err != nil {
		return err
	}
	sessions := l.forgetSessionsInMemory(ctx, campaignID)
	if err := l.gestureTx.Queries(ctx).DeleteCampaign(ctx, campaignID); err != nil {
		return fmt.Errorf("apagar a campanha %d: %w", campaignID, err)
	}
	// DEPOIS de apagar: quem acordar lê a ausência. As sessões saíram pela cascata, e cada uma avisa.
	for _, sessionID := range sessions {
		journal.Publish(ctx, l.bus, events.SessionDeleted{SessionID: sessionID})
	}
	journal.Publish(ctx, l.bus, events.CampaignDeleted{CampaignID: campaignID})
	return nil
}

// NewSession abre a PRÓXIMA sessão da campanha, planejada: o número sai do
// banco no mesmo comando que a insere, e quem a inicia é o mestre, na mesa dela.
// O nome é opcional; sem ele a sessão nasce sem título, e a tela a chama de
// "Sessão N".
//
// A trava é a do dono, a mesma de renomear: sessão é a agenda da mesa.
func (l Lifecycle) NewSession(ctx context.Context, who app.Caller, campaignID int64, title string) (int64, error) {
	if _, err := l.access.OwnedCampaign(ctx, who, campaignID); err != nil {
		return 0, err
	}
	sess, err := l.gestureTx.Queries(ctx).CreateNextSession(ctx, sqlcgen.CreateNextSessionParams{
		CampaignId: campaignID, Title: textOrNull(title), Now: dbvalue.NowISO(),
	})
	if err != nil {
		return 0, fmt.Errorf("abrir a próxima sessão da campanha %d: %w", campaignID, err)
	}
	return sess.ID, nil
}

// forgetSessionsInMemory tira do mapa o estado vivo de toda sessão da campanha.
func (l Lifecycle) forgetSessionsInMemory(ctx context.Context, campaignID int64) []int64 {
	sessions, err := l.gestureTx.Queries(ctx).ListSessions(ctx, campaignID)
	if err != nil {
		log.Printf("campanha %d: não deu para listar as sessões antes de apagar (%v); "+
			"o estado em memória delas fica até o reinício", campaignID, err)
		return nil
	}
	ids := make([]int64, 0, len(sessions))
	for _, sess := range sessions {
		l.sessions.ForgetSession(sess.ID)
		ids = append(ids, sess.ID)
	}
	return ids
}
