package admin

import (
	"context"
	"net/http"
	"time"

	"github.com/a-h/templ"

	"t20engine/app/accounts"
	"t20engine/infra/journal"
	"t20engine/serve/web/ui"
)

// A PORTA DA ADMINISTRAÇÃO. Ela foi a mais larga de todas, e o que sobrou é o
// que de fato é do HOSPEDEIRO: o banco, a casca, quem pede, e os serviços do
// servidor — ambiente, caminho e tamanho do arquivo, e o backup.
//
// Cada método pede a MENOR pergunta que resolve, e isso não é economia de
// bytes: cada tipo que atravessa é um tipo que a cena passa a conhecer. O
// `backupDTO`, por exemplo, teria feito esta tela depender da forma do JSON da
// API de backup, que não tem nada a ver com ela.
type Deps interface {
	// GestureTx dá o caderno (`Queries`): os jogadores com as contagens, os convites abertos, e o total de
	// linhas de cada tabela.
	GestureTx() journal.GestureTx
	// WritePage é a montagem da casca (ver `web/ui`).
	WritePage(w http.ResponseWriter, r *http.Request, status int, p ui.Page, body templ.Component)
	// CurrentUserID serve para não oferecer o botão de apagar na própria linha.
	// A trava de verdade é do servidor.
	CurrentUserID(r *http.Request) int64

	// IsAdmin diz se um e-mail está no `ADMIN_EMAILS`. A cena mostra, não decide.
	IsAdmin(email string) bool
	// Os três do painel de servidor vêm da configuração, que é do hospedeiro.
	// Pedir a `Config` inteira faria a cena conhecer trinta campos para mostrar
	// dois.
	Environment() string
	DatabasePath() string
	DatabaseSize() int64
	// Backups é a lista guardada, do mais novo para o mais velho. Vazia é "nenhum backup
	// ainda", que é estado normal.
	Backups() []BackupFile
	// BackupsKept é quantos a política guarda, ou 0 se ela não apaga nenhum.
	BackupsKept() int

	// BackupNow fica na PORTA, e é deliberado: copiar o arquivo do banco é
	// serviço do hospedeiro — sistema de arquivos e política de retenção —, e
	// não caso de uso de conta nenhuma. A ALE-349 mudou de lado o que era regra
	// de CONTA, e só isso.
	BackupNow(ctx context.Context, at time.Time) error
	// OpenBackup deixa um backup da lista pronto para o admin navegar sobre ele, como ele mesmo, e devolve
	// o cookie que leva o navegador dele até lá. Recusa com `ErrBackupNotListed` o nome que a lista não
	// tem, e com `ErrBackupWithoutYourAccount` o backup em que a conta de quem pede não existe. O formato
	// do cookie é do hospedeiro, pela mesma razão do da sessão: o `Secure` é da configuração.
	OpenBackup(ctx context.Context, name string, adminID int64) (*http.Cookie, error)
	// LeaveBackup fecha o backup que o pedido traz aberto e devolve o cookie que o esquece.
	LeaveBackup(r *http.Request) *http.Cookie
}

// BackupFile é um backup como o hospedeiro o conhece. `CreatedAt` é RFC 3339.
type BackupFile struct {
	Name      string
	Size      int64
	CreatedAt string
}

// Scene é a administração montada com as dependências dela.
//
// As quatro entradas que saíram da porta — apagar conta, cunhar convite, cunhar
// link de senha, e o predicado que distinguia "conta inexistente" — chegam por
// PARÂMETRO, do `app/accounts` (ALE-349). O predicado não veio junto porque
// deixou de fazer sentido: `accounts.ErrUnknownAccount` é valor exportado, e a
// cena o lê com `errors.Is`.
type Scene struct {
	deps   Deps
	gate   accounts.Gate
	resets accounts.Resets
	roster accounts.Roster
}

func New(d Deps, gate accounts.Gate, resets accounts.Resets, cast accounts.Roster) Scene {
	return Scene{deps: d, gate: gate, resets: resets, roster: cast}
}
