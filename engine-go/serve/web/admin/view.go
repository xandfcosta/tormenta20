package admin

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"time"

	"t20engine/infra/db/dbvalue"
	"t20engine/serve/web/routes"
	"t20engine/serve/web/ui"
)

// A tela de ADMINISTRAÇÃO como dado: contas, convites e o estado do servidor.
//
// Ao contrário da Mesa, ela NÃO tem tempo real — quem redesenha é a resposta do
// próprio POST.

// adminView é a tela inteira.
type adminView struct {
	// Players são as contas ativas; Deleted, as apagadas, que a tela lista à parte com o restaurar. Separadas
	// AQUI, e não no template, para a contagem de cada lista ser a das linhas que ela mostra.
	Players []playerRow
	Deleted []playerRow
	Invites []inviteRow
	Machine serverInfo
	Backups []backupRow
	// BackupsKept é quantos a política guarda, ou 0 se ela não apaga nenhum.
	BackupsKept int
}

// backupRow é um backup na lista, já escrito como a tela o mostra.
type backupRow struct {
	When string
	Name string
	Size string
}

type playerRow struct {
	ID    int64
	Name  string
	Email string
	// Posses é a frase que a linha mostra ("admin · 2 mesas · 3 fichas"), e ela
	// é montada aqui e não no template: é regra de pluralização, e regra em
	// template é regra escondida onde ninguém a testa.
	Belongings string
	// Custo é o que apagar levaria junto — a frase que o diálogo mostra ANTES
	// de o dono confirmar.
	Cost string
	// EhEu trava o apagar da própria conta. A trava de verdade é do servidor;
	// esta só evita oferecer um botão que responderia erro.
	IsMe bool
	// Deleted é a conta apagada: ela vai para a lista das apagadas, e o que oferece é restaurar.
	Deleted bool
}

type inviteRow struct {
	ID      int64
	Token   string
	Label   string
	Expires string
	// Entered diz quantas contas entraram por ele: o link serve para várias, e é
	// este número que denuncia um link que vazou.
	Entered string
	URL     string
}

type serverInfo struct {
	Environment  string
	Database     string
	DatabaseSize string
	Contents     string
}

// loadAdmin busca tudo o que a tela mostra.
//
// Quatro leituras num só handler, e é isso que a tela quer: a página só existe
// depois que as quatro responderam, então não há estado "carregando" para
// desenhar.
func (s Scene) loadAdmin(ctx context.Context, meID int64) (adminView, error) {
	rows, err := s.deps.GestureTx().Queries(ctx).ListUsersWithCounts(ctx)
	if err != nil {
		return adminView{}, err
	}
	players := make([]playerRow, 0, len(rows))
	var deleted []playerRow
	for _, u := range rows {
		name := u.Email
		if u.Name.Valid && u.Name.String != "" {
			name = u.Name.String
		}
		row := playerRow{
			ID: u.ID, Name: name, Email: u.Email,
			Belongings: belongings(s.deps.IsAdmin(u.Email), u.Campaigns, u.Characters),
			Cost:       deletionCost(u.Campaigns, u.Characters),
			IsMe:       u.ID == meID,
			Deleted:    u.Deletedat != "",
		}
		if row.Deleted {
			deleted = append(deleted, row)
			continue
		}
		players = append(players, row)
	}

	invites, err := s.deps.GestureTx().Queries(ctx).ListOpenAccountInvites(ctx, dbvalue.NowISO())
	if err != nil {
		return adminView{}, err
	}
	open := make([]inviteRow, 0, len(invites))
	for _, c := range invites {
		open = append(open, inviteRow{
			ID:      c.ID,
			Token:   c.Token,
			Label:   "Link de convite " + firstChars(c.Token, 6),
			Expires: expiryLabel(c.Expiresat, time.Now()),
			Entered: accountsEntered(c.Accounts),
			URL:     routes.AccountInvite(c.Token),
		})
	}

	count, err := s.deps.GestureTx().Queries(ctx).TableCounts(ctx)
	if err != nil {
		return adminView{}, err
	}
	server := serverInfo{
		Environment:  s.deps.Environment(),
		Database:     s.deps.DatabasePath(),
		DatabaseSize: inBytes(s.deps.DatabaseSize()),
		Contents: fmt.Sprintf("%d contas · %d campanhas · %d fichas",
			count.Users, count.Campaigns, count.Characters),
	}
	var backups []backupRow
	for _, b := range s.deps.Backups() {
		backups = append(backups, backupRow{When: BackupWhen(b.CreatedAt), Name: b.Name, Size: inBytes(b.Size)})
	}

	return adminView{
		Players: players, Deleted: deleted, Invites: open, Machine: server,
		Backups: backups, BackupsKept: s.deps.BackupsKept(),
	}, nil
}

