package table

import (
	"fmt"
	"slices"

	"t20engine/domain/account"
	"t20engine/domain/board"
	"t20engine/domain/engine"
	"t20engine/domain/live"
)

// O TABULEIRO como dado. Puro de propósito: o handler busca, este arquivo
// decide, o template só desenha.
//
// **Nenhuma regra nova nasce aqui.** A aparência da peça mora no `board`, e o
// estado já chega REDIGIDO pelo `BoardForRole` — reescrever a redação aqui
// mediria a reescrita.
//
// As coordenadas são ABSOLUTAS do plano, sempre. Não há moldura, e não há um
// segundo par relativo a ela: duas coordenadas para a mesma peça seriam duas
// chances de usar a errada.

// BoardView é o tabuleiro de uma mesa, pronto para desenhar.
type BoardView struct {
	// Open separa "não há tabuleiro" de "há um vazio": o primeiro é a cena
	// antes de o mestre abrir, e ele NÃO desenha grade nenhuma.
	Open bool
	// Curtain: o tabuleiro EXISTE para o mestre e a mesa vê uma cortina no lugar
	// dele. É diferente de "não há tabuleiro", e as duas telas precisam se
	// parecer o MENOS possível: são estados que o jogador resolve de formas
	// diferentes — um é esperar, o outro é cutucar o mestre.
	Curtain bool
	// CurtainNotice é a tira que o MESTRE vê quando ela está fechada: o mapa
	// dele fica IGUALZINHO com a cortina aberta ou fechada, e sem a tira ele
	// narra a taverna para uma mesa que está olhando um aviso. É a única coisa
	// na tela dele que denuncia o modo.
	CurtainNotice bool
	Place         string
	// Chao é a APARÊNCIA do lugar (pedra, taverna, cripta…), e não o terreno
	// difícil, que é regra de movimento e vive no `Dificil`. Ver GLOSSARY.md.
	Chao string
	// Map é o mapa de fundo, ou nil; KeptPictures são as imagens da conta, e só o mestre as recebe.
	Map *mapView
	// Texture é o endereço da textura do chão, vazio no que é só tinta (`showTexture`).
	Texture      string
	KeptPictures []account.KeptPicture
	// O servidor manda o que EXISTE; quem decide o que APARECE é a janela, que
	// mora no navegador ao lado do zoom. O tabuleiro é infinito para quem usa.
	Tokens  []boardToken
	Markers []boardMarker
	// Candidates é a fila oferecida ao diálogo "Pôr no mapa", e ela é DO MESTRE:
	// a lista traz todo combatente, inclusive o assassino que ainda não entrou em
	// cena. Preenchê-la para o jogador escreveria no HTML dele os nomes que a
	// cortina e o `hidden` existem para não contar — o vazamento não apareceria na
	// tela, só no "ver código-fonte".
	Candidates []candidatoAoMapa
	// Terrain são os quadrados pintados de TODAS as espécies (T20 p238), numa
	// lista só com a espécie dentro. No ESTADO elas são quatro listas separadas,
	// porque só o difícil alimenta o motor; aqui todas viram um `<div>` com uma
	// classe, e quatro laços idênticos seriam repetição sem razão.
	Terrain []terrainSquare
	// Movement é o proposto e ainda não confirmado, ou nil.
	Movement *moveView
	// MoveTarget é a peça que o clique numa casa vai mover: a que já tem
	// movimento proposto, ou a que quem olha pode COMEÇAR a mover agora: a da vez
	// para o mestre, a dele para o jogador. Vazio quando não há o que mover, e aí a
	// camada de casas só existe para o laço do mestre, porque um alvo que não faz
	// nada é pior que a ausência dele.
	MoveTarget  string
	TargetLabel string
	// ViewerTokenID é a peça de quem olha (`viewerToken`), e é vazio para o mestre: o mapa abre nela quando o grupo não
	// cabe na tela.
	ViewerTokenID string
	// Range são as casas que cabem na AÇÃO DE MOVIMENTO. Vazio fora de
	// combate: sem vez não há ação, não há teto, e desenhar um seria inventá-lo.
	Range []boardSquare
	// SecondReach são as que só se alcançam gastando também a AÇÃO PADRÃO
	// (T20 p233), na segunda cor. Faixa própria porque a pergunta da mesa não é
	// "dá para chegar?" e sim "chegar aí custa o turno inteiro?". O que passa
	// das duas não é desenhado — não há terceira ação de movimento.
	SecondReach []boardSquare
	// Ghost é a peça DESENHADA na origem do movimento proposto, ou nil. Ela é
	// a peça INTEIRA e não um disco genérico: com três zumbis em campo, só o
	// monograma responde qual deles está a caminho.
	Ghost *boardToken
	// DragsToken liga o gesto na PEÇA. Com proposta aberta ela é a mesma peça,
	// desenhada no fim do caminho — ver `dropWasWhereLandsToken`.
	DragsToken string
	// CampaignID e SessionID moram aqui porque o tabuleiro escreve as próprias
	// rotas, como a `View` faz com as dela.
	CampaignID, SessionID int64
	// Base é ONDE os gestos deste tabuleiro postam, sem barra no fim: o mesmo
	// desenho serve a DUAS superfícies — a mesa jogando e o RASCUNHO de um lugar
	// do acervo. Sem ela, cada uma das vinte e cinco chamadas escolheria o
	// caminho, e a que alguém esquecesse postaria na mesa o gesto do rascunho.
	//
	// Escrita SÓ pelo `tableBoardBase` e pelo `placeDraftBase`.
	Base string
	// BoardID é qual tabuleiro ESTA view desenha, e ele viaja para a tela
	// porque o COPIAR precisa registrar de onde a peça saiu.
	BoardID string
	// Draft é a cena sendo montada NO ACERVO, fora da sessão. É um MODO
	// declarado, e não `SessionID == 0`: zero também acontece por engano, e
	// decidir por ele atenderia um estado inválido como se fosse recurso.
	//
	// O que ele governa é o que não existe fora da sessão — cortina, lente,
	// abas, encerrar, pôr na fila — mais o ARRASTO: na mesa ele PROPÕE um
	// movimento que alguém confirma; no rascunho põe a peça onde foi solta e
	// acabou, porque não há vez para gastar nem mesa para avisar.
	Draft bool
	// GM sai do mesmo `quem.Role` que a REDAÇÃO usa: duas fontes para o
	// papel é como nasce a tela que esconde o botão de quem pode e o mostra para
	// quem não.
	GM bool
	// Lens é o mestre vendo a cena COMO A MESA. Ela não muda o que ele PODE, só
	// o que ele VÊ — o tabuleiro chega pelo mesmo `BoardForRole` da mesa.
	Lens bool
	// HiddenTokens responde "a emboscada está mesmo invisível?". Contar o que
	// sobrou na tela não responde: ele não sabe o que não está vendo.
	HiddenTokens int
	// Tabs são os tabuleiros ABERTOS da sessão, e a barra só existe a partir de
	// dois: com um só não há o que trocar, e a tira de fichas seria enfeite
	// ocupando mapa. Ver `tableTabs`.
	Tabs []boardTab
	// Pulled é a tira "o mestre trouxe você para cá", ou nil.
	//
	// É o único aviso desta cena que fala de uma mudança que quem lê NÃO fez: a
	// cortina e a lente são modos que o dono da tela ligou. Ver `removePull`.
	Pulled *pullScreen
	// Collection são os LUGARES guardados da campanha, e só o mestre tem — a mesa não
	// escolhe onde joga. Vem no retrato e não sob demanda: a página inteira já é
	// servida pelo servidor, e uma segunda viagem para buscar o que ele tem na
	// mão inventaria latência.
	Collection []lugarDoAcervo
}

