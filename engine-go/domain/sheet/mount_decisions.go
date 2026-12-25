package sheet

import (
	"errors"
	"fmt"

	"t20engine/domain/engine"
)

// MONTAR E DESMONTAR (p261): o estado fica guardado até desmontar, como a Forma Selvagem. Quem diz se o personagem
// pode montar é o motor (`engine.Partner.MountRefusal`); se ele caiu, quem diz é o mestre, e o jogador desmonta.

// Mount põe o personagem na montaria desta chave (`engine.Partner.Key`). Quem já está numa troca de montaria.
//
//	err := d.Mount("class.cavaleiro.caminho-montaria:cavalo")
func (d *Decision) Mount(key string) error {
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	partners, err := partnersOnSheet(dto, "montar")
	if err != nil {
		return err
	}
	mount, found := engine.PartnerWithKey(partners, key)
	if !found {
		return fmt.Errorf("a ficha não tem o parceiro %q para montar", key)
	}
	if mount.MountRefusal != "" {
		return errors.New(mount.MountRefusal)
	}
	// A montaria CHAMADA, por um Usar ou por uma magia, sai com o efeito que a trouxe, e quem tira o efeito grava o
	// desmontar junto: o fim da cena, o descanso e o Tirar não precisam lembrar dele.
	var presence *int64
	if mount.PresenceEffectID != 0 {
		presence = &mount.PresenceEffectID
	}
	return d.add(Mounted{Partner: key, PresenceEffectID: presence})
}

// Dismount põe o personagem a pé. A pé, não há o que desfazer, e não há fato.
//
//	err := d.Dismount()
func (d *Decision) Dismount() error {
	if d.sheet.Riding == nil {
		return nil
	}
	return d.add(Dismounted{})
}
