package sheetui

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/a-h/templ"

	"t20engine/app"
	"t20engine/app/character"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/events"
	"t20engine/infra/journal"
	"t20engine/serve/web/ui"
)

// A PORTA da FICHA. A cena é a maior do app, e a porta não: as sete abas leem o
// mesmo personagem e escrevem na mesma linha.
//
// **Ela ENCOLHEU muito na ALE-347**, e o mecanismo é o que vale para a próxima
// cena: os gestos da ficha viraram `character.Plays` e SAÍRAM da porta, em vez
// de ganharem um adaptador novo. Aqui estava a CONTAGEM de antes e depois, e
// ela já tinha virado mentira sem ninguém mexer nesta linha — um método novo
// não passa por aqui. O número é do `grep`; o que fica escrito é o mecanismo. O `app/` está abaixo
// desta cena, então ela o importa direto e recebe o caso de uso por parâmetro —
// ver o `Scene` no fim deste arquivo.
//
// O que sobra aqui é o que só o HOSPEDEIRO sabe: o banco, o motor primado, quem
// está pedindo, o aviso à Mesa e a casca da página.
//
// O pacote se chama `sheetui` e não `sheet` porque `sheet` já é a FORMA do dado,
// e esta cena a lê em vinte arquivos — com o mesmo nome, cada um precisaria de
// um apelido no import.
type Deps interface {
	// GestureTx é a transação do gesto: o comando abre o gesto por ela (`Do`), e a leitura pede a ela o caderno
	// (`Queries`), que é o do gesto aberto quando há um — o que se lê no meio do gesto tem de ver o que ele acabou
	// de gravar — e o do pool de leitura fora de comando. O `*sql.DB` continua sem atravessar.
	GestureTx() journal.GestureTx
	// Catalogs é o motor primado, para computar a ficha.
	Catalogs() *engine.Catalogs
	// CurrentUserID é quem está pedindo, pelo ID e não pelo usuário inteiro.
	CurrentUserID(r *http.Request) int64
	// LoadCharacter monta o agregado pelas TABELAS, para a página desenhar. Só a página o chama: o comando decide,
	// e decide pelo `LoadRebuilt` (ver o `TestNoSheetCommandDecidesOnTheTables`).
	LoadCharacter(ctx context.Context, row sqlcgen.Character) (sheet.CharacterDTO, error)
	// LoadRebuilt monta o agregado pela ficha refeita da linha do tempo, que é o que o comando decide.
	LoadRebuilt(ctx context.Context, row sqlcgen.Character) (sheet.CharacterDTO, error)
	// CharacterChanged avisa a MESA que esta ficha mexeu, e é chamada num lugar
	// só — o funil dos comandos. Passam trinta mutações por ali, e a linha
	// esquecida numa delas seria uma ficha que não atualiza só naquele gesto.
	CharacterChanged(ctx context.Context, characterID int64)
	// Bus e LiveStreamsClosing são do fluxo ao vivo da ficha solta (`sheetLive`): o aviso de que a ficha
	// mudou, e a deixa de que o processo vai encerrar.
	Bus() *events.Bus
	LiveStreamsClosing() <-chan struct{}
	// O TURNO DA MESA, para um gesto que sai da ficha (p233). São DUAS porque
	// quem precisa RECUSAR pergunta antes de aplicar, e cobra depois de o gesto
	// ter saído — cobrar antes tiraria a ação de alguém por uma magia que a
	// regra seguinte recusou.
	//
	// Elas entram na porta porque a ficha NÃO CONHECE a mesa e não deve
	// conhecer: quem sabe em que sessão este personagem está é o hospedeiro. A
	// cena diz o que o gesto custa; onde isso é cobrado é de quem cumpre a
	// porta. Fora de uma cena de ação nenhuma das duas cobra nem recusa.
	ActionFitsOnTurn(ctx context.Context, characterID int64, cost engine.ActionCost) error
	SpendActionOnTurn(ctx context.Context, characterID int64, cost engine.ActionCost) error
	// MovementFitsOnTurn e GiveMovementOnTurn são o par de cima para o gesto que DÁ uma ação de movimento a mais
	// no turno (a ajuda do escudeiro, p54): a pergunta antes do PM, e a ação acesa depois.
	MovementFitsOnTurn(ctx context.Context, characterID int64) error
	GiveMovementOnTurn(ctx context.Context, characterID int64) error
	// SpellActionFitsOnTurn e SpendSpellActionOnTurn são as duas acima para a ação da magia (ver GLOSSARY, **ação
	// da magia**), que também pode ser "uma vez por turno": a marca `onceKey` já gasta na vez recusa com
	// `refusal`, e gastar registra a marca junto da ação. Marca vazia é o par de cima.
	SpellActionFitsOnTurn(ctx context.Context, characterID int64, cost engine.ActionCost, onceKey, refusal string) error
	SpendSpellActionOnTurn(ctx context.Context, characterID int64, cost engine.ActionCost, onceKey, refusal string) error
	// PublishSkillTest põe um teste rolado na MESA onde este personagem está
	// (p220-221), e entra na porta pela mesma razão das duas acima: a ficha sabe
	// QUAL perícia e QUAL foi a conta, e quem sabe em que sessão o personagem
	// está é o hospedeiro.
	//
	// FORA DE UMA SESSÃO ela não faz nada e não é erro: a ficha aberta sozinha
	// continua rolando o dado e mostrando o número a quem está olhando — o que
	// não existe é a mesa para onde publicar. Recusar aqui transformaria "você
	// não está numa sessão" num defeito do gesto.
	PublishSkillTest(ctx context.Context, characterID int64, skill string,
		test engine.SkillTest, byHand bool) error
	// PublishSpellCast põe a magia conjurada com o dado dela na MESA onde este personagem está (ver GLOSSARY,
	// **dado da magia**), pela razão do `PublishSkillTest`: fora de uma sessão ela não faz nada e não é erro — a
	// magia conjurada sozinha cobrou o PM e rolou, e o que não existe é a mesa para onde publicar.
	//
	// ESTA E AS TRÊS DE BAIXO CONFEREM QUEM PEDE (ADR 0017): `who` que não alcança a ficha é `app.ErrForbidden`,
	// antes de qualquer leitura da mesa. O golpe sai em nome do dono da ficha, e a conferência não pode depender
	// de o chamador ter lembrado dela.
	PublishSpellCast(ctx context.Context, who app.Caller, characterID int64, cast character.SpellCast) error
	// ProposeStrikeOnTable leva o golpe — ou a MANOBRA — rolado na superfície
	// Ações para a mesa onde este personagem está (p233-234), e ele entra na
	// porta pela mesma razão do `PublishSkillTest`: a ficha sabe COM O QUE se
	// ataca e CONTRA QUEM, e quem sabe em que sessão o personagem está é o
	// hospedeiro.
	//
	// FORA DE UMA SESSÃO ela RECUSA, e aqui está a diferença para o teste de
	// perícia: um teste rolado sozinho ainda mostra um número a quem está
	// olhando, mas um ataque sem mesa não tem alvo, não tem vez e não tem onde
	// pousar o provisório. Nada para fazer em silêncio seria o botão não
	// funcionar.
	ProposeStrikeOnTable(ctx context.Context, who app.Caller, characterID int64, strike ActionStrike) error
	// FireBlastOnTable põe na mesa o que um encanto dispara em vez do golpe — a bola de fogo da Flamejante
	// (p335) —, contra o alvo da vez. Fora de uma sessão ela RECUSA, pela razão do golpe: sem mesa não há
	// alvo, nem vez, nem onde a mesa leia o que caiu.
	FireBlastOnTable(ctx context.Context, who app.Caller, characterID int64, targetEntryID string, blast character.Blast) error
	// AimOnTable é o gesto de Mirar (p234) do personagem que está na vez.
	// alsoSwitches é o interruptor que o gesto liga junto, ou vazio (a Mira Apurada, p128).
	AimOnTable(ctx context.Context, who app.Caller, characterID int64, targetEntryID, alsoSwitches string) error
	// HasAttackInProgress diz se o personagem propôs um ataque que ainda não acabou
	// em alguma mesa aberta. A mesa é o único lugar que sabe disso.
	HasAttackInProgress(ctx context.Context, characterID int64) (bool, error)
	// As ESCRITAS, uma por gesto: a cena decide QUANDO, o hospedeiro sabe COMO.
	// WritePage é a montagem da casca.
	WritePage(w http.ResponseWriter, r *http.Request, status int, p ui.Page, body templ.Component)
}

