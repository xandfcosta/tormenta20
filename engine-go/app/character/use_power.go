package character

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// UsePower gasta um uso de um poder instantâneo: cobra o PM, soma o contador, grava o que o poder concede e cobra
// da vez a ação que ele pede — a Marca da Presa custa movimento (p50). O poder que DÁ movimento (a ajuda do
// escudeiro, p54) pergunta antes se a vez o recebe, e o acende na mesma transação; o PV que o uso custou vai à
// faixa da mesa, também nela.
//
// Os `choice.Steps` são os degraus A MAIS que o jogador pagou, no poder que os vende — a Marca da Presa (p50)
// troca o dado pela linha seguinte da tabela a cada um. Zero no poder que não vende degrau.
//
//	err := cmds.UsePower(ctx, who, 7, "class.cacador.marca-da-presa", character.UseChoice{Steps: 1})
func (cmds Commands) UsePower(ctx context.Context, who app.Caller, characterID int64, powerID string, choice UseChoice) error {
	return cmds.decideOnTheTurn(ctx, who, characterID, "usar o poder "+powerID,
		func(d *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error) {
			// A FICHA VEM ANTES DO PREÇO: a ação do poder é a de quem o usa, e um item empunhado a muda
			// (`book.ActivationHeld`).
			spec := book.ActivationOf(powerID, "")
			cost := engine.ActionFree
			if spec != nil {
				cost = activationCost(*spec, *dto)
			}
			givesMovement := spec != nil && spec.GivesMovement
			var hpPaid *SpellCast
			spends, err := cmds.costsTheTurn(ctx, characterID, cost, func() (err error) {
				if givesMovement {
					if err := cmds.turn.CharacterMovementFits(ctx, characterID); err != nil {
						return err
					}
				}
				hpPaid, err = cmds.usePower(d, dto, spec, powerID, choice)
				return err
			})
			if err != nil {
				return nil, err
			}
			return func(ctx context.Context) error {
				if err := spends(ctx); err != nil {
					return err
				}
				if givesMovement {
					if err := cmds.turn.GiveCharacterMovement(ctx, characterID); err != nil {
						return err
					}
				}
				if hpPaid == nil {
					return nil
				}
				return cmds.turn.RecordRollOnTheTablesOf(ctx, characterID, hpPaid.TableRoll(dto.Name, characterID, dto.OwnerID))
			}, nil
		})
}

// usePower decide o uso, e devolve o custo em PV rolado, para a faixa da mesa o informar (`dieRoller.theHPCost`);
// nil quando o uso não custa PV.
//
// O PM sai antes do contador, porque é ele que pode faltar: somar o uso antes deixaria um uso gasto por um poder
// que não saiu.
func (cmds Commands) usePower(
	d *sheet.Decision, dto *sheet.CharacterDTO, spec *book.Activation, powerID string, choice UseChoice,
) (*SpellCast, error) {
	if spec == nil {
		return nil, fmt.Errorf("o poder %q não tem ativação no catálogo", powerID)
	}
	if spec.Kind != "instant" {
		return nil, fmt.Errorf("%q não é um poder de usar", spec.Name)
	}
	// SÓ USA O PODER QUEM O TEM. A decisão abaixo pergunta o PM, os usos e as
	// flags — nenhuma delas é sobre o dono —, então um bárbaro gastava 1 PM no
	// En Garde do bucaneiro (p48) e queimava o "1/cena" dele. Irmão da recusa
	// de postura (ALE-423), e pela mesma razão: a tela não oferece o gesto, e a
	// fronteira é o servidor.
	if !sheet.OwnsActivation(*dto, *spec) {
		return nil, fmt.Errorf("%s: o personagem não tem este poder", spec.Name)
	}
	if flag := book.DeclaredFlag(*spec); flag != "" {
		return nil, declares(d, *dto, spec.Name, flag)
	}
	// A DECISÃO INTEIRA, pelo mesmo portão da tela: flag, limite, teto de degraus e o PM para o preço deste uso,
	// com o alvo que o gesto diz (a Caridade, p83).
	cost, err := decidedPrice(*dto, *spec, book.Use{Steps: choice.Steps, OnAlly: choice.OnAlly})
	if err != nil {
		return nil, err
	}
	riders := RidersOf(*dto, *spec)
	if choice.Doubled && !book.RidersDouble(*spec, riders) {
		return nil, fmt.Errorf("%s: nenhum poder da ficha dobra este uso (o Inimigo de (Criatura), p51)", spec.Name)
	}
	hpPaid, err := cmds.rollDie.theHPCost(*spec, choice.HPTold)
	if err != nil {
		return nil, err
	}
	if _, _, err := d.SpendMana(dto, cost); err != nil {
		return nil, err
	}
	if hpPaid != nil {
		if err := damagesHitPoints(d, dto, hpPaid.Parts[0].Total); err != nil {
			return nil, err
		}
	}
	if scope := book.ChargedScope(*spec); scope != "" {
		if err := d.UsePower(spec.ID, scope); err != nil {
			return nil, fmt.Errorf("somar o uso de %q: %w", spec.ID, err)
		}
	}
	mods := book.GrantModifiersWithRiders(*spec, choice.Steps, riders, choice.Doubled)
	return hpPaid, grantsTheEffect(d, *spec, mods)
}

// grantsTheEffect grava o que o poder CONCEDE, num efeito ativo com a chave dele: o efeito É o que o PM comprou, e
// sai na mesma decisão que o cobra. Um commit que cobrasse o 1 PM da Armadura de Allihanna (p21) e perdesse os +2
// na Defesa é o defeito que esta função existe para não deixar acontecer.
//
// Chave igual à do PODER, que é o que faz usar de novo REESCREVER a mesma linha
// em vez de abrir uma segunda — o `active_effects` é único em (personagem,
// catálogo, escopo), e o livro não empilha a mesma fonte consigo.
func grantsTheEffect(d *sheet.Decision, spec book.Activation, mods []engine.Modifier) error {
	// QUE LINHA SE GRAVA é do livro, pela espécie da concessão (`book.Activation.EffectLine`).
	written, writes := spec.EffectLine(mods)
	if !writes {
		return nil
	}
	if err := d.ApplyEffect(sheet.EffectLine{
		Source: "power", CatalogID: spec.ID, Scope: spec.Grant.Scope,
		Modifiers: sheet.ModifiersColumn(written),
	}); err != nil {
		return fmt.Errorf("gravar a concessão de %q: %w", spec.ID, err)
	}
	return nil
}
