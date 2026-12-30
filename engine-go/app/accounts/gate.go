package accounts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"t20engine/app"
	"t20engine/domain/account"
	"t20engine/infra/config"
	"t20engine/infra/db"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
	"t20engine/infra/secret"
	"t20engine/infra/wire"
)

// AS RECUSAS DA PORTA, e elas são EXPORTADAS.
//
// Era o contrário: os sentinelas moravam no `serve/api` e a cena não podia
// lê-los — a porta dela dizia, por escrito, que isso seria "alcance que a
// divisão existe para cortar" —, então o adaptador os traduzia num vocabulário
// que a cena declarava só para atravessar a fronteira. Com as recusas aqui, no
// `app/`, quem está ACIMA pode lê-las e o tipo do meio deixa de existir
// (ALE-349, e é a mesma coisa que a ALE-348 fez com a recusa de sentar à mesa).
var (
	// ErrBadCredentials é a ÚNICA resposta para "não existe essa conta" e "senha
	// errada": distinguir as duas entrega a um chamador anônimo um jeito de
	// enumerar quem tem conta aqui.
	ErrBadCredentials = fmt.Errorf("e-mail ou senha não conferem: %w", app.ErrForbidden)
	// ErrEmailTaken é o endereço que já tem conta.
	ErrEmailTaken = fmt.Errorf("este e-mail já tem conta: %w", app.ErrRefused)
	// ErrBadInvite cobre desconhecido, vencido e REVOGADO do mesmo jeito. Os três
	// pedem a mesma coisa de quem está do outro lado: um convite novo.
	ErrBadInvite = fmt.Errorf("este convite não serve: %w", app.ErrForbidden)
)

// accountInviteTTL é curto de propósito: o link passa de mão em mão na mesa e
// não por e-mail, então uma semana é generosa — e um link esquecido num
// histórico de conversa, que abriria quantas contas quisessem, para de funcionar.
const accountInviteTTL = 7 * 24 * time.Hour

// bcryptCost é o custo do hash de senha.
//
// Doze é a decisão de segurança do servidor, e ela mora com a regra e não com o
// formulário — ver o `doc.go` do pacote.
const bcryptCost = 12

const sessionTTL = 7 * 24 * time.Hour

// Commands são os comandos das contas: cadastrar, cunhar e derrubar convite, redefinir a senha, apagar e
// restaurar. Cada um roda numa transação (`journal.GestureTx.Do`) e lê dentro dela o que decide.
//
// As contas não têm fato (ADR 0004): o hash da senha e o token do convite não se apagam do diário.
type Commands struct {
	gestureTx journal.GestureTx
	cfg       config.Config
	handOver  CampaignsHandOver
	// pictureKept avisa que uma imagem entrou numa conta, para as versões dela serem feitas.
	pictureKept func()
}

// CampaignsHandOver é como a conta pede à campanha que passe as campanhas de um dono a outro: quais são, lido antes
// da transação (`campaign.Reads.CampaignsOwnedBy`), e a passagem, gravada dentro do comando aberto
// (`campaign.Commands.HandOverCampaigns`). É a campanha quem grava, na linha do tempo dela; a conta só pede, e não
// conhece a campanha.
type CampaignsHandOver struct {
	OwnedBy func(ctx context.Context, owner int64) ([]int64, error)
	Give    func(ctx context.Context, campaignIDs []int64, toOwner int64) error
}

func NewCommands(gestureTx journal.GestureTx, cfg config.Config, handOver CampaignsHandOver, pictureKept func()) Commands {
	return Commands{gestureTx: gestureTx, cfg: cfg, handOver: handOver, pictureKept: pictureKept}
}

// Reads são as leituras das contas: entrar, o convite aberto, o dono do link de redefinição, e a sessão que sai de
// entrar. Elas leem pelo pool de leitura, fora de comando.
type Reads struct {
	gestureTx journal.GestureTx
	cfg       config.Config
}

