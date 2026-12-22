package character

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// AS CONDIÇÕES, O FIM DE UM EFEITO E O SITUACIONAL.
//
// O situacional é caso de uso (`Commands`). A condição e o fim de um efeito
// ficam aqui também na forma antiga, dentro da transação da rota, para quem
// ainda não migrou: a linha do personagem na Mesa e a ação da magia. Os outros
// gestos da aba Efeitos moram no `effect_commands.go`.

// ToggleBookCondition liga ou desliga UMA condição do livro, dentro da transação da rota: a linha do personagem
// na Mesa. A regra é a do `sheet.Decision.ToggleBookCondition`, a mesma do `Commands.ToggleBookCondition`.
//
// Quem AVISA a mesa é quem chama, e de propósito: o motor deriva Defesa e
// perícias da condição, então uma condição aplicada sem aviso faz o jogador e o
// mestre verem números diferentes do mesmo personagem. O aviso depende do
// barramento do processo, que é do hospedeiro — este método devolve, e a cena
// avisa DEPOIS, nunca antes: avisar sobre algo que ainda pode falhar faria a
// mesa buscar o estado velho e acreditar nele.
func (p Plays) ToggleBookCondition(
	ctx context.Context, row sqlcgen.Character, condition string,
) error {
	return p.inTx(ctx, "marcar a condição "+condition, func(ctx context.Context, q *sqlcgen.Queries) error {
		return sheet.ToggleBookCondition(ctx, q, p.catalogs, row.ID, condition)
	})
}

// ReplaceConditions troca a lista inteira das condições da ficha — a porta da API, que a bancada do e2e usa para
// limpar a ficha. Cada condição que ENTRA passa pela mesma pergunta dos gestos (`engine.MarkRefusal`); a que já
// estava gravada passa direto, pela razão do `ToggleBookCondition`. A recusa sai embrulhada em `app.ErrRefused`.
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
// a lista dentro da transação da rota.
func (p Plays) conditionTarget(ctx context.Context, row sqlcgen.Character) (engine.ConditionTarget, error) {
	dto, err := sheet.LoadRebuilt(ctx, p.gestureTx.Queries(ctx), p.catalogs, row.ID)
	if err != nil {
		return engine.ConditionTarget{Name: row.Name}, fmt.Errorf("montar a ficha %d: %w", row.ID, err)
	}
	return sheet.ConditionTargetOf(dto)
}

// EndAppliedEffect encerra um efeito em curso.
//
// A POSSE é conferida AQUI, e a consulta não a confere por nós: o
// `sheet.EndEffects` apaga por id e mais nada, então sem esta leitura um pedido
// montado à mão encerraria o efeito de OUTRO personagem. Ela desceu junto com a
// escrita de propósito — separá-las daria ao `app/` um método que apaga efeito
// de qualquer ficha.
func (p Plays) EndAppliedEffect(ctx context.Context, characterID, effectID int64) error {
	meta, err := p.gestureTx.Queries(ctx).GetActiveEffectMeta(ctx, effectID)
	if err != nil || meta.Characterid != characterID {
		return fmt.Errorf("o efeito %d não é desta ficha", effectID)
	}
	if err := sheet.EndEffects(ctx, p.gestureTx.Queries(ctx), characterID, effectID); err != nil {
		return fmt.Errorf("encerrar o efeito %d: %w", effectID, err)
	}
	return nil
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
			if err := refuseUnofferedSituational(*dto, key); err != nil {
				return err
			}
			offer, sold := degreeOfferFor(key)
			if sold {
				if err := refuseDegreesAboveTheCeiling(*dto, offer, steps); err != nil {
					return err
				}
			}
			if slices.Contains(dto.Conditionals, key) {
				return turnTheSituationalOff(decision, key, offer, sold)
			}
			return turnTheSituationalOn(decision, key, offer, sold, steps)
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
	offer, sold := degreeOfferFor(key)
	return cmds.decideOnSheet(ctx, who, characterID, "pagar os degraus de "+key,
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			if err := refuseUnofferedSituational(*dto, key); err != nil {
				return err
			}
			if !sold {
				return fmt.Errorf("este efeito situacional não vende degrau")
			}
			if err := refuseDegreesAboveTheCeiling(*dto, offer, steps); err != nil {
				return err
			}
			return turnTheSituationalOn(decision, key, offer, true, steps)
		})
}

