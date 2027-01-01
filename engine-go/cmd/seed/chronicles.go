package main

import (
	"context"
	"database/sql"
	"fmt"

	"t20engine/app/campaign"
	"t20engine/domain/engine"
	"t20engine/infra/db"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// Demo chronicles (kept in the seed and grown over time). Members reference a
// character by its owner's email + name (unique within a user); sessions carry
// a small history so the detail tome's roster + session log validate with real
// shape. Dates are fixed constants → the dump stays deterministic without a
// clock (these `*At` columns are excluded from the dump's timestamp normalizer).
const seedChronicleDate = "2026-07-01T12:00:00.000Z"

// demoMember é quem senta à mesa.
//
// Sem `role`: quem mestra é o DONO da campanha, e isso já está dito pelo
// `ownerEmail` do personagem casado com o dono da mesa — escrever o papel de
// novo seria uma segunda fonte para o mesmo fato, livre para divergir dela.
type demoMember struct {
	ownerEmail string
	charName   string
}

type demoSession struct {
	number      int
	title       string
	status      string // planned | active | ended
	startedAt   string // "" when planned
	endedAt     string // "" unless ended
	scheduledAt string // planned-session date; only used to timestamp when startedAt is ""
	// notes são as notas do mestre, em Markdown.
	notes string
}

// sessionDate is the row's createdAt/updatedAt — what the session log timeline
// shows. Prefer the real start; a planned session has none, so fall back to its
// scheduled date (keeps the timeline chronological instead of all-same-day).
func (s demoSession) sessionDate() string {
	if s.startedAt != "" {
		return s.startedAt
	}
	if s.scheduledAt != "" {
		return s.scheduledAt
	}
	return seedChronicleDate
}

// demoPlace é uma cena GUARDADA no acervo da campanha.
//
// A cena vai como JSON cru porque é isso que a coluna guarda: o `BoardState`
// serializado. Montá-la com o tipo do `tabuleiro` obrigaria este gerador a
// importar o domínio ao vivo para escrever seis peças — e o que se quer aqui é
// uma cena FIXA, não uma cena computada.
type demoPlace struct {
	name string
	// state é o `BoardState` serializado. Ver `board/board_state.go` para os
	// nomes dos campos; eles são a fronteira e não mudam por capricho.
	state string
}

type demoCampaign struct {
	name        string
	description string
	ownerEmail  string
	members     []demoMember
	sessions    []demoSession
	places      []demoPlace
	// ignoredRules são as regras opcionais que o mestre desligou.
	ignoredRules []string
}

var demoCampaigns = []demoCampaign{
	{
		name:        "Snapshot Test ALE-33",
		ownerEmail:  "mestre@t20.local",
		description: "Mesa-vitrine: um grupo veterano segurando a linha contra a Tormenta enquanto o conselho de Tauron desmorona por dentro.",
		members: []demoMember{
			{"mestre@t20.local", "Tanque Placas Nv10"},
			{"jogador@t20.local", "Guerreiro Veterano Nv8"},
			{"jogador@t20.local", "Arcanista Erudito Nv9"},
			{"jogador@t20.local", "Paladino Sagrado Nv10"},
			{"jogador@t20.local", "Recruta Nv1 Simples"},
			// O ESTANDARTE (p54): no início da cena, a mesa do mestre oferece os PM
			// temporários aos aliados que veem o estandarte (ALE-653).
			{"jogador@t20.local", "Porta-Estandarte Nv14"},
			// O PANACHE (p48): o crítico ou a queda que o mestre confirma devolve 1 PM (ALE-653).
			{"jogador@t20.local", "Bucaneira Insolente Nv5"},
			// O ROUBO DE MANA (p74): o golpe furtivo que o mestre confirma dá PM temporários
			// à ladra e tira PM da criatura (ALE-653).
			{"jogador@t20.local", "Ladra de Mana Nv7"},
			// A CONFIANÇA DOS RINGUES e o ATÉ ACERTAR (p76): o erro que o mestre diz rende ao
			// lutador, contra o oponente e contra quem o atacou (ALE-653).
			{"jogador@t20.local", "Lutador Confiante Nv8"},
			// O TERRENO DIFÍCIL SEM REDUÇÃO (p51, p88): o Caminho do Explorador no interruptor
			// "no terreno" e o À Prova de Tudo no "em terreno natural" (ALE-654).
			{"jogador@t20.local", "Caçadora da Marca Nv9"},
			// OS DESLOCAMENTOS POR TIPO (p23, p30): a escalada do goblin, a natação do tritão, e a
			// sílfide que paira sobre o terreno difícil e voa por 1 PM a rodada (ALE-654). A sílfide é
			// própria: o Batedor Nv2 Simples é o rascunho fora de mesa que o e2e senta numa mesa.
			{"jogador@t20.local", "Goblin Rato das Ruas Nv4"},
			{"jogador@t20.local", "Tritão Nadador Nv3"},
			{"jogador@t20.local", "Sílfide Voadora Nv3"},
			// O PEQUENO E RECHONCHUDO (p28): a Destreza no Atletismo quando ela é maior (ALE-655).
			{"jogador@t20.local", "Hynne Sortudo Nv3"},
			// A FORMA PRIMAL (p62): a Forma Selvagem com dois animais (ALE-655). Treinado em Adestramento, ele passa os
			// companheiros animais a quem estiver na mesa (p260).
			{"jogador@t20.local", "Druida Primal Nv18"},
			// O ALQUIMISTA DE BATALHA (p68) e o GRANADEIRO (p69): a Inteligência no dano e na CD do
			// preparado, na dose da Injeção alquímica que a espada curta guarda (ALE-655).
			{"jogador@t20.local", "Inventor Alquimista Nv5"},
			// O VENENO POTENTE (p74): a CD +5 que o diálogo do veneno na mochila diz (ALE-655).
			{"jogador@t20.local", "Ladina Envenenadora Nv3"},
			// O MÉDICO DE CAMPO (p89): a Sabedoria somada à cura do bálsamo (ALE-655).
			{"jogador@t20.local", "Curandeira de Campo Nv1"},
			// A BALÍSTICA (p69): a Inteligência no ataque e, com o Estilo de Disparo, no dano do arco (ALE-655).
			{"jogador@t20.local", "Inventor Atirador Nv5"},
			// A ARMA IMPROVISADA e a CHAVE (p76): as linhas do dano desarmado um passo acima, que se escolhem no
			// passo do dano da mesa (ALE-655).
			{"jogador@t20.local", "Lutador Agarrador Nv5"},
			// O ARTISTA COMPLETO (p45): sob a Inspiração, as habilidades de bardo custam a metade (ALE-647).
			{"jogador@t20.local", "Bardo Artista Nv20"},
			// A CARIDADE (p83): a Cura pelas Mãos, a Coragem e a Libertação custam 1 PM a menos num aliado, e o
			// alvo se diz no gesto de usar (ALE-647).
			{"jogador@t20.local", "Paladina Caridosa Nv6"},
			// A MELHORIA E O ENCANTO NO ESCUDO (p165, p337): o escudo pesado reforçado e defensor dá +5 na Defesa, a
			// Reforçada da armadura soma com a do escudo, e a Solidez leva o escudo inteiro às resistências (ALE-658).
			{"jogador@t20.local", "Escudeira Reforçada Nv6"},
		},
		sessions: []demoSession{
			{1, "A emboscada na ponte", "ended", "2026-07-11T19:00:00.000Z", "2026-07-11T23:10:00.000Z", "", ""},
			{2, "O covil do necromante", "ended", "2026-07-25T19:00:00.000Z", "2026-07-25T23:40:00.000Z", "", ""},
			{3, "A queda do conselho", "ended", "2026-08-08T19:00:00.000Z", "2026-08-08T23:30:00.000Z", "", ""},
			{4, "", "active", "2026-08-10T19:00:00.000Z", "", "", notasDoConselho},
			{5, "", "planned", "", "", "2026-08-22T19:00:00.000Z", ""},
		},
		// O ACERVO da mesa-vitrine não é enfeite: o botão "Lugares da campanha ·
		// N" é o ÚNICO item do painel de verbos com texto e contagem, e é ele
		// que aperta a largura a 390px. Sem acervo na seed, o painel que o e2e
		// mede não é o painel que a mesa vê.
		//
		// TRÊS lugares bastam: o que muda a largura é o botão EXISTIR e a
		// contagem ter dois dígitos.
		places: []demoPlace{
			{"Taverna do Javali", tavernaDoJavali},
			{"Ponte de Vectora", pontDeVectora},
			{"Ruínas de Lenoria", ruinasDeLenoria},
		},
	},
	{
		name:        "A Queda de Tauron",
		ownerEmail:  "mestre@t20.local",
		description: "Uma metrópole à beira do colapso: cultos de Aharadak infiltram o conselho enquanto a Tormenta avança pelo norte.",
		sessions: []demoSession{
			{1, "Chegada a Tauron", "ended", "2026-06-20T19:00:00.000Z", "2026-06-20T22:40:00.000Z", "", ""},
			{2, "", "planned", "", "", "2026-08-15T19:00:00.000Z", ""},
		},
	},
	{
		name:        "Segredos de Wynlla",
		ownerEmail:  "mestre@t20.local",
		description: "Campanha de intriga arcana na Academia Arcana de Wynlla — segredos proibidos e um necromante à espreita.",
	},
	{
		name:        "O Chamado de Valkaria",
		ownerEmail:  "mestre@t20.local",
		description: "Heróis reunidos pela deusa da ambição para deter uma invasão de lefeu nas Montanhas Uivantes.",
		places:      []demoPlace{{"Cripta de Thwor", criptaDeThwor}},
	},
	{
		name:        "A Lâmina de Arton",
		ownerEmail:  "jogador@t20.local",
		description: "Mercenários caçando uma relíquia de Tenebra pelos Reinados. Mesa quinzenal.",
		members: []demoMember{
			{"mestre@t20.local", "Tanque Placas Nv10"},
			{"mestre@t20.local", "Curandeira Divina Nv8"},
			{"mestre@t20.local", "Necromante Nv12 Magias"},
		},
		sessions: []demoSession{
			{1, "O contrato de Tenebra", "ended", "2026-07-05T20:00:00.000Z", "2026-07-05T23:20:00.000Z", "", ""},
		},
	},
	{
		// A MESA DO BARDO, e ela tem sessão VIVA de propósito.
		//
		// Metade do que o livro dá ao bardo — Inspiração, Golpe Mágico, as
		// músicas — só acontece numa mesa em curso, e até aqui não havia uma
		// onde ele estivesse: não dava para OLHAR nada de bardo no navegador.
		// Ele é o único membro, então a Mesa resolve "quem sou eu" nele sem
		// ambiguidade (ALE-423).
		//
		// OS PAPÉIS SÃO INVERTIDOS nesta crônica, e isso não é descuido: a dona
		// é a conta `jogador@t20.local`, então quem MESTRA aqui é ela e quem
		// JOGA é `mestre@t20.local`. Num roteiro de e2e, o `storageState` do
		// bardo é o `user.json`.
		name:        "Caçadores de Deheon",
		ownerEmail:  "jogador@t20.local",
		description: "Fronteira selvagem de Deheon: contratos, bestas e política nobre.",
		members:     []demoMember{{"mestre@t20.local", "Bardo Versátil Nv7"}},
		sessions: []demoSession{
			{1, "A caçada ao bicho-papão", "active", "2026-08-12T20:00:00.000Z", "", "", ""},
		},
	},
	{
		// A MESA DO CAVALEIRO, e ela existe pela mesma razão da do bardo: as
		// Posturas de Combate (p54) custam ação de MOVIMENTO, e ação de turno
		// só existe numa cena em curso. Sem mesa, metade da classe é
		// inalcançável pelo navegador.
		//
		// OS PAPÉIS AQUI SÃO OS NORMAIS, ao contrário dos "Caçadores de
		// Deheon": o dono é `mestre@t20.local`, então o `user.json` mestra e o
		// `player.json` joga o cavaleiro.
		//
		// O NOME E A SINOPSE fogem de "tauron" DE PROPÓSITO: a busca de
		// campanhas casa por SUBSEQUÊNCIA, e o `campaign.spec.ts` afirma que
		// "tauron" acha exatamente três. Uma crônica nova que casasse por
		// acaso quebraria um spec que não fala de posturas.
		name:        "Ordem do Escudo Partido",
		ownerEmail:  "mestre@t20.local",
		description: "Cavalaria de fronteira: escolta de comboios e cerco de bandidos nas Sembles.",
		members:     []demoMember{{"jogador@t20.local", "Cavaleiro Postural Nv6"}},
		sessions: []demoSession{
			{1, "O cerco à ponte de pedra", "active", "2026-08-18T20:00:00.000Z", "", "", ""},
		},
	},
	{
		// A MESA DO BÁRBARO, e ela fecha a terceira classe cuja metade só
		// acontece em mesa: os DEGRAUS da Fúria (p41) e o bônus cumulativo da
		// Sangue dos Inimigos (p42), que sobe a cada crítico.
		//
		// NÍVEL 6 é escolha, e é o que torna o degrau exercitável num toque: a
		// Tabela 1-6 abre o primeiro degrau exatamente no 6º, então o contador
		// — o da aba Poderes e o que o chip das Ações abre — oferece Fúria +2 ou
		// +3, e a diferença entre as duas é visível no ataque. Num bárbaro de
		// nível 5 não há degrau a escolher, e o chip entra num toque.
		//
		// OS PAPÉIS AQUI SÃO OS NORMAIS, como na "Ordem do Escudo Partido": o
		// dono é `mestre@t20.local`, então o `user.json` mestra e o `player.json`
		// joga o bárbaro. E ele é o ÚNICO membro, porque a Mesa resolve "quem sou
		// eu" no primeiro membro que pertence a quem olha.
		//
		// O NOME E A SINOPSE FOGEM DE "tauron", e são os DOIS: a busca de
		// campanhas casa por SUBSEQUÊNCIA em cada campo, e o `campaign.spec.ts`
		// afirma que "tauron" acha exatamente três. A primeira sinopse escrita
		// aqui — *"Bárbaros das Montanhas Sanguinárias: caça a monstros e dívidas
		// de sangue"* — casava: `mon(t)anhas`, `s(a)nguinárias`, `sang(u)inárias`,
		// `sangui(n)á(r)ias`, `m(o)nstros`, `sa(n)gue`. Conferir só o nome deixa
		// passar, e o vermelho sai num spec que não fala de posturas.
		name:        "Clã do Machado Rubro",
		ownerEmail:  "mestre@t20.local",
		description: "Bárbaros do gelo e das brumas: caçadas longas, pactos de sangue.",
		members:     []demoMember{{"jogador@t20.local", "Bárbaro Furioso Nv6"}},
		sessions: []demoSession{
			{1, "A caçada ao urso-coruja", "active", "2026-08-22T20:00:00.000Z", "", "", ""},
		},
	},
	{
		// A MESA EM QUE O TREINO NÃO ACABA AO SUBIR (p277): o guerreiro chega com dois benefícios do nível 6, que passam para
		// o 7. O mestre é o `user.json`, e quem joga é o `player.json`.
		name:         "Liceu das Lâminas",
		ownerEmail:   "mestre@t20.local",
		description:  "Mestres de armas e longos invernos de treino.",
		members:      []demoMember{{"jogador@t20.local", "Guerreiro em Treino Nv5"}},
		ignoredRules: []string{engine.RuleTrainingEnds},
	},
}

// As notas da mesa-vitrine têm TAREFAS: o quadrinho é um alvo de toque, e a tela das notas só se mede com um desenhado.
const notasDoConselho = `## Depois da queda do conselho

- [x] Entregar a recompensa
- [ ] Revelar o traidor`

// A cena guardada de "O Chamado de Valkaria".
//
// Ela vive nessa campanha DE PROPÓSITO. As mesas do e2e são todas da campanha 1,
// e um lugar a mais no acervo dela mudaria a contagem do botão "Lugares da
// campanha · N" debaixo de specs que não falam disto.
//
// A cena tem peça, peça ESCONDIDA, marcador escondido e terreno difícil porque o
// guarda de contraste mede o que a tela DESENHA: um lugar vazio seria uma grade
// em branco, e a medição passaria por cima da tinta que ela existe para
// conferir.
// A TAVERNA é a cena de interpretação: gente e mobília, sem terreno difícil. O chão é uma textura, e duas peças têm a
// silhueta escolhida à mão, porque o nome delas não acha nenhuma. O barril acha a figura dele.
const tavernaDoJavali = `{"id":"semente-taverna","version":5,"place":"Taverna do Javali","terrain":"planks",` +
	`"tokens":[` +
	`{"id":"semente-taverna-1","label":"Taverneiro","kind":"npc","x":0,"y":-2,"footprint":1,"image":{"silhouetteId":"pessoa"}},` +
	`{"id":"semente-taverna-2","label":"Balcão","kind":"object","x":1,"y":-2,"footprint":2},` +
	`{"id":"semente-taverna-3","label":"Mesa redonda","kind":"object","x":-2,"y":1,"footprint":2,"image":{"silhouetteId":"mesa"}},` +
	`{"id":"semente-taverna-4","label":"Barril","kind":"object","x":3,"y":-2,"footprint":1}]}`

// A PONTE é a cena da primeira sessão da mesa-vitrine ("A emboscada na ponte"),
// com terreno difícil dos dois lados.
const pontDeVectora = `{"id":"semente-ponte","version":4,"place":"Ponte de Vectora","terrain":"stone",` +
	`"tokens":[{"id":"semente-ponte-1","label":"Salteador","kind":"npc","x":2,"y":0,"footprint":1,"hidden":true}],` +
	`"difficult":[{"x":-1,"y":0},{"x":-1,"y":1},{"x":5,"y":0},{"x":5,"y":1}]}`

// A cena VAZIA existe de propósito: é o lugar aberto e abandonado, o caso que a
// linha "cena vazia" do acervo descreve e que o mestre abre o acervo para
// limpar.
const ruinasDeLenoria = `{"id":"semente-ruinas","version":1,"place":"Ruínas de Lenoria","terrain":"wilds","tokens":[]}`

const criptaDeThwor = `{"id":"semente-cripta","version":3,"place":"Cripta de Thwor","terrain":"crypt",` +
	`"tokens":[` +
	`{"id":"semente-peca-1","label":"Porta selada","kind":"object","x":-2,"y":1,"footprint":1},` +
	`{"id":"semente-peca-2","label":"Guardião de Thwor","kind":"npc","x":3,"y":-1,"footprint":2,"hidden":true}],` +
	`"markers":[{"id":"semente-marca-1","text":"A","color":"carmim","x":0,"y":0,"hidden":true}],` +
	`"difficult":[{"x":1,"y":1},{"x":2,"y":1}]}`

// seedChronicles inserts the demo campaigns, memberships and sessions directly
// (no engine needed — plain rows referencing the seeded users/chars).
func seedChronicles(database *sql.DB) error {
	for i, dc := range demoCampaigns {
		ownerID, err := userID(database, dc.ownerEmail)
		if err != nil {
			return err
		}
		res, err := database.Exec(
			`INSERT INTO campaigns (ownerId, name, description, inviteToken, createdAt, updatedAt)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			ownerID, dc.name, nullable(dc.description), fmt.Sprintf("seedtoken-%02d", i+1), seedChronicleDate, seedChronicleDate)
		if err != nil {
			return fmt.Errorf("campaign %q: %w", dc.name, err)
		}
		campID, _ := res.LastInsertId()
		if err := seedMembers(database, campID, dc); err != nil {
			return err
		}
		for _, rule := range dc.ignoredRules {
			if _, err := database.Exec(`INSERT INTO campaign_ignored_rules (campaignId, rule, updatedAt) VALUES (?, ?, ?)`, campID, rule, seedChronicleDate); err != nil {
				return fmt.Errorf("a regra %s desligada em %q: %w", rule, dc.name, err)
			}
		}
		if err := seedSessions(database, campID, dc); err != nil {
			return err
		}
		if err := seedPlaces(database, campID, dc); err != nil {
			return err
		}
	}
	return nil
}

func seedMembers(database *sql.DB, campID int64, dc demoCampaign) error {
	for _, m := range dc.members {
		chID, err := characterID(database, m.ownerEmail, m.charName)
		if err != nil {
			return fmt.Errorf("campaign %q member: %w", dc.name, err)
		}
		if _, err := database.Exec(
			`INSERT INTO campaign_members (campaignId, characterId, addedAt) VALUES (?, ?, ?)`,
			campID, chID, seedChronicleDate); err != nil {
			return fmt.Errorf("campaign %q membership: %w", dc.name, err)
		}
		// O elenco da semente não passa pela cópia, para os endereços dele ficarem fixos, mas tem
		// de dizer de que campanha é. Quem vem depois não muda a dele.
		if _, err := database.Exec(
			`UPDATE characters SET campaignId = COALESCE(campaignId, ?) WHERE id = ?`, campID, chID); err != nil {
			return fmt.Errorf("campaign %q member %d: %w", dc.name, chID, err)
		}
	}
	return nil
}

func seedSessions(database *sql.DB, campID int64, dc demoCampaign) error {
	for _, s := range dc.sessions {
		at := s.sessionDate()
		if _, err := database.Exec(
			`INSERT INTO sessions (campaignId, sessionNumber, title, status, startedAt, endedAt, notes, createdAt, updatedAt)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			campID, s.number, nullable(s.title), s.status, nullable(s.startedAt),
			nullable(s.endedAt), nullable(s.notes), at, at); err != nil {
			return fmt.Errorf("campaign %q session %d: %w", dc.name, s.number, err)
		}
	}
	return nil
}

func seedPlaces(database *sql.DB, campID int64, dc demoCampaign) error {
	for _, l := range dc.places {
		if _, err := database.Exec(
			`INSERT INTO campaign_places (campaignId, name, state, createdAt, updatedAt)
			 VALUES (?, ?, ?, ?, ?)`,
			campID, l.name, l.state, seedChronicleDate, seedChronicleDate); err != nil {
			return fmt.Errorf("campaign %q place %q: %w", dc.name, l.name, err)
		}
	}
	return nil
}

func userID(database *sql.DB, email string) (int64, error) {
	var id int64
	if err := database.QueryRow(`SELECT id FROM users WHERE email = ?`, email).Scan(&id); err != nil {
		return 0, fmt.Errorf("user %q: %w", email, err)
	}
	return id, nil
}

func characterID(database *sql.DB, email, name string) (int64, error) {
	var id int64
	err := database.QueryRow(
		`SELECT c.id FROM characters c JOIN users u ON u.id = c.ownerId WHERE u.email = ? AND c.name = ?`,
		email, name).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("character %q/%q: %w", email, name, err)
	}
	return id, nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// seedCampaignCopy senta um rascunho numa mesa pelo caso de uso de verdade, para a semente ter uma CÓPIA
// de campanha: o elenco da semente senta sem copiar, e sem esta a linha "Nas mesas" da lista de
// personagens só existiria depois de alguém entrar numa mesa à mão.
func seedCampaignCopy(pools db.Pools) error {
	database := pools.Writes
	heroID, err := characterID(database, "jogador@t20.local", "Aprendiz Nv1 Simples")
	if err != nil {
		return fmt.Errorf("a cópia de campanha: %w", err)
	}
	var campaignID, ownerID int64
	if err := database.QueryRow(`SELECT c.id, ch.ownerId FROM campaigns c, characters ch WHERE c.name = ? AND ch.id = ?`,
		"A Queda de Tauron", heroID).Scan(&campaignID, &ownerID); err != nil {
		return fmt.Errorf("a mesa da cópia de campanha: %w", err)
	}
	// Um barramento sem ouvinte: a semente não tem Mesa aberta para avisar.
	gestureTx := journal.NewGestureTx(pools)
	seats := campaign.NewCommands(gestureTx, nil, nil, &events.Bus{})
	// SENTAR DECIDE SOBRE A CAMPANHA REFEITA, e as campanhas da semente nascem por SQL, sem linha do tempo. A gênese
	// daqui é provisória: o `recordSeedGeneses` apaga os fatos do gerador e grava a de cada campanha do despejo.
	if err := seats.RecordMissingGeneses(context.Background()); err != nil {
		return fmt.Errorf("a gênese das campanhas antes de sentar: %w", err)
	}
	if err := seats.Seat(context.Background(), ownerID, campaignID, heroID, "seedtoken-02"); err != nil {
		return fmt.Errorf("sentar o rascunho %d na mesa %d: %w", heroID, campaignID, err)
	}
	// A data de entrada é a do relógio, e o despejo tem de sair igual a cada geração.
	if _, err := database.Exec(`UPDATE campaign_members SET addedAt = ? WHERE campaignId = ? AND characterId IN
		(SELECT id FROM characters WHERE sourceCharacterId = ?)`, seedChronicleDate, campaignID, heroID); err != nil {
		return fmt.Errorf("a data da cópia de campanha: %w", err)
	}
	return nil
}
