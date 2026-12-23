package sheet

import (
	"errors"
	"fmt"
	"slices"
)

// MONTAR E DESMONTAR (p261): o estado fica guardado até desmontar, como a Forma Selvagem. Quem diz se o personagem
// pode montar é o motor (`engine.Ruleset.MountRefusal`); se ele caiu, quem diz é o mestre, e o jogador desmonta.

// Mount põe o personagem na montaria desta chave (`engine.Partner.Key`). Quem já está numa troca de montaria.
//
//	err := d.Mount("class.cavaleiro.caminho-montaria:cavalo")
func (d *Decision) Mount(key string) error {
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	if dto.Ruleset == nil {
		return fmt.Errorf("a ficha %d chegou sem o mundo dela, e montar pergunta ao motor", dto.ID)
	}
	ec, err := EngineCharacterFrom(dto)
	if err != nil {
		return fmt.Errorf("a ficha %d não chegou ao motor (%v), e montar pergunta a ele", dto.ID, err)
	}
	if refusal := dto.Ruleset.MountRefusal(ec, key); refusal != "" {
		return errors.New(refusal)
	}
	// A montaria CHAMADA sai com o efeito que a chamou, e quem tira o efeito grava o desmontar junto: o fim da cena,
	// o descanso e o Tirar não precisam lembrar dele.
	var presence *int64
	if called := dto.Ruleset.MountPresence(ec, key); called != "" {
		at := slices.IndexFunc(dto.ActiveEffects, func(e EffectDTO) bool { return e.CatalogID == called })
		if at < 0 {
			return fmt.Errorf("a montaria %q é chamada por %q, e a ficha %d não tem o efeito dela", key, called, dto.ID)
		}
		presence = &dto.ActiveEffects[at].ID
	}
	return d.add(Mounted{Partner: key, PresenceEffectID: presence})
}

// Dismount põe o personagem a pé. A pé, não há o que desfazer, e não há fato.
//
//	err := d.Dismount()
func (d *Decision) Dismount() error {
	riding, err := d.sheet.Riding()
	if err != nil || len(riding) == 0 {
		return err
	}
	return d.add(Dismounted{})
}
