package character

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/app/pictures"
	"t20engine/domain/picture"
	"t20engine/domain/sheet"
)

// SetPicture troca a imagem do personagem. Só o DONO da ficha a troca: a imagem é a cara que o jogador deu a ele, e o
// mestre, que mexe no resto da ficha, não mexe nela.
//
//	err := commands.SetPicture(ctx, who, 7, uploaded)
func (cmds Commands) SetPicture(ctx context.Context, who app.Caller, characterID int64, content []byte) error {
	chosen, err := picture.Check(content)
	if err != nil {
		return err
	}
	_, err = cmds.recordedWhenAllowed(ctx, characterID, "trocar a imagem do personagem", ownsTheSheet(who),
		func(d *sheet.Decision, _ *sheet.CharacterDTO) (onTheTable, error) {
			keeps := func(ctx context.Context) error { return pictures.Keep(ctx, cmds.gestureTx.Queries(ctx), chosen) }
			return keeps, d.ShowPicture(chosen.ID)
		})
	return err
}

// RemovePicture devolve o personagem ao monograma. Os bytes ficam: a linha do tempo da ficha e as cópias dela os citam.
func (cmds Commands) RemovePicture(ctx context.Context, who app.Caller, characterID int64) error {
	_, err := cmds.recordedWhenAllowed(ctx, characterID, "tirar a imagem do personagem", ownsTheSheet(who),
		onlyTheSheet(func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.RemovePicture() }))
	return err
}

func ownsTheSheet(who app.Caller) func(sheet.CharacterDTO) error {
	return func(dto sheet.CharacterDTO) error {
		if dto.OwnerID != who.ID {
			return fmt.Errorf("só quem é dono de %s troca a imagem: %w", dto.Name, app.ErrForbidden)
		}
		return nil
	}
}
