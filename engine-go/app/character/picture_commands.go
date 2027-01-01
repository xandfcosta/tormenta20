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
	chosen, err := pictures.Accept(content, picture.MaxCharacterBytes)
	if err != nil {
		return err
	}
	_, err = cmds.recordedWhenAllowed(ctx, characterID, "trocar a imagem do personagem", ownsTheSheet(who),
		func(d *sheet.Decision, _ *sheet.CharacterDTO) (onTheTable, error) {
			return cmds.swapsPicture(chosen), d.ShowPicture(chosen.ID)
		})
	return err
}

// RemovePicture devolve o personagem ao monograma. As cópias de campanha dele ficam com a imagem que tinham.
func (cmds Commands) RemovePicture(ctx context.Context, who app.Caller, characterID int64) error {
	_, err := cmds.recordedWhenAllowed(ctx, characterID, "tirar a imagem do personagem", ownsTheSheet(who),
		func(d *sheet.Decision, _ *sheet.CharacterDTO) (onTheTable, error) {
			return cmds.swapsPicture(picture.Picture{}), d.RemovePicture()
		})
	return err
}

// SetPiecePicture põe na peça do personagem uma imagem só dela, com borda ou, com `height`, em pé. Sem conteúdo, a imagem fica a
// que está: mudar a altura não pede o arquivo de novo.
//
//	err := commands.SetPiecePicture(ctx, who, 7, uploaded, new(0.5))
func (cmds Commands) SetPiecePicture(ctx context.Context, who app.Caller, characterID int64, content []byte, height *float64) error {
	if err := picture.CheckDollHeight(height); err != nil {
		return err
	}
	var chosen picture.Picture
	if len(content) > 0 {
		var err error
		if chosen, err = pictures.Accept(content, picture.MaxCharacterBytes); err != nil {
			return err
		}
	}
	_, err := cmds.recordedWhenAllowed(ctx, characterID, "trocar a imagem da peça", ownsTheSheet(who),
		func(d *sheet.Decision, _ *sheet.CharacterDTO) (onTheTable, error) {
			return cmds.swapsPicture(chosen), d.ShowOnPiece(sheet.PiecePicture{PictureID: chosen.ID, Height: height})
		})
	return err
}

// RemovePiecePicture faz a peça voltar a mostrar a imagem da ficha.
func (cmds Commands) RemovePiecePicture(ctx context.Context, who app.Caller, characterID int64) error {
	_, err := cmds.recordedWhenAllowed(ctx, characterID, "tirar a imagem da peça", ownsTheSheet(who),
		func(d *sheet.Decision, _ *sheet.CharacterDTO) (onTheTable, error) {
			return cmds.swapsPicture(picture.Picture{}), d.RemovePiecePicture()
		})
	return err
}

// swapsPicture guarda a imagem que entrou, se entrou uma, e apaga a que ninguém mostra mais.
func (cmds Commands) swapsPicture(chosen picture.Picture) onTheTable {
	return func(ctx context.Context) error {
		q := cmds.gestureTx.Queries(ctx)
		if chosen.ID != "" {
			if err := pictures.Keep(ctx, q, chosen); err != nil {
				return err
			}
		}
		return pictures.DropUnused(ctx, q)
	}
}

func ownsTheSheet(who app.Caller) func(sheet.CharacterDTO) error {
	return func(dto sheet.CharacterDTO) error {
		if dto.OwnerID != who.ID {
			return fmt.Errorf("só quem é dono de %s troca a imagem: %w", dto.Name, app.ErrForbidden)
		}
		return nil
	}
}