// lugarDoAcervo é uma cena guardada, pronta para listar. A CONTAGEM de peças e
// não a lista: mandar a cena inteira de cada lugar seria mandar a crônica toda a
// cada abertura de menu. A cena chega ao REABRIR.
type lugarDoAcervo struct {
	ID     int64
	Name   string
	Tokens int
	When   string
	// OpenedAt é a aba em que este lugar JÁ ESTÁ na mesa, ou vazio: é o que faz a
	// lista distinguir o que se REABRE do que se VÊ. Sem ele, "Reabrir" a que já
	// está aberta daria duas abas da mesma cena, com duas verdades sobre onde as
	// peças estão.
	OpenedAt string
}

// boardToken é uma peça posicionada e já com a aparência resolvida.
type boardToken struct {
	ID    string
	Label string
	// EntryID é a linha da fila desta peça, e é por ele que o ataque a uma
	// CRIATURA viaja. Vazio no objeto de cenário, que não tem turno.
	//
	// Ele deixou de querer dizer "esta peça não apanha" na ALE-423: o objeto TEM
	// PV e é atacável (p239), e o golpe contra ele viaja pelo id da PEÇA, por
	// outra rota. Quem responde "esta peça apanha?" é o `Attackable`.
	EntryID string
	// Targeted acende a peça enquanto há um ataque pendurado contra ela. Quem
	// olha o mapa sabe de quem a faixa fala sem ler a faixa.
	Targeted bool
	// X e Y são o lugar no PLANO, com sinal: o CSS os multiplica pelo
	// `--quadrado` depois de descontar a janela. `Onde` é o mesmo escrito para
	// gente ler, e é o que o nome acessível diz.
	X, Y  int
	Where string
	// LeftFrom é a casa gravada enquanto há movimento proposto, e vazia quando não
	// há: o `X`/`Y` acima é onde a peça é DESENHADA — o fim do caminho —, então
	// sem ela o leitor de tela receberia a peça já na parada, como se ela
	// tivesse andado.
	//
	// TEXTO e não um segundo par de coordenadas, e é isso que a torna segura:
	// ninguém calcula com ela.
	LeftFrom  string
	Footprint int
	// SizeName é a CATEGORIA do livro, e é ela que o diálogo de editar semeia —
	// o `Footprint` é derivado dela e não serve para semear um menu de seis
	// opções. A peça que veio da fila não tem categoria, e aí vale a mais comum
	// do lado dela (`sizeNameOfToken`).
	SizeName string
	// Attackable: a peça é objeto COM as estatísticas da Tab. 5-4 e ainda de pé.
	// Cenário sem PV é estado legítimo — a mancha de musgo — e não apanha.
	Attackable bool
	// Destroyed: "um objeto reduzido a 0 ou menos PV é destruído" (p239). Ela
	// FICA no mapa: quem a tira é o mestre, e uma porta arrombada é cenário que
	// a mesa precisa continuar vendo.
	Destroyed bool
	// Moving: o mestre disse que o objeto está em movimento, e a p239 lhe dá +5
	// na Defesa. Só ele sabe — peça arrastada está sendo POSTA, que é outra
	// coisa.
	Moving bool
	// ObjectHp é "7/20" para a peça com estatísticas, e vazio para o resto.
	ObjectHp string
	// Monogram, Instancia e Matiz: a cor é da ESPÉCIE e o número é da INSTÂNCIA.
	Monogram string
	// Face é a cara dela (`pieceFaces`). CharacterID e Chosen são de onde ela sai: o personagem por trás e a imagem que o mestre
	// escolheu.
	Face        pieceFace
	CharacterID *int64
	Chosen      *board.TokenImage
	// TakesImage: o mestre pode lhe escolher uma imagem. A de personagem mostra a da ficha.
	TakesImage bool
	Instance   string
	Hue        int
	// OnTurn acende o anel dourado, o MESMO sinal que a fila usa: duas cores para
	// "a vez" fariam a mesa procurar duas coisas.
	OnTurn bool
	// HasBlock: há bloco de criatura para COPIAR, então o menu pode oferecer o
	// "com bloco próprio". Falso para o herói e para o NPC digitado à mão.
	HasBlock bool
	// PV é a porcentagem restante, ou nil quando não há número para mostrar —
	// inclusive para o jogador quando o mestre ocultou os PV. É assim que a
	// redação por papel chega até a peça.
	PV *int
	// CameFrom decide se o menu oferece "voltar para onde estava". Nil quando a
	// peça não foi movida nesta cena, e aí o verbo não é desenhado: botão que não
	// faz nada é pior que nenhum.
	CameFrom *engine.Square
	// Hidden é a peça que o mestre escondeu da mesa. Ela só existe na view dele:
	// o `BoardForRole` já a tirou da do jogador.
	Hidden bool
	// PicksTarget: tocar nesta peça escolhe o alvo da vez do JOGADOR, e Reach é a
	// distância até ela, em frase (`board_target.go`, ALE-660).
	PicksTarget bool
	Reach       string
	// IsObject desenha a peça QUADRADA em vez de redonda: redondo é criatura em
	// toda mesa de VTT, e uma porta redonda pede tradução.
	//
	// A FORMA e não a cor, e a segunda razão é de medição: tinta nova entra na
	// conta do medidor de contraste, e uma variante que só aparece com peça de
	// cenário no mapa nasceria sem medição.
	IsObject bool
}

