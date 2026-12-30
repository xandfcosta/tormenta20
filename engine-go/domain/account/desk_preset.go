package account

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// OS PRESETS DA MESA (ver GLOSSARY): um arranjo da tela do mestre com nome, guardado na conta. O que é cada módulo
// quem sabe é a tela; aqui ele é um id, um lugar e um tamanho.

// DeskPreset é um preset. ID zero é um dos que vêm com o app, e esse não se apaga.
type DeskPreset struct {
	ID     int64
	Name   string
	Layout DeskLayout
}

// DeskLayout é o que o preset guarda: os módulos na mesa, e a borda ou barra de cada um. É a forma que a ilha escreve
// e lê (`SavedDesk`, em `lib/desk-layout.ts`), sem a vista: quem carrega o preset vê a mesa inteira.
type DeskLayout struct {
	Modules []DeskModule        `json:"modules"`
	Docks   map[string][]string `json:"docks"`
}

// DeskModule é um módulo posto na mesa, em células. Com fração, porque a mesa de quem nunca a arrumou enche a janela.
type DeskModule struct {
	ID string  `json:"id"`
	X  float64 `json:"x"`
	Y  float64 `json:"y"`
	W  float64 `json:"w"`
	H  float64 `json:"h"`
}

// Has diz se o módulo está na mesa.
func (l DeskLayout) Has(id string) bool {
	return slices.ContainsFunc(l.Modules, func(m DeskModule) bool { return m.ID == id })
}

// Bounds é a caixa que envolve os módulos da mesa: esquerda, topo, direita e pé.
func (l DeskLayout) Bounds() (left, top, right, bottom float64) {
	for i, m := range l.Modules {
		if i == 0 {
			left, top, right, bottom = m.X, m.Y, m.X+m.W, m.Y+m.H
			continue
		}
		left, top = min(left, m.X), min(top, m.Y)
		right, bottom = max(right, m.X+m.W), max(bottom, m.Y+m.H)
	}
	return left, top, right, bottom
}

const (
	longestPresetName = 30
	// deskReach é até onde um módulo pode estar, e widestModule o quanto ele pode medir: folga sobre qualquer mesa
	// que se arrume com a mão, e um fim para o que chega pela rota.
	deskReach    = 10_000
	widestModule = 500
)

var deskSides = []string{"left", "top", "bottom", "right"}

// CheckDeskPreset devolve o nome como ele se guarda, ou a recusa que a pessoa lê. `reserved` são os nomes dos que vêm
// com o app, e quem os sabe é a tela.
//
//	name, err := account.CheckDeskPreset(" Emboscada ", layout, nil) // "Emboscada"
func CheckDeskPreset(name string, layout DeskLayout, reserved []string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("dê um nome ao preset")
	}
	if n := utf8.RuneCountInString(name); n > longestPresetName {
		return "", fmt.Errorf("o nome do preset tem %d letras, e cabem %d", n, longestPresetName)
	}
	for _, builtin := range reserved {
		if strings.EqualFold(builtin, name) {
			return "", fmt.Errorf("%s já vem com o app: escolha outro nome", builtin)
		}
	}
	if len(layout.Modules) == 0 {
		return "", fmt.Errorf("a mesa está vazia: ponha um módulo nela antes de guardar")
	}
	seen := map[string]bool{}
	for _, m := range layout.Modules {
		if m.ID == "" || seen[m.ID] {
			return "", fmt.Errorf("o módulo %q aparece sem nome ou duas vezes na mesa", m.ID)
		}
		seen[m.ID] = true
		if max(m.X, -m.X, m.Y, -m.Y) > deskReach || min(m.W, m.H) <= 0 || max(m.W, m.H) > widestModule {
			return "", fmt.Errorf("o módulo %q está em (%g,%g) com %g×%g células, fora do que a mesa aceita", m.ID, m.X, m.Y, m.W, m.H)
		}
	}
	for side := range layout.Docks {
		if !slices.Contains(deskSides, side) {
			return "", fmt.Errorf("a mesa não tem a borda %q; ela tem %s", side, strings.Join(deskSides, ", "))
		}
	}
	return name, nil
}
