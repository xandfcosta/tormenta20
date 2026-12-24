package campaign

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"t20engine/infra/events"
	"t20engine/infra/journal"

	"t20engine/app"
	"t20engine/domain/creature"
	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
)

// O ELENCO DE NPCs de uma campanha — a tabela `campaign_creatures`.
//
// # Por que ele tem dono, e por que o dono é a CAMPANHA
//
// O NPC preparado na quinta sobrevive à sessão de sábado: a linha é do acervo da
// campanha, e a Mesa é UMA ENTRADA do gesto, não a proprietária. Antes disto a
// tabela tinha dois donos — a cena da Mesa escrevia quatro vezes e o
// `app/initiative` clonava blocos —, e a conferência de campanha existia nos
// dois, com um comentário na cena avisando contra exatamente isso: *"Duas cópias
// dariam duas travas, e a que envelhecesse seria a de menos uso"*. Ele estava a
// dois arquivos da segunda cópia (ALE-353).
//
// # A trava é uma só, e é a do dono da campanha
//
// O id do NPC vem do CAMINHO ou do rascunho, e os dois são digitáveis. Sem
// conferir a campanha, o mestre de uma mesa alcança o elenco de outra — e o
// elenco é o material mais privado que um mestre tem. Aqui ela vale para os
// quatro gestos, e devolve recusa TIPADA: quem traduz para frase é a cena, que
// é o que o `serve/web/table/session.go` já faz com os outros casos de uso.

// SaveNPC grava um NPC NOVO no elenco e devolve o id dele.
//
// A VALIDAÇÃO e a NORMALIZAÇÃO ficam aqui, e não em quem monta o bloco: os dois
// caminhos que criam NPC — copiar um verbete do bestiário e escrever do zero no
// editor — faziam as duas na cena, cada um por sua conta. O que difere entre
// eles é de onde o bloco VEM; o que é um bloco válido é uma regra só.
func (cmds Commands) SaveNPC(
	ctx context.Context, who app.Caller, campaignID int64, name string, block creature.Block,
) (int64, error) {
	var id int64
	err := cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) error {
		blob, err := validBlockJSON(name, block)
		if err != nil {
			return err
		}
		return cmds.gestureTx.Do(ctx, "guardar o npc", func(ctx context.Context) (err error) {
			if id, err = db.CampaignRows.NextID(ctx, cmds.gestureTx.Conn(ctx), "campaign_creatures"); err != nil {
				return err
			}
			return recordCampaignFacts(ctx, cmds.gestureTx.Queries(ctx), campaign,
				NPCAdded{ID: id, Name: name, Block: json.RawMessage(blob)})
		})
	})
	if err != nil {
		return 0, err
	}
	journal.Publish(ctx, cmds.bus, events.CastChanged{CampaignID: campaignID})
	return id, nil
}

// RewriteNPC reescreve um NPC que já está no elenco.
func (cmds Commands) RewriteNPC(
	ctx context.Context, who app.Caller, campaignID, npcID int64, name string, block creature.Block,
) error {
	err := cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) error {
		blob, err := validBlockJSON(name, block)
		if err != nil {
			return err
		}
		if _, err := cmds.npcInCast(ctx, campaign, npcID); err != nil {
			return err
		}
		return cmds.gestureTx.Do(ctx, "reescrever o npc", func(ctx context.Context) error {
			return recordCampaignFacts(ctx, cmds.gestureTx.Queries(ctx), campaign,
				NPCRewritten{ID: npcID, Name: name, Block: json.RawMessage(blob)})
		})
	})
	if err != nil {
		return err
	}
	journal.Publish(ctx, cmds.bus, events.CastChanged{CampaignID: campaignID})
	return nil
}

// EraseNPC tira o NPC do elenco e devolve o nome dele.
//
// NÃO mexe na FILA, e a separação é do desenho: "ele não volta mais" e "ele saiu
// desta cena" são duas perguntas, e juntá-las faria o mestre perder o combatente
// em curso ao arrumar a preparação.
func (cmds Commands) EraseNPC(ctx context.Context, who app.Caller, campaignID, npcID int64) (string, error) {
	var npc sqlcgen.CampaignCreature
	err := cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) (err error) {
		if npc, err = cmds.npcInCast(ctx, campaign, npcID); err != nil {
			return err
		}
		return cmds.gestureTx.Do(ctx, "tirar o npc do elenco", func(ctx context.Context) error {
			return recordCampaignFacts(ctx, cmds.gestureTx.Queries(ctx), campaign, NPCErased{ID: npcID})
		})
	})
	if err != nil {
		return "", err
	}
	journal.Publish(ctx, cmds.bus, events.CastChanged{CampaignID: campaignID})
	return npc.Name, nil
}

// npcInCast é o NPC na campanha REFEITA, lido antes da transação e depois da trava do dono, que é de quem chama:
// o comando decide pelo elenco que a linha do tempo diz, e não pelo da projeção. Quem recusa é ela; a projeção só
// escolhe QUAL recusa, a do NPC que não existe ou a do NPC de outra campanha, que a cena escreve diferente.
func (cmds Commands) npcInCast(ctx context.Context, campaign *CampaignState, npcID int64) (sqlcgen.CampaignCreature, error) {
	npc, found, err := campaign.npc(npcID)
	if err != nil {
		return sqlcgen.CampaignCreature{}, err
	}
	if found {
		return npc, nil
	}
	if _, err := cmds.gestureTx.Queries(ctx).GetCampaignCreature(ctx, npcID); err == nil {
		return sqlcgen.CampaignCreature{}, fmt.Errorf("o npc %d não é da campanha %d: %w", npcID, campaign.ID,
			app.ErrForbidden)
	}
	return sqlcgen.CampaignCreature{}, fmt.Errorf("o npc %d não existe: %w", npcID, app.ErrNotFound)
}

