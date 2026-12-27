package main

import (
	"context"
	"fmt"

	"t20engine/domain/sheet"
)

// seedTraining é um benefício treinado, com os campos do `sheet.TrainingAsk`.
type seedTraining struct {
	Class   string `json:"class"`
	Benefit string `json:"benefit"`
	Power   string `json:"power"`
	Option  string `json:"option"`
}

// receiveTrainings dá ao personagem os benefícios do próximo nível que o elenco pede (p277), na ordem escrita.
func receiveTrainings(ctx context.Context, square casaDaSeed, id int64, trainings []seedTraining) error {
	for _, want := range trainings {
		if err := square.ReceiveTraining(ctx, id, sheet.TrainingAsk(want)); err != nil {
			return fmt.Errorf("o treino de %s: %w", want.Benefit, err)
		}
	}
	return nil
}