// Scene é a cena montada com as dependências dela.
type Scene struct {
	deps Deps
	// plays são os GESTOS da ficha, e chegam por parâmetro e não pela porta: o
	// `app/character` está ABAIXO desta cena, então ela o importa direto e não
	// há ciclo para desviar com uma interface. É o mesmo desenho que a forja
	// tem com o `character.Births`.
	plays character.Plays
	// commands são os comandos da ficha que já são o caso de uso inteiro (ADR 0017): a rota os chama sem abrir
	// transação, e eles conferem quem pede, decidem e gravam. Os gestos que ainda não migraram ficam no `plays`.
	commands character.Commands
	// reads são as leituras da ficha que o comando também usa: quem alcança a ficha, e quem a mestra.
	reads character.Reads
	// log recebe o que a cena não pode deixar passar calado: os sinais que um gesto mandou e não se leram
	// (`sheetSignals`).
	log *slog.Logger
}

func New(
	d Deps, gestures character.Plays, commands character.Commands, reads character.Reads, log *slog.Logger,
) Scene {
	return Scene{deps: d, plays: gestures, commands: commands, reads: reads, log: log}
}

// SpellHand é a mão de uma magia na manobra: o nome e o bônus, já com a perícia de quem conjurou.
type SpellHand struct {
	Name  string
	Bonus int
}