// BackupWhen escreve a data do backup no fuso de quem administra, como a lista e a faixa do backup aberto a
// mostram. Data que não se lê sai como veio, porque o arquivo continua existindo e o nome dele ainda diz algo.
func BackupWhen(iso string) string {
	at, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return iso
	}
	return at.In(time.Local).Format("02/01/2006, 15:04")
}

// backupsHeading diz quantos há e, se a política apaga os velhos, de quantos.
func backupsHeading(v adminView) string {
	if v.BackupsKept > 0 {
		return fmt.Sprintf("Backups · %d de %d", len(v.Backups), v.BackupsKept)
	}
	return fmt.Sprintf("Backups · %d", len(v.Backups))
}

// posses é a frase de quanto a conta tem — mesas e fichas, com o plural certo.
func belongings(admin bool, campaigns, sheets int64) string {
	sentence := fmt.Sprintf("%s · %s",
		ui.Plural(campaigns, "campanha", "campanhas"), ui.Plural(sheets, "ficha", "fichas"))
	if admin {
		return "admin · " + sentence
	}
	return sentence
}

// deletionCost é o preço que o diálogo diz ANTES de confirmar.
//
// A conta deixa de entrar, as fichas ficam onde estão e as campanhas passam para quem apaga — é o que o
// `accounts.Commands.Delete` faz, e a frase existe para o dono ler antes e não descobrir depois.
func deletionCost(campaigns, sheets int64) string {
	f := ui.Plural(sheets, "ficha fica", "fichas ficam")
	if campaigns == 0 {
		return fmt.Sprintf("A conta deixa de entrar, e %s nas mesas. Não há campanhas para transferir.", f)
	}
	return fmt.Sprintf("A conta deixa de entrar, %s nas mesas, e %s para você.", f,
		ui.Plural(campaigns, "campanha passa", "campanhas passam"))
}

func firstChars(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// inBytes escreve o tamanho na escada de KB/MB/GB.
func inBytes(n int64) string {
	const k = 1024.0
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/k)
	default:
		return fmt.Sprintf("%.1f MB", float64(n)/(k*k))
	}
}

// expiryLabel traduz o prazo do convite para o que o dono precisa saber: quanto
// ainda dá para esperar.
//
// ARREDONDA em vez de truncar: um convite recém-criado, com sete dias menos
// alguns segundos, tem de dizer "7 dias" e não "6". E abaixo de um dia a escala
// vira HORAS, com piso em 1 — "0 horas" não diz se dá tempo de mandar a
// mensagem.
func expiryLabel(iso string, now time.Time) string {
	deadline, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return iso
	}
	remaining := deadline.Sub(now)
	if days := remaining.Hours() / 24; days >= 1 {
		return ui.Plural(int64(math.Round(days)), "dia", "dias")
	}
	hours := int64(math.Round(remaining.Hours()))
	if hours < 1 {
		hours = 1
	}
	return ui.Plural(hours, "hora", "horas")
}

// accountsEntered escreve quantas contas entraram por um link.
func accountsEntered(count int64) string {
	switch count {
	case 0:
		return "ninguém entrou ainda"
	case 1:
		return "1 conta entrou"
	}
	return strconv.FormatInt(count, 10) + " contas entraram"
}

// openInvitePath é o link que o diálogo mostra: o mais novo, primeiro da lista.
func openInvitePath(v adminView) string {
	if len(v.Invites) == 0 {
		return ""
	}
	return v.Invites[0].URL
}
