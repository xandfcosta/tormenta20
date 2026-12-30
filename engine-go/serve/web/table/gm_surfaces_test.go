package table

import (
	"slices"
	"testing"
)

// Módulo novo entra na mesa do desktop por uma linha em gmModules, e no celular só existe se a barra ou o Mais levarem
// a ele.
func TestEveryGmModuleWithASurfaceIsReachedOnThePhone(t *testing.T) {
	for _, m := range gmModules {
		inBar, inMore := slices.Contains(barSurfaces, m.ID), slices.Contains(moreSurfaces, m.ID)
		if m.Surface != "" && inBar == inMore {
			t.Errorf("%s: a superfície se alcança pela barra (%v) e pelo Mais (%v); ponha o módulo em barSurfaces ou em moreSurfaces, e só num", m.Label, inBar, inMore)
		}
		if m.Surface == "" && (inBar || inMore) {
			t.Errorf("%s: o celular leva a um módulo sem Surface, e nada apareceria", m.Label)
		}
	}
}
