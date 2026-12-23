package sheet

import (
	"fmt"
	"slices"

	"t20engine/domain/engine"
)

// O USAR DE UMA DECLARAÇÃO — ou o gesto da Forma Ágil, que não tem poder próprio — liga a flag dela, e o
// "encerrar" da aba Efeitos a desliga (ver `book.Declaration`). Não há PM, uso por cena nem efeito ativo a gravar: o que dura até o próximo
// turno é o condicional da flag, e quem o desliga na volta da vez é a fila.

// OffersTheDeclaration diz se a ficha tem o que declarar com esta flag. Com o Estilo de Duas Armas,
// a Ambidestria de classe só tira o -2 (p125): o `Unless` do catálogo cala a declaração dela, e ela
// fica passiva. A tela e o caso de uso perguntam AQUI, para a tela não oferecer o que o servidor
// recusa.
//
//	OffersTheDeclaration(dto, "ataque-ambidestro") // false com o estilo na ficha
func OffersTheDeclaration(dto CharacterDTO, flag string) bool {
	effects, ec, err := CharacterEffects(dto)
	if err != nil {
		return false
	}
	// A FORMA ÁGIL é a única que tem as duas armas naturais (p63). O -2 dela mora no poder da Forma
	// Selvagem, que todo druida com a forma tem, e por isso o condicional é oferecido em qualquer forma:
	// quem diz se há o que declarar é a forma em que ele está.
	if flag == engine.WildAgileBothFlag && (ec.WildShape == nil || ec.WildShape.WeaponForm() != engine.WildAgile) {
		return false
	}
	return slices.ContainsFunc(effects.Conditional, func(c engine.ConditionalEffect) bool { return c.Flag == flag })
}

// Declare liga a flag da declaração na decisão: o Usar de uma declaração, nos Poderes, e o gesto da Forma Ágil
// (`character.Commands.Declare`). A ficha que não tem o que declarar agora é recusada (`OffersTheDeclaration`).
//
//	err := d.Declare(dto, "Estilo de Duas Armas", "ataque-ambidestro")
func (d *Decision) Declare(dto CharacterDTO, name, flag string) error {
	if err := refuseNothingToDeclare(dto, name, flag); err != nil {
		return err
	}
	if err := d.TurnConditionalOn(engine.FlagGroupID(flag)); err != nil {
		return fmt.Errorf("declarar %s na ficha %d: %w", name, dto.ID, err)
	}
	return nil
}

// refuseNothingToDeclare recusa a declaração que a ficha não tem o que declarar agora (`OffersTheDeclaration`).
func refuseNothingToDeclare(dto CharacterDTO, name, flag string) error {
	if !OffersTheDeclaration(dto, flag) {
		return fmt.Errorf("%s: a ficha não tem o que declarar agora (%s)", name, whyNothingToDeclare(flag))
	}
	return nil
}

// whyNothingToDeclare é o caso que a recusa explica.
func whyNothingToDeclare(flag string) string {
	if flag == engine.WildAgileBothFlag {
		return "só a Forma Ágil tem as duas armas naturais, p63"
	}
	return "com o Estilo de Duas Armas, a Ambidestria só tira o -2, p125"
}