// turnTheSituationalOn liga o condicional e, quando o poder vende degrau, decide
// o que os degraus pagos valem, na mesma decisão: o degrau é exatamente o que o
// interruptor prometeu, e um commit que ligasse a flag e perdesse o bônus daria
// um Baluarte de +2 a quem escolheu +10.
func turnTheSituationalOn(decision *sheet.Decision, key string, offer book.DegreeOffer, sold bool, steps int) error {
	if err := decision.TurnConditionalOn(key); err != nil {
		return fmt.Errorf("ligar o condicional %q: %w", key, err)
	}
	if !sold {
		return nil
	}
	// O DEGRAU ANTERIOR SAI PRIMEIRO, e é o que faz DESCER funcionar: o
	// efeito é gravado por chave do poder, então escolher menos degraus
	// reescreve a linha — mas escolher ZERO não escreve nada, e sem este
	// apagar o +10 de antes ficava na ficha com o seletor dizendo +2.
	if err := decision.EndEffectsOf(offer.PowerID); err != nil {
		return fmt.Errorf("tirar o degrau anterior de %q: %w", offer.PowerID, err)
	}
	return decideDegrees(decision, offer, steps)
}

// turnTheSituationalOff desliga o condicional e leva o degrau junto.
func turnTheSituationalOff(decision *sheet.Decision, key string, offer book.DegreeOffer, sold bool) error {
	if err := decision.TurnConditionalOff(key); err != nil {
		return fmt.Errorf("desligar o condicional %q: %w", key, err)
	}
	if !sold {
		return nil
	}
	return decision.EndEffectsOf(offer.PowerID)
}

// decideDegrees decide o que os degraus pagos valem, num efeito ativo com a chave
// do PODER — a mesma chave e o mesmo caminho que a postura usa, pela mesma
// razão: o efeito ativo já é por onde passa "estado de jogo que vira
// modificador", e ele vem com a aba Efeitos de graça.
//
// ESCOPO CENA porque não há escopo mais curto que alguém apague: o SQL de
// expiração só conhece `scene` e `day`. Quem encerra o Baluarte é o
// interruptor, e o fim da cena é a rede embaixo dele.
func decideDegrees(decision *sheet.Decision, offer book.DegreeOffer, steps int) error {
	mods := book.DegreeModifiers(offer, steps)
	if len(mods) == 0 {
		return nil
	}
	if err := decision.ApplyEffect(sheet.EffectLine{
		Source: "power", CatalogID: offer.PowerID, Scope: "scene",
		Modifiers: sheet.ModifiersColumn(mods),
	}); err != nil {
		return fmt.Errorf("decidir os %d degraus de %q: %w", steps, offer.PowerID, err)
	}
	return nil
}

// degreeOfferFor acha a oferta de degrau pela chave do CONDICIONAL, que é a
// flag com o prefixo do grupo.
func degreeOfferFor(key string) (book.DegreeOffer, bool) {
	for flag, offer := range book.DegreesByFlag() {
		if engine.FlagGroupID(flag) == key {
			return offer, true
		}
	}
	return book.DegreeOffer{}, false
}

// refuseDegreesAboveTheCeiling cobra o teto que o NÍVEL NA CLASSE autoriza.
//
// A fronteira é o servidor pela mesma razão da recusa de postura (ALE-423): a
// tela desenhar só até o teto não é garantia nenhuma, e um cavaleiro de 1º
// postando `steps: 4` levaria +10 sem ter nível para comprar um degrau.
func refuseDegreesAboveTheCeiling(dto sheet.CharacterDTO, offer book.DegreeOffer, steps int) error {
	if steps < 0 {
		return fmt.Errorf("%s: %d degraus não é um número de degraus", offer.PowerName, steps)
	}
	if max := offer.Degrees.MaxDegrees(ClassPowerLevel(dto, offer.PowerID)); steps > max {
		return fmt.Errorf("%s: o nível permite comprar até %d degraus, e o gesto pediu %d",
			offer.PowerName, max, steps)
	}
	return nil
}

// refuseUnofferedSituational recusa a chave que a ficha não oferece.
func refuseUnofferedSituational(dto sheet.CharacterDTO, key string) error {
	effects, _, err := sheet.CharacterEffects(dto)
	if errors.Is(err, sheet.ErrSheetWithoutRules) {
		return fmt.Errorf("a ficha %d chegou sem o mundo dela; não dá para dizer o que ela oferece", dto.ID)
	}
	if err != nil {
		return fmt.Errorf("montar o personagem do motor (%d): %w", dto.ID, err)
	}
	offered := effects.Conditional
	for _, g := range SituationalGroupsOf(offered) {
		if g.Key == key {
			return nil
		}
	}
	return fmt.Errorf("este efeito situacional não é oferecido por esta ficha")
}
