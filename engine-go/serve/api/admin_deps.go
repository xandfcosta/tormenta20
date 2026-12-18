package api

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"t20engine/infra/config"
	"t20engine/serve/web/admin"
)

// O QUE O HOSPEDEIRO DEVE À CENA DE ADMINISTRAÇÃO.
//
// A `admin.Deps` é declarada lá, no consumidor. O que mora aqui é o cumprimento
// dela, e ele é fino: cada método embrulha o que a casa já fazia, com o nome
// exportado que a interface pede e devolvendo a MENOR resposta que a tela usa.
//
// O `BackupNow` descarta o caminho que a assinatura antiga devolvia, e é o
// último exemplo vivo da regra: cada valor a menos que atravessa é um tipo a
// menos que a cena conhece — o `backupDTO` teria feito a tela depender da forma
// do JSON da API de backup.
//
// # O adaptador não é o `*Server`
//
// Ele carrega o núcleo mais DUAS coisas: a configuração (é dela que saem o
// ambiente, o caminho do banco e a política de backup) e o `*sql.DB`. O banco
// continua aqui, mas por outra razão: era a TRANSAÇÃO de apagar conta que o
// justificava, e ela virou `accounts.Roster` na ALE-349 — o que resta é o
// `VACUUM INTO` do backup, que precisa da conexão e não de transação nenhuma.
//
// E o `backupDatabase` é a única regra que sobrou deste lado, de propósito:
// copiar arquivo é serviço do hospedeiro, não caso de uso de conta.
type adminHost struct {
	sceneCore
	cfg     config.Config
	db      *sql.DB
	backups *backupViews
}

func (s *Server) adminHost() adminHost {
	return adminHost{sceneCore: s.sceneCore(), cfg: s.cfg, db: s.pools.Writes, backups: s.backups}
}

func (h adminHost) IsAdmin(email string) bool { return h.cfg.IsAdmin(email) }

func (h adminHost) Environment() string  { return string(h.cfg.AppEnv) }
func (h adminHost) DatabasePath() string { return h.cfg.DatabasePath }
func (h adminHost) DatabaseSize() int64  { return fileSize(h.cfg.DatabasePath) }

// LastBackup é o backup mais recente. `ok` em falso é "nenhum ainda", que é
// estado normal — a lista vazia não é erro.
func (h adminHost) Backups() []admin.BackupFile {
	list := h.listBackups()
	out := make([]admin.BackupFile, 0, len(list))
	for _, b := range list {
		out = append(out, admin.BackupFile{Name: b.Name, Size: b.Size, CreatedAt: b.CreatedAt})
	}
	return out
}

func (h adminHost) BackupsKept() int { return h.cfg.BackupKeep }

func (h adminHost) BackupNow(ctx context.Context, at time.Time) error {
	_, err := h.backupDatabase(ctx, at)
	return err
}

// OpenBackup abre a cópia do backup e confere que o admin existe nela: ele navega como ele mesmo, e a conta
// é achada pelo id. Sem a conta a cópia é fechada de novo, para não ficar aberta sem ninguém que a use.
func (h adminHost) OpenBackup(ctx context.Context, name string, adminID int64) (*http.Cookie, error) {
	view, err := h.backups.acquire(name)
	if err != nil {
		return nil, err
	}
	defer h.backups.release(view)
	if err := view.hasAccount(ctx, adminID); err != nil {
		h.backups.close(name)
		return nil, err
	}
	return backupCookie(h.cfg, name, 0), nil
}

func (h adminHost) LeaveBackup(r *http.Request) *http.Cookie {
	if opened, err := r.Cookie(backupCookieName); err == nil {
		h.backups.close(opened.Value)
	}
	return backupCookie(h.cfg, "", -1)
}
