package events

// O VOCABULÁRIO DA MESA.
//
// Cada evento é nomeado pelo ATO — o que o mestre ou o jogador fez —, e nunca
// pela tabela que mudou. "O turno passou" é o que aconteceu; "o
// SessionRuntimeState foi gravado" é como aconteceu, e é a segunda forma que
// envelhece junto com o armazenamento.
//
// Eles moram todos aqui, e não cada um no pacote que o publica, e isso é
// deliberado: o `live` e o `tabuleiro` publicam, o `api` escuta, e nenhum dos
// três precisa importar os outros. Ler este arquivo é ler tudo que pode
// acontecer numa mesa.
//
// Todos carregam o `SessionID` porque toda notícia de mesa é sobre uma mesa. O
// `CharacterID` só aparece onde há ficha atrás do combatente: NPC não tem, e
// preencher zero ali é o que faz o `Target` casar com quem não devia.

// CombatantJoined — alguém entrou na fila da iniciativa.
type CombatantJoined struct {
	SessionID int64
	EntryID   string
}

func (e CombatantJoined) Target() Target { return Target{SessionID: e.SessionID} }

// CombatantChanged — a linha de um combatente mudou (nome, iniciativa, PV
// oculto, condição).
type CombatantChanged struct {
	SessionID int64
	EntryID   string
}

func (e CombatantChanged) Target() Target { return Target{SessionID: e.SessionID} }

// CombatantLeft — o mestre tirou alguém da fila.
type CombatantLeft struct {
	SessionID int64
	EntryID   string
}

func (e CombatantLeft) Target() Target { return Target{SessionID: e.SessionID} }

// AttackRolled — alguém rolou um ataque, e a mesa tem um provisório para ver.
type AttackRolled struct {
	SessionID int64
}

func (e AttackRolled) Target() Target { return Target{SessionID: e.SessionID} }

// AttackSettled — o mestre decidiu sobre o provisório, confirmando ou
// cancelando. Um evento para as duas saídas porque a notícia é a mesma: não há
// mais ataque pendurado na tela. Quem confirmou e tirou PV publica o
// `VitalsChanged` junto, que é o ato de outro nome.
type AttackSettled struct {
	SessionID int64
}

func (e AttackSettled) Target() Target { return Target{SessionID: e.SessionID} }

// VitalsChanged — PV ou PM de um combatente mudou.
//
// É o único evento da fila que carrega `CharacterID`, e é o que faz a ficha
// dentro da sessão se atualizar quando o mestre fere um jogador: quando há ficha
// atrás da linha, quem levou o dano foi o PERSONAGEM e não o rastreador. NPC
// entra aqui com `CharacterID` zero, e o alvo então é só a mesa.
type VitalsChanged struct {
	SessionID   int64
	EntryID     string
	CharacterID int64
}

func (e VitalsChanged) Target() Target {
	return Target{SessionID: e.SessionID, CharacterID: e.CharacterID}
}

// TurnAdvanced — a vez passou para outro combatente, para a frente ou para trás.
type TurnAdvanced struct {
	SessionID int64
}

func (e TurnAdvanced) Target() Target { return Target{SessionID: e.SessionID} }

// InitiativeReset — o mestre limpou a fila.
type InitiativeReset struct {
	SessionID int64
}

func (e InitiativeReset) Target() Target { return Target{SessionID: e.SessionID} }

// SceneStarted — a cena começou, e a mesa passa a ver a fila.
type SceneStarted struct {
	SessionID int64
}

func (e SceneStarted) Target() Target { return Target{SessionID: e.SessionID} }

// SceneEnded — a cena acabou, e com ela expiram os efeitos de duração "cena".
type SceneEnded struct {
	SessionID int64
}

func (e SceneEnded) Target() Target { return Target{SessionID: e.SessionID} }

// UntilHitChanged — os erros desarmados do Até Acertar mudaram na cena.
type UntilHitChanged struct {
	SessionID int64
}

func (e UntilHitChanged) Target() Target { return Target{SessionID: e.SessionID} }

// ManaStolen — o Roubo de Mana de um ladino contra uma criatura ficou marcado na cena.
type ManaStolen struct {
	SessionID int64
}

func (e ManaStolen) Target() Target { return Target{SessionID: e.SessionID} }

// BannerDismissed — o mestre recolheu a faixa do Estandarte até o fim da cena.
type BannerDismissed struct {
	SessionID int64
}

func (e BannerDismissed) Target() Target { return Target{SessionID: e.SessionID} }

// BoardOpened — o mestre abriu um tabuleiro. Nascer e sumir são as mudanças mais
// visíveis do mapa, e é por isso que elas têm evento próprio em vez de caírem no
// `BoardChanged`.
type BoardOpened struct {
	SessionID int64
}

func (e BoardOpened) Target() Target { return Target{SessionID: e.SessionID} }

// BoardClosed — o mestre fechou o tabuleiro.
type BoardClosed struct {
	SessionID int64
}

func (e BoardClosed) Target() Target { return Target{SessionID: e.SessionID} }

// BoardChanged — uma peça andou, o terreno foi pintado, a cortina abriu.
//
// Este é o evento de ALTA FREQUÊNCIA da casa: o mestre arrastando uma peça
// produz um por quadrado atravessado. É a razão de a fila do ouvinte ter
// dezesseis lugares e de o descarte ser contado em vez de fatal.
type BoardChanged struct {
	SessionID int64
}

func (e BoardChanged) Target() Target { return Target{SessionID: e.SessionID} }