func NewReads(gestureTx journal.GestureTx, cfg config.Config) Reads {
	return Reads{gestureTx: gestureTx, cfg: cfg}
}

// SessionTTL é quanto dura a sessão, para quem monta o biscoito.
//
// O biscoito é do TRANSPORTE — quem sabe o que é `Secure` e `SameSite` é quem
// responde HTTP —, mas quanto ele dura é a mesma decisão que assina o token.
// Dois números separados divergiriam, e o sintoma seria uma sessão que o
// navegador esquece antes de o servidor recusar.
func (r Reads) SessionTTL() time.Duration { return sessionTTL }

// Authenticate é a REGRA por trás do login.
//
// Os DOIS caminhos respondem o mesmo erro. Rodar a comparação do bcrypt mesmo
// com e-mail desconhecido seria o próximo degrau: hoje ela não roda, e isso é
// um oráculo de tempo.
func (r Reads) Authenticate(ctx context.Context, email, password string) (sqlcgen.User, error) {
	user, err := r.gestureTx.Queries(ctx).ActiveUserByEmail(ctx, wire.NormalizeEmail(email))
	if err != nil {
		return sqlcgen.User{}, ErrBadCredentials
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Passwordhash), []byte(password)) != nil {
		return sqlcgen.User{}, ErrBadCredentials
	}
	return user, nil
}

