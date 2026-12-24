package sheet

import (
	"slices"
)

// SpendDose gasta a dose mais antiga do preparado `catalogID` na arma, e diz se havia uma: duas doses iguais são
// a mesma coisa. A arma que já não está na ficha não tem dose a gastar.
//
//	spent, err := d.SpendDose(espada, "acido")
func (d *Decision) SpendDose(weaponID int64, catalogID string) (bool, error) {
	for _, item := range d.sheet.Items {
		if item.ID != weaponID {
			continue
		}
		for _, dose := range item.Doses {
			if dose.CatalogID == catalogID {
				return true, d.add(DoseSpent{ItemID: weaponID, DoseID: dose.ID})
			}
		}
	}
	return false, nil
}

// ReturnDose devolve à arma a dose que o golpe gastou. A arma pode ter saído da ficha, ou perdido a melhoria,
// depois do golpe: então não há para onde a dose voltar, e nada muda.
func (d *Decision) ReturnDose(weaponID int64, catalogID string) error {
	at := slices.IndexFunc(d.sheet.Items, func(item CarriedItem) bool { return item.ID == weaponID })
	if at < 0 || !HoldsDoses(d.sheet.Items[at].Improvements) {
		return nil
	}
	return d.add(DoseReturned{ItemID: weaponID, DoseID: d.newID(), CatalogID: catalogID})
}

// optional é o texto que o vazio deixa sem valor: o lugar do corpo, o material.
func optional(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}
