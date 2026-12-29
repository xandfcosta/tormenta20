package table

import (
	"fmt"

	"t20engine/domain/account"
)

// A MINIATURA de um preset: os módulos no meio, e um ponto por ícone em cada borda e barra.

type presetRect struct {
	X, Y, W, H float64
	// Icon é o do módulo posto na mesa; a borda e os pontos dela não têm.
	Kind, Icon string
}

type presetThumb struct {
	ViewBox string
	Rects   []presetRect
}

const (
	thumbEdge = 2.6 // a espessura de uma borda, em células
	thumbDot  = 1.6
	thumbGap  = 0.7
	// A mesa da miniatura tem a proporção de uma tela larga, mesmo com um módulo só no preset.
	thumbWide, thumbTall = 36.0, 16.0
)

// iconPlace centra o ícone no módulo, na metade do lado menor. O desenho dos ícones tem 24 de lado.
func (r presetRect) iconPlace() string {
	side := min(r.W, r.H) / 2
	return fmt.Sprintf("translate(%g %g) scale(%g)", r.X+(r.W-side)/2, r.Y+(r.H-side)/2, side/24)
}

func thumbOf(v View, layout account.DeskLayout) presetThumb {
	left, top, right, bottom := layout.Bounds()
	scale := max((right-left)/thumbWide, (bottom-top)/thumbTall)
	w, h := thumbWide*scale, thumbTall*scale
	x, y := left-(w-(right-left))/2, top-(h-(bottom-top))/2
	edge, gap, dot := thumbEdge*scale, thumbGap*scale, thumbDot*scale

	thumb := presetThumb{ViewBox: fmt.Sprintf("%g %g %g %g", x-edge-2*gap, y-edge-2*gap, w+2*edge+4*gap, h+2*edge+4*gap)}
	for _, side := range []struct {
		id         string
		x, y, w, h float64
	}{
		{"top", x - edge - gap, y - edge - gap, w + 2*edge + 2*gap, edge},
		{"bottom", x - edge - gap, y + h + gap, w + 2*edge + 2*gap, edge},
		{"left", x - edge - gap, y, edge, h},
		{"right", x + w + gap, y, edge, h},
	} {
		thumb.Rects = append(thumb.Rects, presetRect{X: side.x, Y: side.y, W: side.w, H: side.h, Kind: "edge"})
		at := gap
		for _, id := range layout.Docks[side.id] {
			// O ícone de quem está na mesa não aparece na borda, menos o sino.
			if id != inboxModule && layout.Has(id) {
				continue
			}
			mark := presetRect{X: side.x + (edge-dot)/2, Y: side.y + at, W: dot, H: dot, Kind: id}
			if side.w > side.h {
				mark.X, mark.Y = side.x+at, side.y+(edge-dot)/2
			}
			thumb.Rects = append(thumb.Rects, mark)
			at += dot + gap
		}
	}
	icons := map[string]string{}
	for _, module := range gmModules(v) {
		icons[module.ID] = module.Icon
	}
	for _, m := range layout.Modules {
		thumb.Rects = append(thumb.Rects, presetRect{X: m.X, Y: m.Y, W: m.W - 0.35, H: m.H - 0.35, Kind: m.ID, Icon: icons[m.ID]})
	}
	return thumb
}
