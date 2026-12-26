package character

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// OS GESTOS DA ABA EFEITOS, como casos de uso (ADR 0017): a condição, o bônus de magia, o efeito, a postura e a
// declaração que se encerram, a forma selvagem desfeita e o situacional. Quem decide é a regra do `domain/sheet`;
// aqui se diz qual, e o que se confere antes.

// ToggleBookCondition liga ou desliga UMA condição do livro (p394-395). A regra, com o que a condição recusa e o
// que a Inconsciente desfaz, é a do `sheet.Decision.ToggleBookCondition`.
//
//	err := commands.ToggleBookCondition(ctx, who, 7, "abalado")
func (cmds Commands) ToggleBookCondition(ctx context.Context, who app.Caller, characterID int64, condition string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "marcar a condição "+condition,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.ToggleBookCondition(condition)
		})
}

// ApplySpellBuff grava o bônus de uma magia na ficha de quem o recebe (ver GLOSSARY, **efeito da magia**).
//
// A DURAÇÃO é a escolhida entre as que o bônus pode ter (`sheet.BuffDurations`): a do verbete, quando vem vazia, ou
// a que o aprimoramento deu à conjuração, como a Velocidade de cena. Quem aplica não sustenta nada — a manutenção e
// o limite de uma sustentada são de quem conjurou —, e por isso aqui não há recusa da segunda sustentada. Devolve
// o id da linha do efeito, a nova ou a que o Aplicar reescreveu (ADR 0016).
//
// `choice` é a versão da magia que pede uma, como a proteção da Invulnerabilidade, e vazia nas outras.
//
//	effectID, err := commands.ApplySpellBuff(ctx, who, 7, "velocidade", "cena", "")
func (cmds Commands) ApplySpellBuff(
	ctx context.Context, who app.Caller, characterID int64, spellID, duration, choice string,
) (int64, error) {
	spell, known := book.SpellByID(spellID)
	if !known || spell.Buff == nil {
		return 0, fmt.Errorf("a magia %q não deixa efeito para aplicar", spellID)
	}
	durations, err := sheet.BuffDurations(spell)
	if err != nil {
		return 0, err
	}
	scope := durations[0]
	if duration != "" {
		asked, err := engine.ParseDuration(duration)
		if err != nil || !slices.Contains(durations, asked.Stored()) {
			labels := make([]string, 0, len(durations))
			for _, d := range durations {
				labels = append(labels, engine.DurationLabel(d))
			}
			return 0, fmt.Errorf("%s não dura %q: o bônus dela dura %s", spell.Name, duration, strings.Join(labels, " ou "))
		}
		scope = asked.Stored()
	}
	modifiers, err := sheet.BuffModifiers(spellID, choice)
	if err != nil {
		return 0, err
	}
	return cmds.createOnSheet(ctx, who, characterID, "aplicar "+spell.Name,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) (int64, error) {
			return decision.ApplySpellEffect(spellID, sheet.SpellEffectWrite{
				Scope: scope, Modifiers: modifiers,
			})
		})
}

// EndAppliedEffect encerra um efeito em curso. O id vem do endereço, e o efeito que não é desta ficha é recusado
// pela regra (`sheet.Decision.EndEffects`): sem isso, um pedido montado à mão encerraria o efeito de outra.
func (cmds Commands) EndAppliedEffect(ctx context.Context, who app.Caller, characterID, effectID int64) error {
	return cmds.decideOnSheet(ctx, who, characterID, "encerrar o efeito",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.EndEffects(effectID)
		})
}

// DismissPartner manda embora um parceiro da magia em vigor, e deixa os outros dela (`sheet.Decision.DismissPartner`).
//
//	err := cmds.DismissPartner(ctx, who, 7, 41, 2)
func (cmds Commands) DismissPartner(ctx context.Context, who app.Caller, characterID, effectID, position int64) error {
	return cmds.decideOnSheet(ctx, who, characterID, "dispensar o parceiro",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.DismissPartner(effectID, position)
		})
}

// SetPartnerHelp diz quem o parceiro da magia em vigor ajuda: um aliado, ou quem o conjurou
// (`sheet.Decision.SetPartnerHelp`).
//
//	err := cmds.SetPartnerHelp(ctx, who, 7, 41, 2, true)
func (cmds Commands) SetPartnerHelp(
	ctx context.Context, who app.Caller, characterID, effectID, position int64, withAlly bool,
) error {
	return cmds.decideOnSheet(ctx, who, characterID, "mandar o parceiro ajudar",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.SetPartnerHelp(effectID, position, withAlly)
		})
}

// EndStance encerra a postura e leva junto o que ela tinha ligado (`sheet.Decision.EndStance`). Entrar continua
// sendo dos Poderes, onde o PM é cobrado.
func (cmds Commands) EndStance(ctx context.Context, who app.Caller, characterID int64, powerID string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "encerrar a postura "+powerID,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error { return decision.EndStance(powerID) })
}

// Declare liga a declaração pela flag dela — o gesto da Forma Ágil, que não tem poder próprio para ter um Usar
// (`book.DeclarationFor`). Não cobra a vez: a ação é a do agredir que vem depois.
//
//	err := commands.Declare(ctx, who, 7, engine.WildAgileBothFlag)
func (cmds Commands) Declare(ctx context.Context, who app.Caller, characterID int64, flag string) error {
	declared, found := book.DeclarationFor(flag)
	if !found {
		return fmt.Errorf("%q não é uma declaração; esperava a flag de uma, como %q", flag, engine.WildAgileBothFlag)
	}
	return cmds.decideOnSheet(ctx, who, characterID, "declarar "+declared.Name,
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			return decision.Declare(*dto, declared.Name, flag)
		})
}

// EndDeclaration desfaz o uso de uma declaração antes de a vez voltar — o uso por engano. SÓ DECLARAÇÃO sai por
// aqui: a postura tem a própria saída, que devolve o que ela concedeu, e o interruptor (o Ataque Poderoso) se
// desliga pela chave dele.
//
//	err := commands.EndDeclaration(ctx, who, 7, "estilo-de-duas-armas")
func (cmds Commands) EndDeclaration(ctx context.Context, who app.Caller, characterID int64, flag string) error {
	if !book.IsDeclaredFlag(flag) {
		return fmt.Errorf("%q não é uma declaração de usar; esperava a flag de um poder como o Estilo de Duas Armas", flag)
	}
	return cmds.decideOnSheet(ctx, who, characterID, "encerrar "+flag,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.TurnConditionalOff(engine.FlagGroupID(flag))
		})
}

// LeaveWildShape volta o druida ao normal: "cada transformação dura pelo tempo que você quiser" (p63).
func (cmds Commands) LeaveWildShape(ctx context.Context, who app.Caller, characterID int64) error {
	return cmds.decideOnSheet(ctx, who, characterID, "voltar ao normal",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.LeaveWildShape()
		})
}