// CharacterChanged — a ficha de um personagem mudou no banco.
//
// Publicado por UM lugar por caminho, e não por cada gesto: a linha esquecida
// num deles seria uma ficha que não atualiza só naquele gesto. Quais são os
// lugares está em "Quem publica", no docs/datastar.md.
//
// Sem `SessionID`, e isso não é esquecimento: a ficha muda por caminhos que não
// passam por mesa nenhuma — o dono mexendo no PV pela ficha solta —, e o
// interesse que a alcança é o `OfCharacter`.
type CharacterChanged struct {
	CharacterID int64
}

func (e CharacterChanged) Target() Target { return Target{CharacterID: e.CharacterID} }

// OS ATOS DA CAMPANHA: o que o mestre muda fora de uma sessão e vale em toda sessão dela. Carregam só o
// `CampaignID`, e quem os alcança é o `OfCampaign` — o fluxo da Mesa assina a campanha da sessão.

// TableRuleChanged — o mestre escreveu, ligou, desligou ou apagou uma regra da mesa.
type TableRuleChanged struct {
	CampaignID int64
}

func (e TableRuleChanged) Target() Target { return Target{CampaignID: e.CampaignID} }

// OptionalRulesChanged — o mestre ligou ou desligou uma regra que o livro deixa a critério dele (a carga,
// p141): o motor recalcula a ficha de cada um da campanha.
type OptionalRulesChanged struct {
	CampaignID int64
}

func (e OptionalRulesChanged) Target() Target { return Target{CampaignID: e.CampaignID} }

// TableImprovementChanged — o mestre criou, reescreveu ou apagou uma melhoria da mesa.
type TableImprovementChanged struct {
	CampaignID int64
}

func (e TableImprovementChanged) Target() Target { return Target{CampaignID: e.CampaignID} }

// CastChanged — o elenco de NPCs da campanha mudou: um entrou, mudou, saiu ou foi copiado.
type CastChanged struct {
	CampaignID int64
}

func (e CastChanged) Target() Target { return Target{CampaignID: e.CampaignID} }

// PlacesChanged — o acervo de lugares da campanha mudou: um lugar foi guardado, editado ou apagado.
type PlacesChanged struct {
	CampaignID int64
}

func (e PlacesChanged) Target() Target { return Target{CampaignID: e.CampaignID} }

// SessionChanged — um gesto da Mesa mudou a sessão: a fila, o ataque, a cena, as notas.
//
// Publicado pelo GATEWAY dos comandos da Mesa, como o `CharacterChanged` o é pelo da ficha: passam dezenas
// de gestos por ali, e o esquecido num deles seria a Mesa que não se redesenha só naquele gesto. Os atos
// próprios (`TurnAdvanced`, `AttackSettled`…) continuam: este é o piso, não o vocabulário.
type SessionChanged struct {
	SessionID int64
}

func (e SessionChanged) Target() Target { return Target{SessionID: e.SessionID} }

// SessionDeleted — a sessão foi apagada, sozinha ou com a campanha. Publicado DEPOIS de apagar: quem acordar
// lê a ausência, e não a linha que ainda estava lá.
type SessionDeleted struct {
	SessionID int64
}

func (e SessionDeleted) Target() Target { return Target{SessionID: e.SessionID} }

// CampaignDeleted — a campanha foi apagada, com as sessões dela.
type CampaignDeleted struct {
	CampaignID int64
}

func (e CampaignDeleted) Target() Target { return Target{CampaignID: e.CampaignID} }

// MemberSeated — um herói sentou à mesa da campanha pelo convite: a cópia dele entrou no Grupo.
//
// Do alvo da CAMPANHA, e não da ficha nova: quem tem a Mesa aberta ainda não assina aquela ficha — é este
// evento que o acorda para refazer o Grupo, e com ele os interesses.
type MemberSeated struct {
	CampaignID  int64
	CharacterID int64
}

func (e MemberSeated) Target() Target { return Target{CampaignID: e.CampaignID} }

// O QUE SÓ EXISTE EM MEMÓRIA: nenhum deles grava, e cada um muda o que a Mesa mostra. Sem eles, quem os
// desenha só saberia no próximo evento de outra coisa.

// PresenceJoined — alguém abriu a Mesa: o fluxo dele entrou no registro de presença.
type PresenceJoined struct {
	SessionID int64
}

func (e PresenceJoined) Target() Target { return Target{SessionID: e.SessionID} }

// PresenceLeft — alguém fechou a Mesa, trocou de página ou caiu da rede.
type PresenceLeft struct {
	SessionID int64
}

func (e PresenceLeft) Target() Target { return Target{SessionID: e.SessionID} }

// TableDisplayOpened — uma tela da mesa abriu o fluxo dela.
type TableDisplayOpened struct {
	SessionID int64
}

func (e TableDisplayOpened) Target() Target { return Target{SessionID: e.SessionID} }

// TableDisplayClosed — uma tela da mesa fechou.
type TableDisplayClosed struct {
	SessionID int64
}

func (e TableDisplayClosed) Target() Target { return Target{SessionID: e.SessionID} }

// TableDisplayFramed — o tabuleiro do mestre mandou um recorte novo para a tela da mesa.
type TableDisplayFramed struct {
	SessionID int64
}

func (e TableDisplayFramed) Target() Target { return Target{SessionID: e.SessionID} }

// TableDisplayFrozen — o mestre congelou a tela da mesa no que ela mostrava.
type TableDisplayFrozen struct {
	SessionID int64
}

func (e TableDisplayFrozen) Target() Target { return Target{SessionID: e.SessionID} }

// TableDisplayThawed — o mestre soltou a tela da mesa, que volta a seguir o recorte dele.
type TableDisplayThawed struct {
	SessionID int64
}

func (e TableDisplayThawed) Target() Target { return Target{SessionID: e.SessionID} }
