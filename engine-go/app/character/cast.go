package character

import (
	"context"
	"errors"
	"fmt"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// ShapeSilence é a recusa e o aviso da forma que não conjura (p62), uma frase para a tela e o servidor.
const ShapeSilence = "Na Forma Selvagem você não lança magias (p62); a Magia Natural libera."

// Cast conjura pela ficha, e cobra da vez a execução da conjuração — a da magia, a do aprimoramento escolhido, a
// da Acelerada ou a do ritual, respondida pelo conjurador (p233). O PM, o ritual gasto, a linha em vigor da
// sustentada e a magia na faixa da mesa saem na mesma transação que a vez cobrada.
//
//	err := cmds.Cast(ctx, who, 7, "bola-de-fogo", nil, nil, nil)
func (cmds Commands) Cast(
	ctx context.Context, who app.Caller, characterID int64, catalogSpellID string,
	augments []sheet.AugmentPick, powerAugments []sheet.PowerAugmentPick, fromTheTable []int,
) error {
	return cmds.decideOnTheTurn(ctx, who, characterID, "conjurar "+catalogSpellID,
		func(d *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error) {
			if _, known := book.SpellByID(catalogSpellID); !known {
				return nil, fmt.Errorf("a magia %q não existe no livro", catalogSpellID)
			}
			caster := sheet.CasterOf(*dto)
			cost := caster.Spell(catalogSpellID).Execution(augments, powerAugments)
			if err := cmds.turn.CharacterActionFits(ctx, characterID, cost); err != nil {
				if caster.CastsAsRitual() {
					return nil, fmt.Errorf("como ritual, a magia leva 1 hora (p131), e ela não cabe numa cena de ação: " +
						"desligue o Celebrar Ritual para conjurá-la na vez")
				}
				return nil, err
			}
			cast, err := cmds.casts(d, dto, catalogSpellID, augments, powerAugments, fromTheTable)
			if err != nil {
				return nil, err
			}
			roll := cast.TableRoll(dto.Name, characterID, dto.OwnerID)
			return func(ctx context.Context) error {
				if err := cmds.turn.SpendCharacterAction(ctx, characterID, cost); err != nil {
					return err
				}
				return cmds.turn.RecordRollOnTheTablesOf(ctx, characterID, roll)
			}, nil
		})
}

// casts é a conjuração INTEIRA sobre a decisão: as recusas do livro, o custo em PM e a baixa.
//
// Ela nasceu extraída na ALE-272 (fatia 6), quando a ficha em Datastar passou a
// conjurar: escrever as recusas de novo lá daria DUAS regras para a mesma
// pergunta, e elas divergiriam no dia em que uma mudasse. É a mesma razão da
// ALE-110, que registrou o custo sendo exibido num lugar e ignorado no outro.
//
// A recusa volta como uma FRASE para um humano ler numa tela — ver por que ela
// não é tipada no `doc.go` do pacote.
func (cmds Commands) casts(
	d *sheet.Decision, dto *sheet.CharacterDTO, catalogSpellID string,
	augments []sheet.AugmentPick, powerAugments []sheet.PowerAugmentPick, fromTheTable []int,
) (SpellCast, error) {
	onSheet := sheet.CasterOf(*dto).Spell(catalogSpellID)
	if !onSheet.Known {
		return SpellCast{}, fmt.Errorf("a magia %q não existe no livro", catalogSpellID)
	}
	spell := onSheet.Spell
	if findSpell(dto.Spells, catalogSpellID) == nil {
		return SpellCast{}, fmt.Errorf("%q não está no grimório desta ficha", catalogSpellID)
	}
	// A RECUSA QUE A FICHA RESPONDE SOZINHA é do conjurador, a mesma que tranca o
	// Conjurar nas abas: a magia acima do círculo — a gravada antes da regra fica no
	// grimório, e quem joga a esquece e aprende outra —, a do mago não memorizada e a
	// segunda sustentada, que depende do aprimoramento escolhido (p227).
	if refusal := onSheet.CastRefusal(augments); refusal != "" {
		return SpellCast{}, errors.New(refusal)
	}
	// O APRIMORAMENTO é do conjurador, o da magia e o poder que é aprimoramento (p131): o preço e a recusa do
	// livro (p170-171), a mesma resposta que tranca o cadeado da folha.
	augmentPm, augErr := onSheet.AugmentPrice(augments, powerAugments)
	if augErr != "" {
		return SpellCast{}, fmt.Errorf("%s", augErr)
	}
	ec, err := sheet.EngineCharacterFrom(*dto)
	if err != nil {
		return SpellCast{}, err
	}
	if !engine.CastsInTheShape(ec) {
		return SpellCast{}, fmt.Errorf("%s", ShapeSilence)
	}
	basePm := sheet.SpellBasePmCost[spell.Circle]
	// O TRUQUE zera a conjuração INTEIRA e não só a parte dele: "reduz seu custo
	// em PM para zero" (p171). Tratado como um aprimoramento de +0 PM, o custo
	// base ficava de pé e a versão mais simples da magia saía pelo preço da
	// normal (ALE-339).
	//
	// O `augmentPm` também vai a zero, e não por precaução: o truque é
	// `Exclusive`, então o `AugmentPrice` já recusou qualquer companhia e não
	// há segunda parcela — zerar aqui diz isso em voz alta em vez de depender de
	// uma invariante que mora noutra função.
	if onSheet.ChoosesTheCantrip(augments) {
		basePm, augmentPm = 0, 0
	}
	// OS CONDICIONAIS LIGADOS entram nas três contas. Aqui iam três conjuntos
	// VAZIOS, e o custo, o mínimo e o teto saíam de um personagem que não é o
	// que está conjurando (ALE-357).
	active := sheet.ToStringSet(dto.Conditionals)
	// QUEM LANÇA a magia é a pergunta das duas contas, e não a lista do verbete: o bardo de evocação lança a
	// Bola de Fogo, que lista só o Arcanista (p44).
	at := onSheet.At()
	totalPm := dto.Ruleset.SpellPmCostFor(ec, basePm, augmentPm, active, at)
	minPm := dto.Ruleset.SpellPmCostFor(ec, basePm, 0, active, at)
	limit := dto.Ruleset.SpellPmLimitFor(ec, active, onSheet.Casting, at)
	if spell.Circle > 0 && totalPm > limit && totalPm > minPm {
		return SpellCast{}, fmt.Errorf("o custo de %d PM passa do limite de %d por magia", totalPm, limit)
	}
	// O MANA DISPONÍVEL inclui a poça temporária, e as duas metades da p106
	// andam juntas: se o gasto drena a poça primeiro, a poça CONTA para decidir
	// se o gasto cabe. Com `dto.MpCurrent` aqui, o bardo de poço vazio e poça
	// cheia seria recusado — a poça existiria só para ser ignorada.
	if available := dto.ManaAvailable(); int64(totalPm) > available {
		return SpellCast{}, fmt.Errorf("faltam PM: a magia custa %d e restam %d", totalPm, available)
	}
	// O DADO é rolado depois das recusas e antes da cobrança: o total da mesa que os dados não tiram é recusado
	// sem gastar nada.
	cast, err := cmds.rollDie.theCast(*dto, onSheet, augments, powerAugments, fromTheTable)
	if err != nil {
		return SpellCast{}, err
	}
	ritual, sustains := active[sheet.RitualSwitch], onSheet.Sustains(augments)
	// O DADO DA VEZ rola de novo enquanto a magia dura, com os aprimoramentos desta conjuração (ver GLOSSARY,
	// **dado da vez**): ela abre a linha em vigor mesmo sem manutenção (a Poeira da Podridão dura a cena), e os
	// grava junto.
	turns := spell.TurnRoll != nil
	// AS AÇÕES DA MAGIA também rolam depois com os aprimoramentos desta conjuração (ver GLOSSARY, **ação da
	// magia**), e os dardos da Lança Ígnea abrem a linha de cena com as cargas contadas.
	acts, charges := onSheet.Actions(augments) != nil, onSheet.Charges(augments)
	if totalPm > 0 {
		if _, _, err := d.SpendMana(dto, totalPm); err != nil {
			return SpellCast{}, err
		}
	}
	// O RITUAL e A SUSTENTADA valem para esta conjuração: é aqui e não no gesto porque ela pode ser recusada
	// acima, e a recusa não gasta o interruptor nem abre a manutenção. E saem na mesma decisão que o PM: se
	// a segunda escrita falhasse com o PM já cobrado, a tela diria erro, e tentar de novo cobraria outra vez.
	if ritual {
		if err := d.TurnConditionalOff(sheet.RitualSwitch); err != nil {
			return SpellCast{}, fmt.Errorf("desligar o ritual da ficha %d: %w", dto.ID, err)
		}
	}
	if sustains || turns || acts {
		scope := engine.Duration{Kind: engine.DurationSustained}.Stored()
		if !sustains {
			scope = engine.Duration{Kind: engine.DurationScene}.Stored()
		}
		if _, err := d.ApplySpellEffect(catalogSpellID, sheet.SpellEffectWrite{
			Scope: scope, Cast: true, Augments: augments, Charges: charges,
		}); err != nil {
			return SpellCast{}, fmt.Errorf("gravar %q (%s) na ficha %d: %w", catalogSpellID, scope, dto.ID, err)
		}
	}
	return cast, nil
}

func findSpell(spells []sheet.SpellDTO, catalogSpellID string) *sheet.SpellDTO {
	for i := range spells {
		if spells[i].CatalogSpellID == catalogSpellID {
			return &spells[i]
		}
	}
	return nil
}
