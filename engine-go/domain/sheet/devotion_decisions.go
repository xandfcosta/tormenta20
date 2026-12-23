package sheet

import (
	"fmt"
	"slices"

	"t20engine/domain/book"
)

// OS GESTOS DA DEVOÇÃO: o deus da ficha e os poderes concedidos dele. A regra é a da devoção (p96), e não a dos
// poderes da classe; a conta dela mora no `devotion.go`.

// PickDevotion faz a ficha devota de `god`, ou de ninguém com o vazio. Os poderes concedidos que o deus novo não
// concede saem junto.
func (d *Decision) PickDevotion(god string) error {
	_, err := d.changeChoices(func(dto *CharacterDTO) error {
		dto.God = &god
		ofTheGod := GrantedPowerIDs(*dto, god)
		dto.GodPowers = slices.DeleteFunc(slices.Clone(dto.GodPowers), func(power string) bool {
			return !slices.Contains(ofTheGod, power)
		})
		return nil
	})
	return err
}

// PickGrantedPower marca ou desmarca o poder concedido `power`. O marcado sai, seja de que deus for; o novo tem de
// ser do deus da ficha. Ele cabe nos que a devoção dá (`GrantedPowerLimit`) ou, além deles, numa vaga de poder
// livre da classe, porque o concedido é um poder geral (p124). Sem vaga, na devoção que dá um só e com ele
// marcado, o novo troca o outro, como numa escolha de um; no resto, tirar é um gesto, para ninguém perder um
// poder sem pedir.
func (d *Decision) PickGrantedPower(power string) error {
	_, err := d.changeChoices(func(dto *CharacterDTO) error {
		held, err := grantedPowersAfterPick(*dto, power)
		if err != nil {
			return err
		}
		dto.GodPowers = held
		return nil
	})
	return err
}

// grantedPowersAfterPick são os poderes concedidos depois de tocar `power`, pela regra do `PickGrantedPower`.
func grantedPowersAfterPick(dto CharacterDTO, power string) ([]string, error) {
	held := slices.Clone(dto.GodPowers)
	if slices.Contains(held, power) {
		return slices.DeleteFunc(held, func(name string) bool { return name == power }), nil
	}
	if dto.God == nil || *dto.God == "" {
		return nil, fmt.Errorf("sem deus, não há poder concedido para escolher: %s", book.GrantedPowerName(power))
	}
	god := *dto.God
	offered := GrantedPowerIDs(dto, god)
	if !slices.Contains(offered, power) {
		return nil, fmt.Errorf("%s não é um poder que %s concede", book.GrantedPowerName(power), book.DevotionName(god))
	}
	limit := GrantedPowerLimit(dto, god)
	ofTheGod := slices.DeleteFunc(slices.Clone(held), func(name string) bool { return !slices.Contains(offered, name) })
	switch {
	case len(ofTheGod) < limit:
	case FreePowerSlots(dto) > 0:
	case limit == 1 && len(ofTheGod) == 1:
		held = slices.DeleteFunc(held, func(name string) bool { return slices.Contains(offered, name) })
	default:
		given := "1 poder concedido"
		if limit != 1 {
			given = fmt.Sprintf("%d poderes concedidos", limit)
		}
		return nil, fmt.Errorf("a devoção a %s dá %s, e um a mais ocupa uma vaga de poder da classe (p124), mas não há vaga livre: tire um antes de escolher %s",
			book.DevotionName(god), given, book.GrantedPowerName(power))
	}
	return append(held, power), nil
}
