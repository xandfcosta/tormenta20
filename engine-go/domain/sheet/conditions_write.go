package sheet

import (
	"context"
	"fmt"

	"t20engine/domain/engine"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// SaveConditions grava as condições da ficha, e é o ÚNICO caminho de escrita delas (o
// `TestEveryConditionWriteGoesThroughTheFunnel` o prende).
//
// Ele existe pelo que uma condição DESFAZ ao entrar, e não pela gravação: "você reverte à forma normal
// se ficar inconsciente ou morrer" (p63). A Inconsciente chega por várias portas — o dano que zera os PV,
// a mão do jogador na ficha, a do mestre na Mesa, a API —, e uma regra escrita em cada uma seria
// esquecida na próxima. Morrer de pé também liga a Inconsciente (p236), então ela basta.
//
// A forma não volta quando a condição sai: o livro diz que ela REVERTE, e voltar é transformar de novo,
// pagando o PM. A transação é de quem chama, porque cada porta já tem a dela (ou nenhuma).
//
// @example sheet.SaveConditions(ctx, q, id, []string{"inconsciente", "sangrando"})
func SaveConditions(ctx context.Context, q *sqlcgen.Queries, characterID int64, conditions []string) error {
	// A lista inteira é REESCRITA, e não comparada com a gravada: quem chama já decidiu o conjunto, e
	// apagar e inserir dá o mesmo resultado para qualquer diferença entre os dois.
	if err := q.ClearCharacterActiveConditions(ctx, characterID); err != nil {
		return fmt.Errorf("apagar as condições da ficha %d: %w", characterID, err)
	}
	for _, condition := range conditions {
		if err := q.AddCharacterActiveCondition(ctx, sqlcgen.AddCharacterActiveConditionParams{
			Characterid: characterID, Conditionid: condition,
		}); err != nil {
			return fmt.Errorf("gravar a condição %q da ficha %d: %w", condition, characterID, err)
		}
	}
	// O updatedAt É a versão da ficha: a ficha embutida e a fila da Mesa se renovam por ele.
	if err := q.TouchCharacter(ctx, sqlcgen.TouchCharacterParams{UpdatedAt: dbvalue.NowISO(), ID: characterID}); err != nil {
		return fmt.Errorf("carimbar a ficha %d depois das condições: %w", characterID, err)
	}
	if !engine.IsUnconscious(conditions) {
		return nil
	}
	if err := q.ClearCharacterWildShape(ctx, characterID); err != nil {
		return fmt.Errorf("reverter a forma selvagem da ficha %d, que caiu inconsciente: %w", characterID, err)
	}
	return nil
}
