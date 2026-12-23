package app

import (
	"errors"
	"fmt"

	"t20engine/infra/journal"
)

// DecideUntilRecorded repete `attempt` — refazer, decidir e gravar — enquanto outro pedido gravar na mesma `owner` no
// meio (`journal.RetryWhenTimelineMoved`). Esgotadas as tentativas, a recusa é da REGRA, e a tela sabe dizê-la. `owner`
// é a dona como a frase a nomeia.
//
//	err := app.DecideUntilRecorded(fmt.Sprintf("a ficha %d", id), func() error { … })
func DecideUntilRecorded(owner string, attempt func() error) error {
	err := journal.RetryWhenTimelineMoved(attempt)
	if errors.Is(err, journal.ErrTimelineMoved) {
		return fmt.Errorf("%s não parou de mudar enquanto o pedido decidia; tente de novo: %w: %w", owner, err, ErrRefused)
	}
	return err
}
