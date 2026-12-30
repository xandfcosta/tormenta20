package api

import (
	"t20engine/app/accounts"
	"t20engine/infra/config"
	"t20engine/infra/journal"
)

// O QUE SOBROU DAS REGRAS DE CONTA DESTE LADO: quem a REQUISIÇÃO carrega.
//
// Autenticar, cadastrar, assinar a sessão e redefinir a senha moravam aqui e
// hoje moram no `app/accounts` — eram regra pregada ao primeiro transporte que a
// alcançou, e a marca disso era um `issueSession` que recebia um
// `http.ResponseWriter` para escrever um 500 no meio da assinatura (ALE-349).
//
// O que fica é tradução de transporte: achar o token no biscoito ou no
// cabeçalho, perguntar ao caso de uso de quem ele é, e vestir a linha do banco
// no `AuthUser` que as telas leem. O `*sql.DB` saiu junto — nenhuma transação
// começa mais deste lado.
type accountRules struct {
	cfg       config.Config
	gestureTx journal.GestureTx
	reads     accounts.Reads
}

func (s *Server) accountRules() accountRules {
	return accountRules{cfg: s.cfg, gestureTx: s.gestureTx, reads: s.accountReads()}
}

// accountCommands são os comandos das contas: cadastrar, convidar, redefinir a senha, apagar e restaurar.
func (s *Server) accountCommands() accounts.Commands {
	return accounts.NewCommands(s.gestureTx, s.cfg, accounts.CampaignsHandOver{
		OwnedBy: s.campaignReads().CampaignsOwnedBy, Give: s.campaignCommands().HandOverCampaigns,
	}, s.pictureVersions.Wake)
}

// accountReads são as leituras das contas: entrar, o convite aberto e o dono do link de redefinição.
func (s *Server) accountReads() accounts.Reads {
	return accounts.NewReads(s.gestureTx, s.cfg)
}
