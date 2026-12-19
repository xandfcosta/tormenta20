package campaign

import (
	"t20engine/app/session"
	"t20engine/domain/engine"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// Commands são os comandos da campanha: abrir, renomear, cunhar o convite, apagar e abrir a próxima sessão; o
// elenco de NPCs; as regras opcionais, as regras e as melhorias da mesa; sentar um personagem; e o acervo de
// lugares. Cada um roda numa transação (`journal.GestureTx.Do`), decide sobre a campanha refeita da linha do tempo
// e grava o fato que explica o que mudou (ADR 0004 e ADR 0005).
//
// Quem autoriza é o próprio comando, na campanha refeita (`ownedCampaign`), pela regra do `session.OwnerRefusal` —
// a mesma que a tela aplica —, antes da transação; a recusa é TIPADA, e quem a traduz em frase é a cena.
type Commands struct {
	gestureTx journal.GestureTx
	access    session.Access
	sessions  SessionsForgotten
	// catalogs é o catálogo de AGORA, perguntado a cada comando e não guardado: ele pode ser trocado depois de as
	// regras nascerem. A regra da mesa o pede para ler o que cada ficha escolhe sob o próprio deus.
	catalogs func() *engine.Catalogs
	// newID cunha o id da peça que chega ao acervo sem um, com o mesmo cunho da mesa: a cena montada no rascunho vai
	// para a mesa, e duas políticas de identidade sobre as mesmas peças se encontrariam lá.
	newID func() string
	// bus leva o ATO da campanha a quem está na Mesa: o fluxo dela só se redesenha quando um evento avisa.
	bus *events.Bus
}

func NewCommands(
	gestureTx journal.GestureTx, lock session.Access, sessions SessionsForgotten,
	catalogs func() *engine.Catalogs, newID func() string, bus *events.Bus,
) Commands {
	return Commands{gestureTx: gestureTx, access: lock, sessions: sessions, catalogs: catalogs, newID: newID, bus: bus}
}

// Reads são as leituras da campanha: as campanhas que alguém alcança, o convite, o elenco, as regras e o acervo
// de lugares. Elas leem pelo pool de leitura fora de comando, e pela transação quando quem chama está num.
type Reads struct {
	gestureTx journal.GestureTx
	access    session.Access
	catalogs  func() *engine.Catalogs
}

func NewReads(gestureTx journal.GestureTx, lock session.Access, catalogs func() *engine.Catalogs) Reads {
	return Reads{gestureTx: gestureTx, access: lock, catalogs: catalogs}
}
