package accounts

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"t20engine/app"
	"t20engine/domain/account"
	"t20engine/infra/db/sqlcgen"
)

// DeskPresets são os presets que a conta guardou, na ordem em que nasceram. Os que vêm com o app não estão aqui
// (`builtinPresets`, na cena da Mesa).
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

// ErrPresetNameTaken é o nome que a conta já usa: trocar o arranjo dele não tem volta, e quem confirma é a pessoa.
var ErrPresetNameTaken = errors.New("já existe um preset com este nome")

// KeepDeskPreset guarda o arranjo com nome e devolve o id. `reserved` são os nomes que não
// se usam, e o que a conta já usa recusa com `ErrPresetNameTaken`.
func (c Commands) KeepDeskPreset(ctx context.Context, userID int64, preset account.DeskPreset, reserved []string) (int64, error) {
	return c.writeDeskPreset(ctx, preset, reserved, func(ctx context.Context, name, stored string) (int64, error) {
		id, err := c.gestureTx.Queries(ctx).InsertDeskPreset(ctx, sqlcgen.InsertDeskPresetParams{Userid: userID, Name: name, Layout: stored})
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("%w: %s", ErrPresetNameTaken, name)
		}
		return id, err
	})
}

// ReplaceDeskPreset guarda o arranjo no preset que já tem o nome, depois de a pessoa confirmar. Se ele sumiu no meio
// do caminho, nasce de novo.
func (c Commands) ReplaceDeskPreset(ctx context.Context, userID int64, preset account.DeskPreset, reserved []string) (int64, error) {
	return c.writeDeskPreset(ctx, preset, reserved, func(ctx context.Context, name, stored string) (int64, error) {
		return c.gestureTx.Queries(ctx).UpsertDeskPreset(ctx, sqlcgen.UpsertDeskPresetParams{Userid: userID, Name: name, Layout: stored})
	})
}

func (c Commands) writeDeskPreset(ctx context.Context, preset account.DeskPreset, reserved []string, write func(ctx context.Context, name, stored string) (int64, error)) (int64, error) {
	name, err := account.CheckDeskPreset(preset.Name, preset.Layout, reserved)
	if err != nil {
		return 0, err
	}
	stored, err := json.Marshal(preset.Layout)
	if err != nil {
		return 0, fmt.Errorf("escrever o preset %q: %w", name, err)
	}
	var id int64
	err = c.gestureTx.Do(ctx, "guardar o preset da mesa", func(ctx context.Context) error {
		id, err = write(ctx, name, string(stored))
		return err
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
