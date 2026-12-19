package accounts

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"t20engine/app"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/secret"
)

// A REDEFINIÇÃO DE SENHA POR LINK.
//
// As duas pontas dela são ANÔNIMAS por necessidade: quem esqueceu a senha não
// consegue autenticar para trocá-la. O que as protege é o token — de uso único,
// vence em 24h, e não diz nada sobre a conta quando é inválido.
//
// O ADMINISTRADOR gera o link e nunca vê nem digita a senha de ninguém.

// ErrBadResetLink cobre as TRÊS formas de um link de redefinição não servir:
// desconhecido, vencido e já gasto — inclusive o gasto que só a transação
// descobre.
//
// As três dizem a mesma coisa a quem clicou, e distinguir contaria a um
// estranho se um token existe.
var ErrBadResetLink = fmt.Errorf("este link não serve mais: %w", app.ErrForbidden)

// ErrUnknownAccount é a conta que não existe mais, ou que foi apagada.
//
// Ela é separada do erro comum para quem CHAMA decidir o que dizer: a tela da
// administração desenha um aviso, e uma rota JSON responderia 404. O caso de uso
// não sabe qual é o transporte, e é esse o ponto.
var ErrUnknownAccount = fmt.Errorf("esta conta não existe: %w", app.ErrNotFound)

// passwordResetTTL é curto contra os sete dias do convite, e a diferença é de
// RISCO: o convite abre uma conta que ainda não existe, este abre uma que já
// existe e tem fichas dentro. Um link esquecido numa conversa vale mais para um
// estranho.
const passwordResetTTL = 24 * time.Hour

// MintReset cunha o link de uso único que o administrador entrega em mãos.
//
// Ele confere que a conta entra ANTES de abrir a transação, que só escreve a linha: um link apontando para uma
// conta apagada só falharia no clique de quem o recebeu, e aí já teria sido entregue.
func (c Commands) MintReset(ctx context.Context, accountID, createdBy int64) (sqlcgen.PasswordReset, error) {
	if _, err := c.gestureTx.Queries(ctx).ActiveUserByID(ctx, accountID); err != nil {
		return sqlcgen.PasswordReset{}, ErrUnknownAccount
	}
	token, err := secret.Token()
	if err != nil {
		return sqlcgen.PasswordReset{}, err
	}
	var link sqlcgen.PasswordReset
	err = c.gestureTx.Do(ctx, "cunhar o link de redefinição", func(ctx context.Context) error {
		now := time.Now()
		link, err = c.gestureTx.Queries(ctx).CreatePasswordReset(ctx, sqlcgen.CreatePasswordResetParams{
			Token:     token,
			Userid:    accountID,
			Createdby: createdBy,
			Createdat: dbvalue.IsoAt(now),
			Expiresat: dbvalue.IsoAt(now.Add(passwordResetTTL)),
		})
		if err != nil {
			return fmt.Errorf("cunhar o link de redefinição da conta %d: %w", accountID, err)
		}
		return nil
	})
	if err != nil {
		return sqlcgen.PasswordReset{}, err
	}
	return link, nil
}

// ResetOwner é de quem é a conta que este link redefine.
//
// Ela junta as duas perguntas que a tela faz — o link vale? de quem é? —
// porque repartidas a cena carregaria a linha do banco no meio só para ter o id
// do dono. O que interessa à tela é o E-MAIL, para quem clicou saber que está
// mudando a conta certa.
func (r Reads) ResetOwner(ctx context.Context, token string) (string, error) {
	q := r.gestureTx.Queries(ctx)
	link, ok := usableReset(ctx, q, token)
	if !ok {
		return "", ErrBadResetLink
	}
	user, err := q.ActiveUserByID(ctx, link.Userid)
	if err != nil {
		return "", ErrBadResetLink
	}
	return user.Email, nil
}

// ApplyReset troca a senha e GASTA o link na mesma transação.
//
// O gasto é CONDICIONAL: duas pessoas correndo o mesmo link não podem as duas
// escolher a senha da conta. Quem perde recebe a mesma recusa de um link
// vencido.
//
// O link e a conta se conferem antes da transação, e antes do bcrypt, que leva tempo: o link que não serve é recusado
// sem pagar o hash. Quem decide a corrida é o gasto condicional, dentro da transação, que só grava (ADR 0014); a
// conta apagada entre a conferência e a gravação recebe a senha nova e continua sem entrar.
func (c Commands) ApplyReset(ctx context.Context, token, password string) error {
	q := c.gestureTx.Queries(ctx)
	link, ok := usableReset(ctx, q, token)
	if !ok {
		return ErrBadResetLink
	}
	if _, err := q.ActiveUserByID(ctx, link.Userid); err != nil {
		return ErrBadResetLink
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return fmt.Errorf("gerar o hash da senha: %w", err)
	}
	return c.gestureTx.Do(ctx, "redefinir a senha", func(ctx context.Context) error {
		q := c.gestureTx.Queries(ctx)
		now := dbvalue.NowISO()
		spent, err := q.SpendPasswordReset(ctx, sqlcgen.SpendPasswordResetParams{
			Usedat: dbvalue.NullString(&now), ID: link.ID,
		})
		if err != nil {
			return fmt.Errorf("gastar o link %d: %w", link.ID, err)
		}
		if spent == 0 {
			return ErrBadResetLink
		}
		if err := q.UpdateUserPassword(ctx, sqlcgen.UpdateUserPasswordParams{
			Passwordhash: string(hash), Updatedat: now, ID: link.Userid,
		}); err != nil {
			return fmt.Errorf("gravar a senha da conta %d: %w", link.Userid, err)
		}
		return nil
	})
}

// usableReset carrega um link que ainda pode ser gasto: ele existe, ninguém o usou, e não venceu. `q` é o caderno de
// leitura: dentro do comando quem decide é o gasto condicional (`SpendPasswordReset`).
func usableReset(ctx context.Context, q *sqlcgen.Queries, token string) (sqlcgen.PasswordReset, bool) {
	if token == "" {
		return sqlcgen.PasswordReset{}, false
	}
	link, err := q.GetPasswordReset(ctx, token)
	if err != nil || link.Usedat.Valid {
		return sqlcgen.PasswordReset{}, false
	}
	wins, err := time.Parse(dbvalue.IsoLayout, link.Expiresat)
	if err != nil || time.Now().UTC().After(wins) {
		return sqlcgen.PasswordReset{}, false
	}
	return link, true
}
