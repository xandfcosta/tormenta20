package sheet

import (
	"context"
	"slices"

	"t20engine/domain/engine"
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
// nada, e não viram fato. Uma condição nas duas listas termina posta, porque o tirar roda primeiro. Ela grava
// os FATOS (`ConditionMarked`, `ConditionCleared`, `WildShapeReverted`) na transação do gesto de quem chama, e
// as mudanças de linha deles é que escrevem nas tabelas.
//
// @example sheet.ChangeConditions(ctx, q, id, []string{"inconsciente", "sangrando"}, nil) // caiu
func ChangeConditions(ctx context.Context, q *sqlcgen.Queries, characterID int64, mark, unmark []string) error {
	if len(mark) == 0 && len(unmark) == 0 {
		return nil
	}
	return decideAndRecord(ctx, q, characterID, func(d *Decision) error { return d.ChangeConditions(mark, unmark) })
}

// ChangeConditions é a mesma regra sobre a decisão do comando: decide os fatos de pôr e tirar, e a forma que a
// Inconsciente reverte, sem gravar.
func (d *Decision) ChangeConditions(mark, unmark []string) error {
	current, err := d.sheet.ActiveConditions()
	if err != nil {
		return err
	}
	// O FATO É SÓ O QUE MUDA: pôr a que já está e tirar a que não está não aconteceram no jogo.
	var facts []characterFact
	for _, condition := range unmark {
		if slices.Contains(current, condition) {
			facts = append(facts, ConditionCleared{Condition: condition})
			current = slices.DeleteFunc(current, func(c string) bool { return c == condition })
		}
	}
	var entered []string
	for _, condition := range mark {
		if !slices.Contains(current, condition) {
			facts = append(facts, ConditionMarked{Condition: condition})
			current = append(current, condition)
			entered = append(entered, condition)
		}
	}
	if engine.IsUnconscious(entered) {
		shape, err := d.sheet.WildShapes()
		if err != nil {
			return err
		}
		if len(shape) > 0 {
			facts = append(facts, WildShapeReverted{})
		}
	}
	return d.add(facts...)
}