// Register é a REGRA por trás do cadastro: resolve o convite que este endereço
// tem de apresentar, gera o hash e escreve a linha.
func (c Commands) Register(ctx context.Context, body account.RegisterBody) (sqlcgen.User, error) {
	// A NORMALIZAÇÃO é da regra, e não de quem a chama: uma garantia que mora no
	// transporte é uma garantia que o próximo transporte esquece. O `IsAdmin` do
	// `ADMIN_EMAILS` já compara normalizado, então um chamador que esquecesse a
	// linha escreveria `DONO@` como uma SEGUNDA linha em `users`, sem colidir
	// com `dono@` e com direito a dispensar convite: dois administradores onde
	// só cabe um. É idempotente para quem já normaliza.
	body.Email = wire.NormalizeEmail(body.Email)
	invite, err := c.registrationInvite(ctx, body.Email, body.InviteToken)
	if err != nil {
		return sqlcgen.User{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcryptCost)
	if err != nil {
		return sqlcgen.User{}, fmt.Errorf("gerar o hash da senha: %w", err)
	}
	now := dbvalue.NowISO()
	return c.createUser(ctx, sqlcgen.CreateUserParams{
		Email:        body.Email,
		Name:         dbvalue.NullString(body.Name),
		Passwordhash: string(hash),
		Createdat:    now,
		Updatedat:    now,
	}, invite)
}

// RotateInvite cunha o link que abre contas e derruba os que estavam abertos.
//
// Ele é pedido por DUAS telas — a administração e o hub —, e é por isso que o
// prazo mora aqui: com a conta de validade dentro de um manipulador HTTP, a
// segunda tela só teria duas saídas, chamar a própria rota por dentro ou copiar
// a conta.
//
// Derrubar é a metade que protege: o link serve para várias contas, então gerar
// outro é como se corta quem ainda tem o endereço antigo na mão.
func (c Commands) RotateInvite(ctx context.Context, createdBy int64) (sqlcgen.AccountInviteLink, error) {
	token, err := secret.Token()
	if err != nil {
		return sqlcgen.AccountInviteLink{}, err
	}
	var invite sqlcgen.AccountInviteLink
	err = c.gestureTx.Do(ctx, "cunhar o convite", func(ctx context.Context) error {
		q := c.gestureTx.Queries(ctx)
		now := time.Now()
		if err := q.RevokeOpenAccountInvites(ctx, sql.NullString{String: dbvalue.IsoAt(now), Valid: true}); err != nil {
			return fmt.Errorf("derrubar os convites abertos: %w", err)
		}
		created, err := q.CreateAccountInvite(ctx, sqlcgen.CreateAccountInviteParams{
			Token:     token,
			Createdby: createdBy,
			Createdat: dbvalue.IsoAt(now),
			Expiresat: dbvalue.IsoAt(now.Add(accountInviteTTL)),
		})
		if err != nil {
			return fmt.Errorf("cunhar o convite: %w", err)
		}
		invite = created
		return nil
	})
	if err != nil {
		return sqlcgen.AccountInviteLink{}, err
	}
	return invite, nil
}

// OpenInviteToken é o token do link aberto mais novo, ou "" quando não há nenhum.
//
// Vazio é estado NORMAL: o diálogo oferece gerar um. Pode haver mais de um aberto
// só entre os convites anteriores à regra de um link por vez, e a administração
// lista todos para revogar.
func (r Reads) OpenInviteToken(ctx context.Context) (string, error) {
	open, err := r.gestureTx.Queries(ctx).ListOpenAccountInvites(ctx, dbvalue.NowISO())
	if err != nil {
		return "", fmt.Errorf("ler os convites abertos: %w", err)
	}
	if len(open) == 0 {
		return "", nil
	}
	return open[0].Token, nil
}

// ErrInviteNotOpen diz que o convite já foi revogado.
var ErrInviteNotOpen = errors.New("o convite não está mais aberto")

// RevokeInvite derruba um convite aberto: quem já recebeu o link deixa de conseguir
// entrar por ele. A linha fica, porque ela sustenta o registro de quem entrou.
func (c Commands) RevokeInvite(ctx context.Context, id int64) error {
	return c.gestureTx.Do(ctx, "revogar o convite", func(ctx context.Context) error {
		revoked, err := c.gestureTx.Queries(ctx).RevokeAccountInvite(ctx, sqlcgen.RevokeAccountInviteParams{
			Now: sql.NullString{String: dbvalue.NowISO(), Valid: true}, ID: id,
		})
		if err != nil {
			return fmt.Errorf("revogar o convite %d: %w", id, err)
		}
		if revoked == 0 {
			return ErrInviteNotOpen
		}
		return nil
	})
}

// registrationInvite resolve o convite que este cadastro tem de apresentar.
//
// Os endereços do `ADMIN_EMAILS` são a exceção, e a única: o dono precisa
// conseguir criar a própria conta numa máquina nova, e "quem se cadastra
// primeiro ganha a coroa" entregaria isso a quem abrisse a página antes.
func (c Commands) registrationInvite(
	ctx context.Context, email, token string,
) (*sqlcgen.AccountInviteLink, error) {
	if c.cfg.IsAdmin(email) {
		return nil, nil
	}
	invite, ok := usableInviteIn(ctx, c.gestureTx.Queries(ctx), token)
	if !ok {
		return nil, ErrBadInvite
	}
	return &invite, nil
}

// usableInviteIn carrega um convite que ainda abre conta: ele existe, ninguém o revogou, e não venceu. `q` é o
// caderno de quem pergunta, sempre o de leitura: dentro do cadastro quem confere de novo é a gravação do uso (ver
// `createUser`).
func usableInviteIn(ctx context.Context, q *sqlcgen.Queries, token string) (sqlcgen.AccountInviteLink, bool) {
	if token == "" {
		return sqlcgen.AccountInviteLink{}, false
	}
	invite, err := q.GetAccountInvite(ctx, token)
	if err != nil || invite.Revokedat.Valid {
		return sqlcgen.AccountInviteLink{}, false
	}
	wins, err := time.Parse(dbvalue.IsoLayout, invite.Expiresat)
	if err != nil || time.Now().UTC().After(wins) {
		return sqlcgen.AccountInviteLink{}, false
	}
	return invite, true
}

// createUser insere a conta e, quando o cadastro veio de um convite, registra por
// onde ela entrou na MESMA transação: conta e registro existem juntos ou não
// existem.
//
// O CONVITE SE CONFERE DE NOVO NA GRAVAÇÃO DO USO. A primeira checagem vem antes do bcrypt, que leva tempo, e fora
// da transação: o mestre que gera outro link nesse intervalo derruba o que o jogador tem na mão, e sem a segunda a
// conta nasceria pelo link revogado. A segunda não é uma releitura — a transação só grava (ADR 0014) —, e sim o
// próprio `RecordAccountInviteUse`, que só insere pelo convite aberto e não vencido: zero linhas desfaz a conta.
//
// `invite` é nulo quando um endereço de `ADMIN_EMAILS` cria a própria conta.
func (c Commands) createUser(
	ctx context.Context, params sqlcgen.CreateUserParams, invite *sqlcgen.AccountInviteLink,
) (sqlcgen.User, error) {
	var user sqlcgen.User
	err := c.gestureTx.Do(ctx, "cadastrar a conta", func(ctx context.Context) error {
		q := c.gestureTx.Queries(ctx)
		created, err := q.CreateUser(ctx, params)
		if db.IsUniqueViolation(err) {
			return ErrEmailTaken
		}
		if err != nil {
			return fmt.Errorf("gravar a conta de %q: %w", params.Email, err)
		}
		user = created
		if invite != nil {
			recorded, err := q.RecordAccountInviteUse(ctx, sqlcgen.RecordAccountInviteUseParams{
				LinkID: invite.ID, UserID: created.ID, UsedAt: dbvalue.NowISO(),
			})
			if err != nil {
				return fmt.Errorf("registrar a entrada pelo convite %d: %w", invite.ID, err)
			}
			if recorded == 0 {
				return ErrBadInvite
			}
		}
		return nil
	})
	if err != nil {
		return sqlcgen.User{}, err
	}
	return user, nil
}

// SignSession assina o JWT de uma sessão.
//
// Ela devolve o TOKEN e não escreve biscoito nenhum: pôr o cookie é do
// transporte, e a versão que morava no `serve/api` recebia um
// `http.ResponseWriter` e chegava a escrever um 500 lá dentro.
//
// O `sub` é um NÚMERO e não uma string, que é a forma que o `UserOfSession`
// espera.
func (r Reads) SignSession(user sqlcgen.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":   user.ID,
		"email": user.Email,
		"iat":   time.Now().Unix(),
		"exp":   time.Now().Add(parseExpiry(r.cfg.JWTExpiresIn)).Unix(),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(r.cfg.JWTSecret))
	if err != nil {
		return "", fmt.Errorf("assinar a sessão de %d: %w", user.ID, err)
	}
	return signed, nil
}