// ActionStrike é o gesto de combate que saiu da superfície Ações.
//
// Ele é um struct e não quatro parâmetros porque três dos campos são opcionais
// entre si — manobra OU golpe, e a arma só importa no segundo —, e uma
// assinatura de quatro posições faz o chamador contar vírgulas.
//
// O ATACANTE NÃO ESTÁ AQUI: quem ataca é a VEZ, e quem a resolve é o
// hospedeiro, contra o banco (p231). Um campo de atacante nesta estrutura seria
// o cliente escolhendo de quem é o turno.
type ActionStrike struct {
	// ExtraStrike é o ataque extra da arma natural `Weapon` (p25).
	ExtraStrike bool
	// ExtraPower é o poder que paga o extra — o Ataque Extra, o Golpe Relâmpago (ALE-651) —, e Impulsive o
	// Golpe Imprudente ligado nele (p77). Vazio é o extra da arma natural ou do estilo.
	ExtraPower string
	Impulsive  bool
	// TakesFollowUp é o poder da manobra em seguida que este gesto faz, aberta pela decisão do mestre (ALE-659).
	TakesFollowUp string
	// TargetEntryID é a linha da FILA mirada, e ela vem do sinal que a barra da
	// Mesa escreve.
	TargetEntryID string
	// Weapon é qual das empunhadas, por índice. Zero é a primeira.
	Weapon int
	// OtherUse pede o outro jeito de usar essa arma: arremessar, ou bater com a azagaia.
	OtherUse bool
	// Maneuver é uma das cinco da p234 quando o gesto é manobra. Vazio é golpe.
	Maneuver string
	// Hand é a mão de uma magia que faz a manobra no lugar da arma, com o que ela soma ao d20 (a Mão Poderosa de
	// Talude, p198); nil no resto.
	Hand *SpellHand
	// Boost é o impulso de PM pedido para este golpe; o poder vazio é sem.
	Boost engine.BoostChoice
	// Dose é a dose escolhida na linha da arma; vazio é a mais antiga.
	Dose string
	// Charge é a investida que leva ao golpe (`engine.ChargePlain`,
	// `engine.ChargeReckless`); vazio é golpe parado.
	Charge string
}
