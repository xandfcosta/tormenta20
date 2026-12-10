package sheet

import (
	"context"
	"fmt"

	"t20engine/domain/engine"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// ChangeConditions põe e tira condições da ficha, e é o ÚNICO caminho de escrita delas (o
// `TestEveryConditionWriteGoesThroughTheFunnel` o prende).
//
// Ele existe pelo que uma condição DESFAZ ao entrar, e não pela gravação: "você reverte à forma normal
// se ficar inconsciente ou morrer" (p63). A Inconsciente chega por várias portas — o dano que zera os PV,
// a mão do jogador na ficha, a do mestre na Mesa, a API —, e uma regra escrita em cada uma seria
// esquecida na próxima. Morrer de pé também liga a Inconsciente (p236), então ela basta.
//
// A forma não volta quando a condição sai: o livro diz que ela REVERTE, e voltar é transformar de novo,
// pagando o PM. Por isso quem reverte é a Inconsciente que ENTRA, e não a que já estava gravada.
//
// A interface é PÔR e TIRAR, e não o conjunto inteiro: com uma linha por condição, cada uma é um INSERT ou
// um DELETE, e quem chama não precisa ler a lista para regravá-la — a leitura solta, fora da transação, é
// o que perdia um gesto quando dois chegavam juntos. Pôr a que já está e tirar a que não está não fazem
// nada. Uma condição nas duas listas termina posta, porque o tirar roda primeiro. A transação é de quem
// chama, porque cada porta já tem a dela (ou nenhuma).
//
// @example sheet.ChangeConditions(ctx, q, id, []string{"inconsciente", "sangrando"}, nil) // caiu
func ChangeConditions(ctx context.Context, q *sqlcgen.Queries, characterID int64, mark, unmark []string) error {
	if len(mark) == 0 && len(unmark) == 0 {
		return nil
	}
	for _, condition := range unmark {
		if err := q.RemoveCharacterActiveCondition(ctx, sqlcgen.RemoveCharacterActiveConditionParams{
			Characterid: characterID, Conditionid: condition,
		}); err != nil {
			return fmt.Errorf("tirar a condição %q da ficha %d: %w", condition, characterID, err)
		}
	}
	for _, condition := range mark {
		if err := q.AddCharacterActiveCondition(ctx, sqlcgen.AddCharacterActiveConditionParams{
			Characterid: characterID, Conditionid: condition,
		}); err != nil {
			return fmt.Errorf("pôr a condição %q na ficha %d: %w", condition, characterID, err)
		}
	}
	// O updatedAt É a versão da ficha: a ficha embutida e a fila da Mesa se renovam por ele.
	if err := q.TouchCharacter(ctx, sqlcgen.TouchCharacterParams{UpdatedAt: dbvalue.NowISO(), ID: characterID}); err != nil {
		return fmt.Errorf("carimbar a ficha %d depois das condições: %w", characterID, err)
	}
	if !engine.IsUnconscious(mark) {
		return nil
	}
	if err := q.ClearCharacterWildShape(ctx, characterID); err != nil {
		return fmt.Errorf("reverter a forma selvagem da ficha %d, que caiu inconsciente: %w", characterID, err)
	}
	return nil
}
