package sheet

import (
	"errors"
	"fmt"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// O QUE A CENA E O DIA FAZEM COM A FICHA, como passos da decisão: o que começa com a cena, o que acaba com ela, o que
// acaba com o dia, e a noite de sono. Quem escolhe quais fichas e grava é o `app/rest`.

// EndScene decide o fim da cena: os efeitos de duração "cena", os usos "1/cena", as posturas e o que durava uma vez.
//
// Os três juntos: enquanto o encerrar da sessão não limpava efeito, a bênção de duração "cena" sobrevivia à cena.
func (d *Decision) EndScene(catalogs *engine.Catalogs) error {
	if err := d.ExpireEffects("scene"); err != nil {
		return err
	}
	return d.clearScenePlay(catalogs)
}

// EndDay decide o fim do dia, e com ele o da cena: dormir encerra a cena em curso junto.
func (d *Decision) EndDay(catalogs *engine.Catalogs) error {
	if err := d.ExpireEffects("scene", "day"); err != nil {
		return err
	}
	if err := d.clearScenePlay(catalogs); err != nil {
		return err
	}
	return d.ResetPowerUses("day")
}

// clearScenePlay leva os usos "1/cena", as posturas, os parceiros passados até o fim dela e o que durava UMA VEZ.
//
// A duração de turno entra aqui porque o fim da cena é a outra ponta dela: o giro da vez a expira enquanto o combate
// corre (p233), e uma cena encerrada logo depois de uma reação nunca gira. O que durava até a próxima vez (a guarda
// aberta da investida, p235) e os interruptores que dependem da vez têm a mesma rede.
func (d *Decision) clearScenePlay(catalogs *engine.Catalogs) error {
	if err := d.ExpireEffects(engine.TurnScope()); err != nil {
		return err
	}
	if err := d.ExpireEffects(engine.OwnTurnScope()); err != nil {
		return err
	}
	if err := d.ExpireConditionals(catalogs, engine.SwitchEndsTurn, engine.SwitchEndsOwnTurn); err != nil {
		return err
	}
	if err := d.ResetPowerUses("scene"); err != nil {
		return err
	}
	if err := d.returnTheLent(func(l engine.PartnerLoan) bool { return l.Scope == engine.LoanForTheScene }); err != nil {
		return err
	}
	// As posturas levam a chave de grupo delas no mesmo fato: baixar só a postura deixaria o motor somando o bônus
	// dela sem nada na tela para desligar.
	return d.DropStances()
}

// NightRest decide a recuperação de uma noite (p106).
//
// Decidido DEPOIS do fim do dia, sobre a ficha como ele a deixou: o efeito que acabou pode ter mudado o máximo, e é o
// máximo de agora que apara o ganho.
//
//	err := decision.NightRest("confortavel")
func (d *Decision) NightRest(condition string) error {
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	traits, err := restTraitsOf(dto)
	if err != nil {
		return err
	}
	_, err = d.ApplyToPools(&dto, func(pools Pools) (Pools, error) {
		after := AfterNightRest(dto.Level, condition, traits,
			RestedVitals{HpCurrent: pools.HpCurrent, MpCurrent: pools.MpCurrent}, pools.HpMax, pools.MpMax)
		pools.HpCurrent, pools.MpCurrent = after.HpCurrent, after.MpCurrent
		return pools, nil
	})
	return err
}

// restTraitsOf são as características de descanso da ficha — Estoico, Rato das Ruas, golem… (p106) —, lidas das flags
// que o catálogo levanta.
//
// O ERRO SOBE: sem a ficha computada não dá para saber se o goblin recupera o nível inteiro, e descansar assim mesmo
// é afirmar que ele não tem nada.
func restTraitsOf(dto CharacterDTO) (RestTraits, error) {
	effects, _, err := CharacterEffects(dto)
	if errors.Is(err, ErrSheetWithoutRules) {
		return RestTraits{}, nil
	}
	if err != nil {
		return RestTraits{}, fmt.Errorf("converter a ficha %d para o descanso: %w", dto.ID, err)
	}
	return RestTraitsOf(effects.Flags), nil
}

// BeginScene decide o que COMEÇA com a cena. A Armadura da Honra (p53) dá PV temporários no início de cada cena, e não
// tem gesto: quem a tem, recebe. Oferecer um clique para o que o livro dá de graça seria cobrar atrito.
func (d *Decision) BeginScene() error {
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	for _, spec := range book.SceneStartGrants() {
		if !OwnsActivation(dto, spec) {
			continue
		}
		howMuch, err := GrantAmount(dto, spec)
		if err != nil {
			return err
		}
		if err := d.ReceiveTempPool("power", spec.ID, *spec.Grant, howMuch); err != nil {
			return err
		}
	}
	return nil
}

// GrantAmount é quanto a concessão do poder dá a esta ficha, pela conta do verbete (`PowerGrant.AmountFor`), com o nível
// que vale para o poder (`PowerLevel`) e o atributo computado.
//
//	howMuch, err := sheet.GrantAmount(knight, *spec) // o Carisma do cavaleiro, no Estandarte
func GrantAmount(dto CharacterDTO, spec book.Activation) (int, error) {
	computed, err := Compute(dto)
	if err != nil {
		return 0, fmt.Errorf("computar a ficha %d para medir a concessão: %w", dto.ID, err)
	}
	attr, found := computed.Attributes[spec.Grant.Attribute]
	if !found {
		return 0, fmt.Errorf("a concessão usa o atributo %q, e a ficha %d não o computou", spec.Grant.Attribute, dto.ID)
	}
	return spec.Grant.AmountFor(PowerLevel(dto, spec.ID), attr.Total), nil
}

// ReceiveTempPool decide a reserva temporária que uma concessão dá, de PV ou de PM pelo `Kind` dela: a fonte repetida
// se reescreve, e fontes diferentes somam (p106).
func (d *Decision) ReceiveTempPool(source, catalogID string, grant book.PowerGrant, howMuch int) error {
	target, note := TempHpTarget, "PV temporários"
	if grant.Kind == book.GrantTempMP {
		target, note = TempMpTarget, "PM temporários"
	}
	return d.ApplyEffect(EffectLine{
		Source: source, CatalogID: catalogID, Scope: grant.Scope, Modifiers: TempPoolColumn(target, howMuch, note),
	})
}
