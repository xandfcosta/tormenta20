package boards

import (
	"context"

	"t20engine/app/character"
	"t20engine/domain/board"
	"t20engine/domain/sheet"
)

// MeasureOf lê da ficha computada o que o tabuleiro pede de uma peça (mora aqui, e não na ficha, porque
// a ficha não conhece o tabuleiro): o deslocamento em QUADRADOS
// (o motor já conta assim), o tamanho que dá o espaço dela, se o terreno difícil cobra dela (p129) e os outros deslocamentos —
// escalada, natação, voo —, que a ficha guarda em metros e a peça conta em quadrados. Juntos porque
// saem da MESMA ficha, e computá-la uma vez por campo seria pagar o caro por nada.
//
// Uso: `boards.MeasureOf(ctx, reads, 7)` devolve o que a peça do personagem 7 lê da ficha dele.
func MeasureOf(ctx context.Context, reads character.Reads, characterID int64) (board.TokenMeasure, error) {
	dto, err := reads.RebuiltSheet(ctx, characterID)
	if err != nil {
		return board.TokenMeasure{}, err
	}
	world, onTheEngine, err := sheet.EngineSheetOf(dto, "medir a peça")
	if err != nil {
		return board.TokenMeasure{}, err
	}
	character, err := sheet.Compute(dto)
	if err != nil {
		return board.TokenMeasure{}, err
	}
	land := character.Displacement.Total
	climb := character.ClimbSpeed * 2 / 3
	if character.ClimbsAsItWalks {
		climb = max(climb, land)
	}
	measure := board.TokenMeasure{Squares: land, IgnoresDifficult: character.IgnoresDifficultTerrain, Size: world.SizeOnTheMap(onTheEngine)}
	for _, other := range []board.MoveMode{
		{Kind: board.MoveModeClimb, Squares: climb},
		{Kind: board.MoveModeSwim, Squares: character.SwimSpeed * 2 / 3},
		{Kind: board.MoveModeFly, Squares: character.FlySpeed * 2 / 3},
	} {
		if other.Squares > 0 {
			measure.Modes = append(measure.Modes, other)
		}
	}
	return measure, nil
}
