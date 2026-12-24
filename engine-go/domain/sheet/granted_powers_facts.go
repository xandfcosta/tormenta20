package sheet

import (
	"cmp"
	"slices"
)

// OS PODERES CONCEDIDOS do devoto (p127, p132-136): um fato com o conjunto, na ordem da escolha.

// GrantedPower é um poder concedido como a linha o guarda: o id da linha dá a ordem da escolha.
type GrantedPower struct {
	ID      int64  `json:"id"`
	PowerID string `json:"powerId"`
}

// GrantedPowersSet é o conjunto dos poderes concedidos como ficou, na ordem da escolha: os de antes saem, e estes
// entram com os ids que ganharam.
type GrantedPowersSet struct {
	Powers []GrantedPower `json:"powers"`
}

func (GrantedPowersSet) FactKind() string { return "granted-powers-set" }

func (f GrantedPowersSet) applyTo(s *CharacterState) error {
	s.GrantedPowers = slices.Clone(f.Powers)
	slices.SortFunc(s.GrantedPowers, func(a, b GrantedPower) int { return cmp.Compare(a.ID, b.ID) })
	return nil
}
