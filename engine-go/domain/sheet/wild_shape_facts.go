package sheet

import (
	"context"

	"t20engine/domain/engine"
	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
)

// OS FATOS DA FORMA SELVAGEM (p62-63): a forma assumida, a desfeita pelo jogador, e a desfeita pela regra quando o
// druida cai inconsciente. O PM da transformação vai pelo funil dos poços (`damage-set`), e a regra do livro — o
// quadro da p63, o poder de cada nível, a segunda forma da Forma Primal — fica com quem chama.

// WildShapeTaken é a forma assumida, com o PM que ela custou. Quem já está numa forma troca de forma: a segunda
// forma é regravada, ou apagada quando a forma nova não a tem.
//
// Os campos são do fato, e não o `engine.WildShape` embutido: o payload é contrato, e uma etiqueta renomeada no
// tipo do motor reescreveria o passado.
type WildShapeTaken struct {
	Form       string `json:"form"`
	Tier       string `json:"tier"`
	DamageType string `json:"damageType"`
	Movement   string `json:"movement,omitempty"`
	PmPaid     int64  `json:"pmPaid"`
	Second     string `json:"second,omitempty"`
	WeaponFrom string `json:"weaponFrom,omitempty"`
	SizeFrom   string `json:"sizeFrom,omitempty"`
}

func (WildShapeTaken) FactKind() string { return "wild-shape-taken" }

func (f WildShapeTaken) rowChanges(id int64) []db.RowChange {
	changes := []db.RowChange{db.PutRow("character_wild_shape", map[string]any{
		"characterId": id, "form": f.Form, "tier": f.Tier, "damageType": f.DamageType, "movement": f.Movement,
		"pmPaid": f.PmPaid,
	}, "characterId")}
	if f.Second == "" {
		return append(changes, db.DeleteRowsWhere("character_wild_shape_primal", map[string]any{"characterId": id}))
	}
	return append(changes, db.PutRow("character_wild_shape_primal", map[string]any{
		"characterId": id, "secondForm": f.Second, "weaponFrom": f.WeaponFrom, "sizeFrom": f.SizeFrom,
	}, "characterId"))
}

// WildShapeLeft é o druida que volta ao normal porque quis: "cada transformação dura pelo tempo que você quiser"
// (p63).
type WildShapeLeft struct{}

func (WildShapeLeft) FactKind() string { return "wild-shape-left" }

func (WildShapeLeft) rowChanges(id int64) []db.RowChange { return wildShapeUndone(id) }

// WildShapeReverted é a forma selvagem desfeita: o druida que cai inconsciente volta à forma dele (p62-63). A
// segunda forma da Forma Primal sai antes da primeira, que a levaria pela chave estrangeira.
type WildShapeReverted struct{}

func (WildShapeReverted) FactKind() string { return "wild-shape-reverted" }

func (WildShapeReverted) rowChanges(id int64) []db.RowChange {
	return wildShapeUndone(id)
}

// wildShapeUndone apaga a forma selvagem e a segunda forma dela. O apagar da segunda é por chave parcial, para
// valer também sem ela.
func wildShapeUndone(id int64) []db.RowChange {
	return []db.RowChange{
		db.DeleteRowsWhere("character_wild_shape_primal", map[string]any{"characterId": id}),
		db.DeleteRow("character_wild_shape", map[string]any{"characterId": id}),
	}
}

// TakeWildShape grava a forma `shape`, que custou `pmPaid`.
//
//	err := sheet.TakeWildShape(ctx, q, characterID, engine.WildShape{Form: "lobo", Tier: "basica", DamageType: "corte"}, 3)
func TakeWildShape(ctx context.Context, q *sqlcgen.Queries, characterID int64, shape engine.WildShape, pmPaid int64) error {
	return recordCharacterFactsWithoutReading(ctx, q, characterID, wildShapeTakenOf(shape, pmPaid))
}

// TakeWildShape decide a forma `shape`, que custa `pmPaid`: o PM sai pelo funil do gasto, com a poça temporária
// na frente (p106), e a forma é gravada com o que custou. A regra do livro — o quadro, o poder do nível, a
// segunda forma — fica com quem chama.
//
//	err := d.TakeWildShape(&dto, engine.WildShape{Form: "feroz", Tier: "normal", DamageType: "perfuracao"}, 3)
func (d *Decision) TakeWildShape(dto *CharacterDTO, shape engine.WildShape, pmPaid int) error {
	if _, _, err := d.SpendMana(dto, pmPaid); err != nil {
		return err
	}
	return d.add(wildShapeTakenOf(shape, int64(pmPaid)))
}

func wildShapeTakenOf(shape engine.WildShape, pmPaid int64) WildShapeTaken {
	return WildShapeTaken{
		Form: string(shape.Form), Tier: string(shape.Tier), DamageType: shape.DamageType,
		Movement: string(shape.Movement), PmPaid: pmPaid, Second: string(shape.Second),
		WeaponFrom: string(shape.WeaponFrom), SizeFrom: string(shape.SizeFrom),
	}
}

// LeaveWildShape volta o druida ao normal: "cada transformação dura pelo tempo que você quiser" (p63). Fora da
// forma, não há o que desfazer.
func (d *Decision) LeaveWildShape() error {
	shape, err := d.sheet.WildShapes()
	if err != nil || len(shape) == 0 {
		return err
	}
	return d.add(WildShapeLeft{})
}
