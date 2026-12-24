package character

import (
	"context"
	"fmt"
	"slices"

	"t20engine/app"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// A TROCA DA LISTA DE CONDIÇÕES E O SITUACIONAL.
//
// O situacional é caso de uso (`Commands`); a troca da lista, que é a porta da API, ainda grava no `Plays`. Os outros
// gestos da aba Efeitos moram no `effect_commands.go`.

// ReplaceConditions troca a lista inteira das condições da ficha — a porta da API, que a bancada do e2e usa para
// limpar a ficha. Cada condição que ENTRA passa pela mesma pergunta dos gestos (`engine.MarkRefusal`); a que já
// estava gravada passa direto, pela razão do `sheet.Decision.ToggleBookCondition`. A recusa sai embrulhada em `app.ErrRefused`.
//
// @example plays.ReplaceConditions(ctx, row, []string{}) // limpa a ficha
func (p Plays) ReplaceConditions(ctx context.Context, row sqlcgen.Character, conditions []string) error {
	return p.inTx(ctx, "trocar as condições", func(ctx context.Context, q *sqlcgen.Queries) error {
		before, err := q.ListCharacterActiveConditions(ctx, row.ID)
		if err != nil {
			return fmt.Errorf("ler as condições da ficha %d: %w", row.ID, err)
		}
		// O PERSONAGEM SÓ É MONTADO quando alguma condição entra: montar é ler a ficha inteira, e a faxina do
		// e2e, que manda a lista vazia, não tem por que pagar isso.
		var who *engine.ConditionTarget
		var mark []string
		for _, condition := range conditions {
			if slices.Contains(before, condition) || slices.Contains(mark, condition) {
				continue
			}
			if who == nil {
				target, err := p.conditionTarget(ctx, row)
				if err != nil {
					return err
				}
				who = &target
			}
			if err := engine.MarkRefusal(condition, *who); err != nil {
				return fmt.Errorf("%w: %w", err, app.ErrRefused)
			}
			mark = append(mark, condition)
		}
		unmark := slices.DeleteFunc(slices.Clone(before), func(c string) bool { return slices.Contains(conditions, c) })
		return sheet.ChangeConditions(ctx, q, row.ID, mark, unmark)
	})
}

// conditionTarget é o alvo da condição na ficha gravada (`sheet.ConditionTargetOf`), para a API, que ainda troca
// a lista dentro da transação que abre.
func (p Plays) conditionTarget(ctx context.Context, row sqlcgen.Character) (engine.ConditionTarget, error) {
	dto, err := sheet.LoadRebuilt(ctx, p.gestureTx.Queries(ctx), p.catalogs, row.ID)
	if err != nil {
		return engine.ConditionTarget{Name: row.Name}, fmt.Errorf("montar a ficha %d: %w", row.ID, err)
	}
	return sheet.ConditionTargetOf(dto)
}

// ToggleSituational liga ou desliga um condicional de contexto.
//
// # A CHAVE É CONFERIDA CONTRA O QUE A FICHA OFERECE
//
// Ela vem crua de um sinal do cliente, e a tela esconder um interruptor não é
// garantia nenhuma — a fronteira é o servidor. Sem esta conferência um jogador
// entrava na Fúria postando a chave da postura: +3 em ataque e dano, PM intacto,
// nenhuma linha de postura. Jogador não muda REGRA; ele liga o que a ficha dele
// já oferece.
//
// O conjunto é de PERMITIDOS, e não uma lista de proibidos com as posturas
// dentro: uma lista de proibidos subconta em silêncio, e a primeira espécie de
// chave que alguém inventasse passaria por ela.
//
// # E O DEGRAU VIAJA COM ELE
//
// Um situacional cujo poder VENDE degrau (p53) carrega quantos foram pagos: o
// Baluarte de um cavaleiro de 20º vale +2 ou até +10, e quem escolhe é quem
// gastou o PM. Ligar com N degraus grava o bônus total num efeito ativo com a
// chave do poder; desligar leva o efeito junto. O interruptor é a DURAÇÃO —
// "até o início do seu próximo turno" não tem relógio neste app, e não ter
// relógio é o mesmo de "com torcida a seu favor".
func (cmds Commands) ToggleSituational(
	ctx context.Context, who app.Caller, characterID int64, key string, steps int,
) error {
	if key == "" {
		return fmt.Errorf("o gesto não disse qual efeito situacional alternar")
	}
	return cmds.decideOnSheet(ctx, who, characterID, "alternar o situacional "+key,
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			return decision.ToggleSituational(dto, key, steps)
		})
}

// SetSituationalDegrees liga o situacional com os degraus escolhidos, sem
// alternar.
//
// Separada do `ToggleSituational` porque o gesto é outro: o interruptor diz
// "estou nisto ou não", e o seletor diz "paguei tantos PM". Escolher um degrau
// num Baluarte já ligado tem de mudar o número, e não apagá-lo.
func (cmds Commands) SetSituationalDegrees(
	ctx context.Context, who app.Caller, characterID int64, key string, steps int,
) error {
	if key == "" {
		return fmt.Errorf("o gesto não disse de qual situacional são os degraus")
	}
	return cmds.decideOnSheet(ctx, who, characterID, "pagar os degraus de "+key,
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			return decision.SetSituationalDegrees(dto, key, steps)
		})
}
