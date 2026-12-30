package sheet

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
