package board

import "testing"

func boardWithOgreAndHero(t *testing.T) *BoardState {
	t.Helper()
	hero := int64(7)
	b := NewBoard("aba", "Ponte", "stone")
	b.Tokens = []BoardToken{
		{ID: "ogro", Label: "Ogro", Kind: "npc", Footprint: 2},
		{ID: "heroi", Label: "Druida", Kind: "character", CharacterID: &hero, Footprint: 1},
	}
	return b
}

func TestThePieceTakesTheChosenImageAndGivesItBack(t *testing.T) {
	b := boardWithOgreAndHero(t)
	if err := ChooseTokenImage(b, "ogro", &TokenImage{SilhouetteID: "troll"}); err != nil {
		t.Fatal(err)
	}
	if got := b.Tokens[0].Image; got == nil || got.SilhouetteID != "troll" || b.Version != 2 {
		t.Errorf("a peça ficou com %+v na versão %d", got, b.Version)
	}
	if err := ChooseTokenImage(b, "ogro", nil); err != nil || b.Tokens[0].Image != nil {
		t.Errorf("a escolha não se desfez: %+v (%v)", b.Tokens[0].Image, err)
	}
}

func TestTheCharacterPieceRefusesAnImageFromTheGM(t *testing.T) {
	b := boardWithOgreAndHero(t)
	if err := ChooseTokenImage(b, "heroi", &TokenImage{SilhouetteID: "troll"}); err == nil || b.Tokens[1].Image != nil {
		t.Errorf("o mestre trocou a imagem do personagem de outra pessoa: %+v", b.Tokens[1].Image)
	}
}

func TestDroppingAPictureClearsItWhereverTheBoardShowsIt(t *testing.T) {
	b := boardWithOgreAndHero(t)
	PutMapBackground(b, "moinho", 0, 0)
	b.Tokens[0].Image = &TokenImage{PictureID: "moinho"}
	before := b.Version

	DropPicture(b, "outra")
	if b.Version != before || !ShowsPicture(b, "moinho") {
		t.Fatal("tirar OUTRA imagem mexeu no tabuleiro")
	}
	DropPicture(b, "moinho")
	if b.Background != nil || b.Tokens[0].Image != nil || b.Version == before {
		t.Errorf("a imagem apagada continua no tabuleiro: fundo %+v, peça %+v", b.Background, b.Tokens[0].Image)
	}
}

func TestTheGroundChangesOnlyToOneThatExists(t *testing.T) {
	b := boardWithOgreAndHero(t)
	if err := ChangeGround(b, "grass"); err != nil || b.Terrain != "grass" {
		t.Errorf("o chão ficou %q (%v)", b.Terrain, err)
	}
	if err := ChangeGround(b, "lava"); err == nil || b.Terrain != "grass" {
		t.Errorf("um chão que não existe foi aceito: %q", b.Terrain)
	}
}
