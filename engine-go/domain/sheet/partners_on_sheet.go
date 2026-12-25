package sheet

import (
	"errors"

	"t20engine/domain/engine"
)

// OS PARCEIROS DA FICHA, para o gesto que mexe num deles: montar, passar, chamar de volta, sacrificar, chamar com o Usar. O
// motor já deu o veredito de cada um (`MountRefusal`, `LoanRefusal`, `PresenceEffectID`), e o gesto o lê do parceiro.

// partnersOnSheet são os parceiros da ficha. `asks` é o que o gesto ia perguntar, para a recusa (`EngineSheetOf`).
func partnersOnSheet(dto CharacterDTO, asks string) ([]engine.Partner, error) {
	world, ec, err := EngineSheetOf(dto, asks)
	if err != nil {
		return nil, err
	}
	partners, _ := world.PartnersOf(ec)
	return partners, nil
}

// partnerOnSheet é o parceiro da chave (`engine.Partner.Key`), ou a recusa de quem não está mais na ficha.
//
//	wolf, err := partnerOnSheet(dto, "class.druida.companheiro-animal:guardiao", "passar o parceiro")
func partnerOnSheet(dto CharacterDTO, key, asks string) (engine.Partner, error) {
	partners, err := partnersOnSheet(dto, asks)
	if err != nil {
		return engine.Partner{}, err
	}
	partner, found := engine.PartnerWithKey(partners, key)
	if !found {
		return engine.Partner{}, errors.New("este parceiro não está mais na ficha")
	}
	return partner, nil
}
