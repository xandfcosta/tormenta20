package pictures

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"t20engine/domain/picture"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/imaging"
	"t20engine/infra/journal"
)

// Versions é o trabalho que faz as versões menores das imagens das contas, fora do pedido que as enviou: o mestre vê o mapa
// na hora, e escrever as três de um mapa grande leva segundos (ADR 0022).
type Versions struct {
	gestureTx journal.GestureTx
	awake     chan struct{}
}

func NewVersions(gestureTx journal.GestureTx) *Versions {
	return &Versions{gestureTx: gestureTx, awake: make(chan struct{}, 1)}
}

// Wake diz que há imagem nova. Não espera: o aviso que chega com outro pendente é o mesmo aviso.
func (v *Versions) Wake() {
	select {
	case v.awake <- struct{}{}:
	default:
	}
}

// Run faz as versões que faltam, e volta a olhar a cada aviso, até o servidor encerrar. A primeira olhada pega as que um
// desligamento interrompeu.
func (v *Versions) Run(ctx context.Context) {
	for {
		if err := v.MakeMissing(ctx); err != nil && ctx.Err() == nil {
			log.Printf("versões das imagens: %v (tento de novo na próxima imagem)", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-v.awake:
		}
	}
}

// MakeMissing faz as versões de toda imagem que ainda não as tem, uma imagem por vez: cada uma aberta ocupa dezenas de MB.
func (v *Versions) MakeMissing(ctx context.Context) error {
	for ctx.Err() == nil {
		next, err := v.gestureTx.Queries(ctx).NextPictureWithoutVersions(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("procurar imagem sem versões: %w", err)
		}
		made, err := smallerVersions(next.Content)
		if err != nil {
			// A que não abre fica marcada também: sem isso ela seria a próxima para sempre, e as outras não teriam vez.
			log.Printf("versões da imagem %s: %v (ela fica só com a original)", next.ID, err)
		}
		if err := v.keep(ctx, next.ID, made); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func (v *Versions) keep(ctx context.Context, id string, made map[int][]byte) error {
	return v.gestureTx.Do(ctx, "guardar as versões da imagem", func(ctx context.Context) error {
		q := v.gestureTx.Queries(ctx)
		for width, content := range made {
			err := q.InsertPictureVersion(ctx, sqlcgen.InsertPictureVersionParams{Pictureid: id, Width: int64(width), Content: content})
			if err != nil {
				return fmt.Errorf("guardar a versão de %d pontos da imagem %s: %w", width, id, err)
			}
		}
		if err := q.MarkPictureVersionsMade(ctx, id); err != nil {
			return fmt.Errorf("marcar as versões da imagem %s: %w", id, err)
		}
		return nil
	})
}

func smallerVersions(content []byte) (map[int][]byte, error) {
	original, err := imaging.Open(content)
	if err != nil {
		return nil, err
	}
	made := map[int][]byte{}
	for _, width := range picture.VersionWidths {
		if width >= original.Bounds().Dx() {
			continue
		}
		written, err := imaging.WebP(imaging.Shrink(original, width))
		if err != nil {
			return nil, err
		}
		made[width] = written
	}
	return made, nil
}
