package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"t20engine/app"
	"t20engine/app/pictures"
	"t20engine/domain/picture"
	"t20engine/serve/web/routes"

	"github.com/go-chi/chi/v5"
)

// MakePictureVersions faz as versões das imagens até o servidor encerrar. Quem o sobe é o `cmd/api`.
func (s *Server) MakePictureVersions(ctx context.Context) { s.pictureVersions.Run(ctx) }

// handlePicture serve os bytes de uma imagem enviada, pelo id dela, a quem entrou.
//
// O cache é para sempre porque o id É o conteúdo: trocar a imagem do personagem troca o endereço. O `nosniff` prende o
// navegador ao tipo que saiu dos bytes (`picture.Check`).
//
// Com `largura`, ela serve a versão dessa largura. A que não existe leva à original, sem cache: a versão pode estar sendo
// feita, e a próxima visita a encontra.
func (s *Server) handlePicture(w http.ResponseWriter, r *http.Request) {
	id, reads := chi.URLParam(r, "imagem"), pictures.NewReads(s.gestureTx)
	served := picture.Picture{MediaType: picture.WebP}
	var err error
	if asked := r.URL.Query().Get("largura"); asked != "" {
		// O que não é número vira zero, uma largura que nenhuma versão tem.
		width, _ := strconv.Atoi(asked)
		served.Content, err = reads.Version(r.Context(), id, width)
		if errors.Is(err, app.ErrNotFound) {
			w.Header().Set("Cache-Control", "no-store")
			http.Redirect(w, r, routes.Picture(id), http.StatusFound)
			return
		}
	} else {
		served, err = reads.Picture(r.Context(), id)
	}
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
