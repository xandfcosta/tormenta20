package character

import (
	"context"
	"fmt"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// AS PERÍCIAS E AS PROFICIÊNCIAS DA FICHA.
//
// Daqui saem os gestos. O que depende da linha gravada — o treino invertido, a
// recusa de apagar uma perícia do livro — é decidido pelos decisores do
// `domain/sheet` (`expertise_facts.go`), junto do fato. Aqui fica a regra que
// não lê a ficha: o nome inventado que é o de uma do livro, o atributo que não
// existe, e as proficiências.

// ToggleTraining liga ou desliga o treino de UMA perícia; quem lê o estado e
// inverte é o decisor (`sheet.ToggleExpertiseTraining`).
func (p Plays) ToggleTraining(ctx context.Context, characterID int64, name string) error {
	return sheet.ToggleExpertiseTraining(ctx, p.gestureTx.Queries(ctx), characterID, name)
}

// SwapAttribute repõe a perícia em outro atributo.
func (p Plays) SwapAttribute(ctx context.Context, characterID int64, name, attribute string) error {
	if !engine.IsAttributeKey(attribute) {
		return fmt.Errorf("%q não é um atributo: são %v", attribute, engine.AttributeKeys)
	}
	return sheet.SetExpertiseAttribute(ctx, p.gestureTx.Queries(ctx), characterID, name, attribute)
}

// RemoveCraft apaga uma perícia INVENTADA pelo jogador; a do livro, o decisor
// recusa (`sheet.RemoveCustomExpertise`).
func (p Plays) RemoveCraft(ctx context.Context, characterID int64, name string) error {
	return sheet.RemoveCustomExpertise(ctx, p.gestureTx.Queries(ctx), characterID, name)
}

// AddCraft acrescenta uma perícia que o livro não tem — o saber de um ferreiro,
// a arte de um marinheiro.
//
// Ela nasce TREINADA, porque inventar um ofício e não tê-lo treinado não é um
// estado que signifique alguma coisa.
//
// # O nome repetido é decidido pelo BANCO, e não por uma leitura antes
//
// Havia uma conferência (`GetExpertiseMeta`) e, depois dela, o `INSERT` — em
// pacotes diferentes. A `UNIQUE (characterId, name)` já responde a mesma
// pergunta sem janela nenhuma entre a resposta e a escrita, então o que sobra é
// TRADUZIR a violação na frase que o jogador lê. Uma ida ao banco em vez de
// duas, e nada para os dois discordarem (ALE-350).
//
// A lista das 29 vem do `domain/sheet`, que é onde a tabela do livro mora. Ela
// estava COPIADA no `serve/api`, a dois arquivos da original — e o comentário da
// original já avisava que duas cópias divergem num acento.
func (p Plays) AddCraft(ctx context.Context, characterID int64, name, attribute string) error {
	if name == "" {
		return fmt.Errorf("dê um nome ao ofício")
	}
	if sheet.IsBuiltinExpertise(name) {
		return fmt.Errorf("%q é uma perícia do livro — escolha outro nome", name)
	}
	if !engine.IsAttributeKey(attribute) {
		return fmt.Errorf("%q não é um atributo: são %v", attribute, engine.AttributeKeys)
	}
	err := p.inTx(ctx, "inventar a perícia", func(ctx context.Context, q *sqlcgen.Queries) error {
		return sheet.AddCustomExpertise(ctx, q, characterID, name, attribute)
	})
	if db.IsUniqueViolation(err) {
		return fmt.Errorf("esta ficha já tem %q", name)
	}
	if err != nil {
		return fmt.Errorf("gravar o ofício %q: %w", name, err)
	}
	return nil
}

// SaveProficiencies grava as categorias de proficiência, sem repetidas.
//
// # A recusa é UMA, e não uma lista para um 422
//
// A assinatura devolvia `(string, []string, error)`: o blob gravado, as
// categorias desconhecidas, e o erro. Os dois primeiros eram forma de resposta
// HTTP — o blob para o corpo do `PATCH`, a lista para o campo do 422 —, e
// aquele transporte morreu com a SPA. Hoje o único chamador é a tela, e o que
// ela faz com a lista é juntá-la numa frase (ALE-350).
//
// Uma categoria fora do catálogo não é erro do JOGADOR: a tela só oferece o que
// o catálogo tem. É o guarda contra a tela e a validação divergirem, e por isso
// a mensagem NOMEIA as desconhecidas — quem vai lê-la é quem mexeu no código.
func (p Plays) SaveProficiencies(ctx context.Context, characterID int64, categories []string) error {
	var unknown []string
	seen := map[string]bool{}
	noRepeat := []string{}
	for _, cat := range categories {
		if !book.IsProficiencyCategory(cat) {
			unknown = append(unknown, cat)
		}
		if !seen[cat] {
			seen[cat] = true
			noRepeat = append(noRepeat, cat)
		}
	}
	if len(unknown) > 0 {
		return fmt.Errorf("proficiência fora do catálogo: %v", unknown)
	}
	if err := p.gestureTx.Queries(ctx).SetProficiencies(ctx, sqlcgen.SetProficienciesParams{
		Proficiencies: sheet.MarshalStrings(&noRepeat),
		UpdatedAt:     dbvalue.NowISO(),
		ID:            characterID,
	}); err != nil {
		return fmt.Errorf("gravar as proficiências da ficha %d: %w", characterID, err)
	}
	return nil
}