type boardMarker struct {
	ID    string
	Text  string
	Color string
	X, Y  int
	Where string
	// Hidden só chega ao MESTRE — para a mesa o marcador nem existe. Sem ele o
	// mestre revelava e a tela dele não mudava, e revelar existe justamente para
	// responder "o que a mesa está vendo?".
	Hidden bool
}

// terrainSquare é uma casa pintada que sabe de que espécie é. A espécie vai
// como STRING porque o que a tela faz com ela é virar nome de classe.
type terrainSquare struct {
	boardSquare
	Species string
}

// boardSquare é uma casa, no mesmo par de números que o servidor guarda: nada
// se traduz para desenhar, e nada se desloca quando a cena cresce.
type boardSquare struct {
	X, Y int
}

// boardViewOf monta o tabuleiro a partir do estado JÁ REDIGIDO.
//
// A saúde chega de fora, num mapa por `entryId`, porque ela não é do tabuleiro:
// é da FILA, e o tabuleiro só a mostra. Derivá-la aqui seria a segunda conta de
// PV do app.
func boardViewOf(b *board.BoardState, st *live.SessionRuntimeState, health map[string]int, onTurn string, who board.Mover, mine map[int64]bool, campaignID, sessionID int64) BoardView {
	// O ALVO do ataque pendurado, para a peça dele acender. Vem do ESTADO e não
	// de um parâmetro novo porque é lá que o provisório mora — e assim a peça e
	// a faixa não podem discordar sobre de quem se fala. O erro decidido não
	// acende ninguém: o ataque acabou, e o provisório só fica para o jogador ler.
	targeted := ""
	if st != nil && st.PendingAttack != nil && !st.PendingAttack.Settled() {
		targeted = st.PendingAttack.TargetEntryID
	}
	// A cena VAZIA ainda precisa saber quem olha e onde ela está: é dela que sai
	// o "Abrir tabuleiro", e um botão sem rota não é botão. Devolver o zero aqui
	// daria ao mestre a MESMA moldura tracejada sem gesto que o jogador vê, que
	// é justamente o que as duas telas não podem ter em comum.
	if b == nil {
		return BoardView{
			GM: who.Role == "gm", CampaignID: campaignID, SessionID: sessionID,
			Base: tableBoardBase(campaignID, sessionID),
		}
	}
	// A CORTINA sai antes de tudo: o que chega aqui já veio vazio do
	// `BoardForRole`, sem peça, sem terreno e sem o nome do lugar — "Covil do
	// Dragão" já contaria a cena que ela existe para esconder. Montar moldura e
	// peças sobre isso desenharia uma grade vazia, que é justamente a tela do
	// "ainda não abri um tabuleiro".
	// A cortina é o que a MESA vê, e não o que o mestre vê: para ele o
	// `BoardForRole` devolveu a cena inteira, e esconder aqui tiraria o mapa de
	// quem está montando a cena.
	if b.Curtained && who.Role != "gm" {
		return BoardView{
			Open: true, Curtain: true, CampaignID: campaignID, SessionID: sessionID,
			Base: tableBoardBase(campaignID, sessionID),
		}
	}
	v := BoardView{
		Open: true, CurtainNotice: b.Curtained,
		Place: b.Place, Chao: chaoConhecido(b.Terrain), Map: mapViewOf(b.Background),
		// O ID DESTE tabuleiro vem do ESTADO e não da aba ativa: a aba é a
		// escolha de quem olha, e a fonte de qual tabuleiro está desenhado é o
		// próprio `b`. Ele é o que o COPIAR guarda na área, para o colar achar a
		// original mesmo depois de a pessoa trocar de aba.
		BoardID: b.ID,
	}
	withBlock := blocosDaFila(st)
	for i := range b.Tokens {
		v.Tokens = append(v.Tokens, boardTokenOf(&b.Tokens[i], health, withBlock, onTurn, targeted))
	}
	// A peça desenhada depois fica por cima: a grande vai primeiro, senão ela cobre a pequena, que fica sem como tocar.
	slices.SortStableFunc(v.Tokens, func(a, b boardToken) int { return b.Footprint - a.Footprint })
	for i := range b.Markers {
		m := &b.Markers[i]
		v.Markers = append(v.Markers, boardMarker{
			ID: m.ID, Text: m.Text, Color: m.Color, Hidden: m.Hidden,
			X: m.X, Y: m.Y, Where: Coordinate(m.X, m.Y),
		})
	}
	// A ORDEM do laço é a de `TerrainKinds`, então o desenho de uma casa
	// com duas espécies é sempre o mesmo — folhagens são difícil E camuflagem
	// (p268), e uma ordem que variasse faria a mesma casa mudar de cara entre
	// dois remendos.
	for _, brush := range board.TerrainKinds {
		for _, q := range board.SquaresOf(b, brush.ID) {
			v.Terrain = append(v.Terrain, terrainSquare{
				boardSquare{X: q.X, Y: q.Y}, string(brush.ID),
			})
		}
	}
	v.CampaignID, v.SessionID = campaignID, sessionID
	v.Base = tableBoardBase(campaignID, sessionID)
	v.GM = who.Role == "gm"
	if v.GM {
		v.Candidates = MapCandidates(b, st)
	}
	v.Movement = moveBoard(b, st, who)
	reach := reachAndTarget(b, st, who)
	v.MoveTarget, v.TargetLabel = reach.Target, reach.Label
	v.Range, v.SecondReach = reach.Inside, reach.Segundo
	if v.Movement != nil && v.Movement.Mine {
		v.Movement.Remaining = reach.Remaining
	}
	// A PEÇA POUSA ONDE FOI SOLTA, e por isso ela é a única coisa que se
	// arrasta: um losango de destino, com a peça já no fim do caminho, seria um
	// segundo alvo em cima do primeiro.
	v.Ghost = dropWasWhereLandsToken(v.Tokens, v.Movement, v.GM)
	v.DragsToken = v.MoveTarget
	picksTargets(&v, b, st, mine)
	return v
}

