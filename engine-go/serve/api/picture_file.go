package api

import (
	"errors"
	"net/http"

	"t20engine/app"
	"t20engine/app/pictures"

	"github.com/go-chi/chi/v5"
)

// handlePicture serve os bytes de uma imagem enviada, pelo id dela, a quem entrou.
//
// O cache é para sempre porque o id É o conteúdo: trocar a imagem do personagem troca o endereço. O `nosniff` prende o
// navegador ao tipo que saiu dos bytes (`picture.Check`).
func (s *Server) handlePicture(w http.ResponseWriter, r *http.Request) {
	served, err := pictures.NewReads(s.gestureTx).Picture(r.Context(), chi.URLParam(r, "imagem"))
	if errors.Is(err, app.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", served.MediaType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	_, _ = w.Write(served.Content)
}