// NPCBlock lê UM NPC do elenco, com a trava, e já devolve o bloco desserializado.
//
// É o gargalo de leitura dos outros três: quem escreve passa por aqui primeiro,
// e é isso que faz a conferência de campanha existir UMA vez.
func (reads Reads) NPCBlock(
	ctx context.Context, who app.Caller, campaignID, npcID int64,
) (sqlcgen.CampaignCreature, creature.Block, error) {
	var block creature.Block
	if _, err := reads.access.OwnedCampaign(ctx, who, campaignID); err != nil {
		return sqlcgen.CampaignCreature{}, block, err
	}
	row, err := reads.gestureTx.Queries(ctx).GetCampaignCreature(ctx, npcID)
	if err != nil {
		return sqlcgen.CampaignCreature{}, block, fmt.Errorf(
			"o npc %d não existe: %w", npcID, app.ErrNotFound)
	}
	if row.Campaignid != campaignID {
		return sqlcgen.CampaignCreature{}, block, fmt.Errorf(
			"o npc %d não é da campanha %d: %w", npcID, campaignID, app.ErrForbidden)
	}
	if err := json.Unmarshal([]byte(row.Block), &block); err != nil {
		return row, block, fmt.Errorf("o bloco de %q está ilegível: %w", row.Name, app.ErrRefused)
	}
	return row, block, nil
}

// Cast devolve o elenco inteiro, cru. Quem monta o resumo da tela é a cena — o
// que ela desenha de cada NPC é decisão de apresentação.
func (reads Reads) Cast(ctx context.Context, campaignID int64) ([]sqlcgen.CampaignCreature, error) {
	rows, err := reads.gestureTx.Queries(ctx).ListCampaignCreatures(ctx, campaignID)
	if err != nil {
		return nil, fmt.Errorf("listar o elenco da campanha %d: %w", campaignID, err)
	}
	return rows, nil
}

// CloneNPC copia um NPC do elenco sob outro nome — o "chefe que ganha nome".
//
// Ele morava no `app/initiative`, que é o pacote da FILA: clonar é comando do
// ACERVO, e a fila só era onde o mestre clicava. Era ele a segunda cópia da
// trava de campanha.
//
// Clonar só importa quando o mestre vai EDITAR uma das linhas: sem a cópia, dar
// 30 PV ao chefe daria aos outros três zumbis também, porque o bloco é um MOLDE
// que as linhas dividem. E é o BLOCO e não a ficha: clonar personagem exigiria
// matricular a cópia na campanha, e todo membro aparece no painel do Grupo.
//
// Ela DECIDE e devolve a gravação, como o `ArchivePlace`: a cópia entra no mesmo commit da linha da fila e da peça que
// apontam para ela, e o gesto recusado não deixa no elenco um bloco sem dono. O id se decide aqui, porque a linha da
// fila o carrega, e a gravação confere que ele continua livre: se outro NPC o levou, recusa com
// `journal.ErrTimelineMoved`, e quem copia decide de novo.
//
//	id, record, err := cmds.CloneNPC(ctx, app.Caller{ID: gm}, 3, 12, "Zumbi 2")
func (cmds Commands) CloneNPC(
	ctx context.Context, who app.Caller, campaignID, npcID int64, name string,
) (id int64, record func(context.Context) error, err error) {
	whatFailed := func(err error) error {
		return fmt.Errorf("copiar o npc %d da campanha %d: %w", npcID, campaignID, err)
	}
	campaign, err := cmds.ownedCampaign(ctx, who, campaignID)
	if err != nil {
		return 0, nil, whatFailed(err)
	}
	origin, err := cmds.npcInCast(ctx, campaign, npcID)
	if err != nil {
		return 0, nil, whatFailed(err)
	}
	nextID := func(ctx context.Context) (int64, error) {
		return db.CampaignRows.NextID(ctx, cmds.gestureTx.Conn(ctx), "campaign_creatures")
	}
	if id, err = nextID(ctx); err != nil {
		return 0, nil, whatFailed(err)
	}
	return id, func(ctx context.Context) error {
		free, err := nextID(ctx)
		if err != nil {
			return whatFailed(err)
		}
		if free != id {
			return whatFailed(fmt.Errorf("o id %d, decidido para a cópia, já foi de outro: %w", id, journal.ErrTimelineMoved))
		}
		if err := recordCampaignFacts(ctx, cmds.gestureTx.Queries(ctx), campaign,
			NPCAdded{ID: id, Name: name, Block: json.RawMessage(origin.Block)}); err != nil {
			return whatFailed(err)
		}
		journal.Publish(ctx, cmds.bus, events.CastChanged{CampaignID: campaignID})
		return nil
	}, nil
}

// validBlockJSON é o que TODO bloco atravessa antes de virar linha: a validação
// do livro, a normalização e a serialização.
//
// Um erro de validação sai com `app.ErrRefused` porque é recusa de REGRA — o
// mestre digitou algo que um bloco não pode ter —, e não falha de sistema.
func validBlockJSON(name string, block creature.Block) (string, error) {
	if err := creature.Validate(name, &block); err != nil {
		return "", fmt.Errorf("%w: %w", app.ErrRefused, err)
	}
	creature.Normalize(&block)
	blob, err := json.Marshal(block)
	if err != nil {
		return "", fmt.Errorf("guardar o bloco de %q: %w", name, errors.Join(err, app.ErrRefused))
	}
	return string(blob), nil
}
