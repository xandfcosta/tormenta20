package live

import (
	"errors"
	"fmt"
	"slices"
)

// OS FATOS DA CENA, decididos pelas regras de `scene.go`; o `applyTo` é o único lugar que muda o estado (ver os fatos
// do teste estendido). Quem muda a cena troca o PONTEIRO por uma cópia mudada, e não muda a cena que o estado
// apontava (`changedScene`).

// SceneOpened é a cena que o mestre abriu, com o número dela na sessão. Com uma cena aberta, o `SceneClosed` vem
// antes dele na mesma gravação: é a interrupção do livro (p252).
type SceneOpened struct {
	Kind   SceneKind `json:"kind"`
	Number int       `json:"number"`
}

func (SceneOpened) FactKind() string { return "scene-opened" }

func (f SceneOpened) applyTo(st *SessionRuntimeState) error {
	if st.InScene() {
		return fmt.Errorf("a cena %d abre com a cena %d aberta, e o fato que a encerra vem antes", f.Number, st.Scene.Number)
	}
	st.ScenesSoFar = f.Number
	st.Scene = &Scene{Kind: f.Kind, Number: f.Number, StandardLeft: true, MovementLeft: true}
	return nil
}

// SceneClosed é a cena encerrada: o combate volta ao começo, e a fila fica.
type SceneClosed struct{}

func (SceneClosed) FactKind() string { return "scene-closed" }

func (SceneClosed) applyTo(st *SessionRuntimeState) error {
	if !st.InScene() {
		return errors.New("o fato encerra a cena, e não há cena aberta")
	}
	st.Scene = nil
	st.Round = 0
	st.TurnIndex = -1
	st.TurnsTaken = 0
	return nil
}

// UnarmedMissMarked é o erro desarmado que o mestre disse, do lutador contra o oponente: Misses é a conta que ficou
// (p76).
type UnarmedMissMarked struct {
	Attacker string `json:"attacker"`
	Target   string `json:"target"`
	Misses   int    `json:"misses"`
}

func (UnarmedMissMarked) FactKind() string { return "unarmed-miss-marked" }

func (f UnarmedMissMarked) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "o erro do Até Acertar", func(scene *Scene) error {
		marks := slices.Clone(scene.UntilHit)
		if i := slices.IndexFunc(marks, sameUntilHit(f.Attacker, f.Target)); i >= 0 {
			marks[i].Misses = f.Misses
		} else {
			marks = append(marks, UntilHitMark{Attacker: f.Attacker, Target: f.Target, Misses: f.Misses})
		}
		scene.UntilHit = marks
		return nil
	})
}

// UntilHitCleared são os erros do lutador apagados, contra todo oponente: ele acertou (p76).
type UntilHitCleared struct {
	Attacker string `json:"attacker"`
}

func (UntilHitCleared) FactKind() string { return "until-hit-cleared" }

func (f UntilHitCleared) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "apagar o Até Acertar", func(scene *Scene) error {
		mine := func(m UntilHitMark) bool { return m.Attacker == f.Attacker }
		if !slices.ContainsFunc(scene.UntilHit, mine) {
			return fmt.Errorf("a linha %q não tem erro do Até Acertar a apagar", f.Attacker)
		}
		scene.UntilHit = slices.DeleteFunc(slices.Clone(scene.UntilHit), mine)
		return nil
	})
}

// ManaStolenMarked é o Roubo de Mana do ladino contra o alvo nesta cena: uma vez por cena contra a mesma criatura
// (p74).
type ManaStolenMarked struct {
	Thief  string `json:"thief"`
	Target string `json:"target"`
}

func (ManaStolenMarked) FactKind() string { return "mana-stolen-marked" }

func (f ManaStolenMarked) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "o Roubo de Mana", func(scene *Scene) error {
		key := f.Thief + "|" + f.Target
		if slices.Contains(scene.ManaStolen, key) {
			return fmt.Errorf("a linha %q já roubou mana de %q nesta cena", f.Thief, f.Target)
		}
		scene.ManaStolen = append(slices.Clone(scene.ManaStolen), key)
		return nil
	})
}

// BannerFolded é a faixa do Estandarte que o mestre recolheu até o fim da cena (p54).
type BannerFolded struct {
	KnightID int64 `json:"knightId"`
}

func (BannerFolded) FactKind() string { return "banner-folded" }

func (f BannerFolded) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "a faixa do Estandarte", func(scene *Scene) error {
		if slices.Contains(scene.BannersDone, f.KnightID) {
			return fmt.Errorf("a faixa do cavaleiro %d já foi recolhida nesta cena", f.KnightID)
		}
		scene.BannersDone = append(slices.Clone(scene.BannersDone), f.KnightID)
		return nil
	})
}

// changedScene troca a cena do estado por uma cópia que `change` mudou. Sem cena, o fato de `what` não tem onde
// morar, e é recusa.
func changedScene(st *SessionRuntimeState, what string, change func(*Scene) error) error {
	if !st.InScene() {
		return fmt.Errorf("%s só existe em cena, e não há cena aberta", what)
	}
	scene := *st.Scene
	if err := change(&scene); err != nil {
		return err
	}
	st.Scene = &scene
	return nil
}

// sameUntilHit acha a marca do Até Acertar do lutador contra o oponente.
func sameUntilHit(attacker, target string) func(UntilHitMark) bool {
	return func(m UntilHitMark) bool { return m.Attacker == attacker && m.Target == target }
}
