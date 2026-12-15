package live

import "t20engine/infra/parts"

// DetachedState é uma cópia que não divide NADA com o original. O `CloneState` copia só a fila, e a cena, o
// ataque pendente e as listas continuam apontando para o mesmo lugar: mudar a cópia mudaria o original, e a
// gênese que o diário grava.
func DetachedState(st *SessionRuntimeState) *SessionRuntimeState {
	out := parts.Detached(st)
	out.FillEmptyQueue()
	out.Seq = st.Seq
	return out
}