// dropWasWhereLandsToken leva a peça proposta para o FIM do caminho e devolve o
// FANTASMA que fica na origem, ou nil quando não há movimento.
//
// A peça segue com UM par de coordenadas, e ele passa a ser onde ela é
// DESENHADA — guardar os dois lugares nela daria duas chances de usar o errado.
// Quem precisa da casa gravada é o fantasma, que é uma peça à parte. É também o
// que faz o deslocamento continuar contando do lugar certo sem ninguém somar
// nada: o `dropFor` recebe o `X`/`Y` desenhado.
//
// **PARA O MESTRE É O CONTRÁRIO**: a peça sólida fica onde ela realmente está e
// o fantasma vai para o fim do caminho. A inversão diz de quem é a decisão —
// quem confirma vê o mundo como ele é; quem pede vê o mundo como ele quer.
func dropWasWhereLandsToken(tokens []boardToken, mov *moveView, gm bool) *boardToken {
	if mov == nil {
		return nil
	}
	for i := range tokens {
		if tokens[i].ID != mov.TokenID {
			continue
		}
		dup := tokens[i]
		if gm {
			// A sólida NÃO se move; o fantasma é que vai para o destino.
			dup.X, dup.Y = mov.End.X, mov.End.Y
			dup.Where = Coordinate(mov.End.X, mov.End.Y)
			dup.LeftFrom = tokens[i].Where
			return &dup
		}
		tokens[i].X, tokens[i].Y = mov.End.X, mov.End.Y
		tokens[i].Where = Coordinate(mov.End.X, mov.End.Y)
		tokens[i].LeftFrom = dup.Where
		return &dup
	}
	return nil
}

