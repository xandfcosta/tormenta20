package api

import (
	"context"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/journal"
)

// O PV do rastreador É o PV da ficha, e ele atravessa uma PORTA.
//
// Este arquivo implementa `live.SheetPort`. Os métodos moram deste lado porque
// a regra do dano — drenar os PV temporários antes dos reais — é da FICHA, e um
// pacote do regime ao vivo não pode conhecê-la. O regime declara o que precisa;
// quem entrega fica aqui.
//
// A LINHA DO PERSONAGEM é a fonte, e não um blob no estado da sessão. Com duas
// fontes a mesma tela mostra 52/95 na iniciativa e 57/95 no card do grupo, e o
// caminho do socket ignora PV TEMPORÁRIOS: bater 5 num personagem com Armadura
// Arcana cobraria dos PV reais, enquanto o mesmo 5 pela ficha drena o pool
// primeiro — duas regras para a mesma pancada. NPC continua vivendo só no
// rastreador: não há ficha atrás dele.

// sheetVitals é quem cumpre a porta. Guarda só o que precisa — as queries e um
// jeito de pedir o motor do momento — em vez de um `*Server` inteiro: uma porta
// que recebesse o servidor não seria porta, seria o acoplamento de antes com
// outro nome.
//
// O motor vem por FUNÇÃO e não por valor porque o `primeCatalogs` o troca depois
// do `NewServer`: um ponteiro copiado na montagem seria o motor de antes, que é
// a mesma armadilha que aquele método documenta para a cena da Mesa.
type sheetVitals struct {
	gestureTx journal.GestureTx
	catalogs  func() *engine.Catalogs
	// touched avisa que a ficha foi gravada — o `CharacterChanged` dela, pelo `journal.AfterCommit`: depois
	// do commit dentro de um gesto, na hora fora dele. Todo método que grava a ficha chama o `touched`.
	touched func(ctx context.Context, characterID int64)
}

// touch avisa que a ficha `charID` foi gravada, com o contexto do gesto que a gravou.
func (v sheetVitals) touch(ctx context.Context, charID int64) {
	if v.touched != nil {
		v.touched(ctx, charID)
	}
}

// PoolsOf cumpre a metade de LEITURA da porta: o poço derivado de cada
// personagem da fila.
//
// Ela traduz o `sheet.Pools` no `live.VitalPool` porque o regime não pode
// conhecer o tipo da ficha — é o mesmo motivo de a porta existir.
func (v sheetVitals) PoolsOf(
	ctx context.Context, charIDs []int64,
) (map[int64]live.VitalPool, error) {
	pools, err := sheet.PoolsForCharacters(ctx, v.gestureTx.Queries(ctx), v.catalogs(), charIDs)
	if err != nil {
		return nil, err
	}
	fromQueue := make(map[int64]live.VitalPool, len(pools))
	for id, p := range pools {
		fromQueue[id] = live.VitalPool{
			HpMax: p.HpMax, HpCurrent: p.HpCurrent,
			MpMax: p.MpMax, MpCurrent: p.MpCurrent, TempMp: p.TempMp,
		}
	}
	return fromQueue, nil
}

// ConditionsOf lê as condições ligadas na ficha.
func (v sheetVitals) ConditionsOf(ctx context.Context, charID int64) ([]string, error) {
	return v.gestureTx.Queries(ctx).ListCharacterActiveConditions(ctx, charID)
}

// spellLabel é o nome que a MESA lê. Sem verbete, o id serve: um extrato que
// diz "velocidade" ainda responde qual efeito caiu, e um extrato vazio não.
//
// Ele mora AQUI e não no motor porque o `engine.Catalogs` não carrega magias —
// e é por isso que a aba Efeitos da ficha mostra "velocidade (cena)" no lugar
// do nome até hoje. Consertar aquilo é mexer no que o motor carrega, e é outra
// fatia.
func spellLabel(catalogID string) string {
	if spell, known := book.SpellByID(catalogID); known && spell.Name != "" {
		return spell.Name
	}
	return catalogID
}
