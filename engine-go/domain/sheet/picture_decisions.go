package sheet

import (
	"errors"
	"reflect"
)

// ShowPicture põe na ficha a imagem `id`. A que já está nela não ganha fato.
func (d *Decision) ShowPicture(id string) error {
	if d.sheet.Picture != nil && *d.sheet.Picture == id {
		return nil
	}
	return d.add(PictureSet{Picture: &id})
}

// RemovePicture devolve a ficha ao monograma.
func (d *Decision) RemovePicture() error {
	if d.sheet.Picture == nil {
		return nil
	}
	return d.add(PictureSet{})
}

// ShowOnPiece põe na peça do personagem uma imagem só dela. Sem id, a imagem fica a que está, e só a borda e a altura mudam.
func (d *Decision) ShowOnPiece(shown PiecePicture) error {
	current := d.sheet.PiecePicture
	if shown.PictureID == "" {
		if current == nil {
			return errors.New("a peça ainda não tem imagem própria: escolha um arquivo")
		}
		shown.PictureID = current.PictureID
	}
	if reflect.DeepEqual(current, &shown) {
		return nil
	}
	return d.add(PiecePictureSet{PiecePicture: &shown})
}

// RemovePiecePicture faz a peça voltar a mostrar a imagem da ficha.
func (d *Decision) RemovePiecePicture() error {
	if d.sheet.PiecePicture == nil {
		return nil
	}
	return d.add(PiecePictureSet{})
}