func boardTokenOf(t *board.BoardToken, health map[string]int, withBlock map[string]bool, onTurn, targeted string) boardToken {
	a := board.AppearanceOf(t.Label)
	footprint := t.Footprint
	if footprint < 1 {
		footprint = 1
	}
	p := boardToken{
		ID: t.ID, Label: t.Label,
		X: t.X, Y: t.Y, Where: Coordinate(t.X, t.Y),
		Footprint:  footprint,
		SizeName:   sizeNameOfToken(t),
		Attackable: t.HasObjectStats() && !t.IsDestroyed(),
		Destroyed:  t.IsDestroyed(),
		Moving:     t.Moving,
		ObjectHp:   objectHpOf(t),
		Monogram:   a.Monogram, Instance: a.Instance, Hue: a.Hue,
		CharacterID: t.CharacterID, Chosen: t.Image, TakesImage: !t.IsCharacter(),
		Hidden:   t.Hidden,
		CameFrom: t.CameFrom,
		IsObject: t.Kind == "object",
	}
	if t.EntryID != nil {
		p.EntryID = *t.EntryID
		p.OnTurn = onTurn != "" && *t.EntryID == onTurn
		p.Targeted = targeted != "" && *t.EntryID == targeted
		if pct, ok := health[*t.EntryID]; ok {
			p.PV = &pct
		}
		p.HasBlock = withBlock[*t.EntryID]
	}
	return p
}

