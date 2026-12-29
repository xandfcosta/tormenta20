package accounts

import (
	"context"
	"encoding/json"
	"fmt"

	"t20engine/app"
	"t20engine/domain/account"
	"t20engine/infra/db/sqlcgen"
)

// DeskPresets são os presets que a conta guardou, na ordem em que nasceram. Os que vêm com o app não estão aqui
// (`account.BuiltinDeskPresets`).
func (r Reads) DeskPresets(ctx context.Context, userID int64) ([]account.DeskPreset, error) {
	rows, err := r.gestureTx.Queries(ctx).DeskPresetsOf(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("ler os presets da conta %d: %w", userID, err)
	}
	presets := make([]account.DeskPreset, 0, len(rows))
	for _, row := range rows {
		preset := account.DeskPreset{ID: row.ID, Name: row.Name}
		if err := json.Unmarshal([]byte(row.Layout), &preset.Layout); err != nil {
			return nil, fmt.Errorf("o preset %d (%s) está ilegível: %w", row.ID, row.Name, err)
		}
		presets = append(presets, preset)
	}
	return presets, nil
}

// KeepDeskPreset guarda o arranjo com nome e devolve o id. O nome que a conta já usa troca o arranjo dele.
func (c Commands) KeepDeskPreset(ctx context.Context, userID int64, name string, layout account.DeskLayout) (int64, error) {
	name, err := account.CheckDeskPreset(name, layout)
	if err != nil {
		return 0, err
	}
	stored, err := json.Marshal(layout)
	if err != nil {
		return 0, fmt.Errorf("escrever o preset %q: %w", name, err)
	}
	var id int64
	err = c.gestureTx.Do(ctx, "guardar o preset da mesa", func(ctx context.Context) error {
		id, err = c.gestureTx.Queries(ctx).UpsertDeskPreset(ctx, sqlcgen.UpsertDeskPresetParams{Userid: userID, Name: name, Layout: string(stored)})
		if err != nil {
			return fmt.Errorf("guardar o preset %q da conta %d: %w", name, userID, err)
		}
		return nil
	})
	return id, err
}

// DeleteDeskPreset apaga um preset da conta. O de outra conta responde como o que não existe.
func (c Commands) DeleteDeskPreset(ctx context.Context, userID, presetID int64) error {
	return c.gestureTx.Do(ctx, "apagar o preset da mesa", func(ctx context.Context) error {
		gone, err := c.gestureTx.Queries(ctx).DeleteDeskPresetOf(ctx, sqlcgen.DeleteDeskPresetOfParams{ID: presetID, Userid: userID})
		if err != nil {
			return fmt.Errorf("apagar o preset %d: %w", presetID, err)
		}
		if gone == 0 {
			return fmt.Errorf("este preset não existe mais: %w", app.ErrNotFound)
		}
		return nil
	})
}