// UserOfSession confere a assinatura HS256 e a expiração, e devolve o id do
// usuário (`sub`).
func (r Reads) UserOfSession(token string) (int64, error) {
	tok, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de assinatura inesperado")
		}
		return []byte(r.cfg.JWTSecret), nil
	})
	if err != nil || !tok.Valid {
		return 0, fmt.Errorf("sessão inválida: %w", app.ErrForbidden)
	}
	claims, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return 0, fmt.Errorf("sessão sem reivindicações: %w", app.ErrForbidden)
	}
	// O JSON decodifica número como `float64`.
	sub, ok := claims["sub"].(float64)
	if !ok {
		return 0, fmt.Errorf("sessão sem dono: %w", app.ErrForbidden)
	}
	return int64(sub), nil
}

// parseExpiry lê as formas de `JWT_EXPIRES_IN` que esta configuração aceita
// ("7d", "12h", "30m"). Cai em sete dias no que não reconhecer.
func parseExpiry(s string) time.Duration {
	if s == "" {
		return sessionTTL
	}
	unit := s[len(s)-1]
	n, err := strconv.ParseInt(s[:len(s)-1], 10, 64)
	if err != nil {
		return sessionTTL
	}
	switch unit {
	case 'd':
		return time.Duration(n) * 24 * time.Hour
	case 'h':
		return time.Duration(n) * time.Hour
	case 'm':
		return time.Duration(n) * time.Minute
	default:
		return sessionTTL
	}
}