// Coordinate escreve o lugar COM SINAL, que é o número que o servidor guarda.
//
// Num plano sem bordas o "+1" de planilha mente sobre onde a peça está, e é este
// texto que o leitor de tela recebe — sem ele a peça é um disco anônimo.
func Coordinate(x, y int) string { return fmt.Sprintf("%d, %d", x, y) }

// posicaoNoPlano escreve o lugar da coisa em variáveis que o CSS multiplica pelo
// `--quadrado`.
//
// Posição ABSOLUTA e não grade: o `grid-column` exigiria que o plano fosse uma
// grade de N×M trilhas, e uma grade de 280 trilhas custa leiaute a cada remendo
// para colocar meia dúzia de coisas. Com absoluto, o plano é uma caixa e cada
// coisa sabe onde fica.
func posicaoNoPlano(col, lin, footprint int) string {
	return fmt.Sprintf("--col:%d; --lin:%d; --pegada:%d;", col, lin, footprint)
}

// tokenName é o que o leitor de tela recebe: QUEM e ONDE.
func tokenName(p boardToken) string {
	name := p.Label + " em " + p.Where
	// A PARADA PROPOSTA na frase, porque a peça está desenhada nela: sem esta
	// linha o leitor de tela ouviria a peça já no destino e concluiria que o
	// movimento aconteceu.
	if p.LeftFrom != "" {
		name += " — parada proposta, saiu de " + p.LeftFrom
	}
	if p.OnTurn {
		name += " — na vez"
	}
	if p.Hidden {
		name += " — escondida da mesa"
	}
	return name
}

// markerColor traduz a cor guardada para a variável que pinta.
//
// A lista de cores conhecidas vem do `board` e NÃO é escrita aqui: um conjunto
// próprio que não casasse com o da autoridade jogaria TODO marcador no padrão,
// sem estourar nada.
//
// A cor vem do banco, então é dado de cliente: fora da lista ela cai no padrão,
// porque string livre daqui iria direto para o `style`.
func markerColor(c string) string {
	if board.KnownMarkerColor(c) {
		return "var(--marcador-" + c + ")"
	}
	return "var(--marcador-" + board.DefaultMarkerColor() + ")"
}

// ── o MOVIMENTO em curso ─────────────────────────────────────────────────────
//
// O movimento é uma sequência de PARADAS, e não um destino: a pessoa move a peça
// para uma casa e pode mover de novo, contornando o que quiser. Mas nada disso
// precisa de uma lista guardada em lugar nenhum — o CAMINHO PROPOSTO já é o
// acumulado, e a última parada é o último quadrado dele. Acrescentar uma parada
// é estender o caminho; e o alcance sai do fim dele com o que sobrou.
//
// Guardar as paradas num sinal do CLIENTE era a outra opção, e elas sumiriam
// num F5.
