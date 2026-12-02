package api

import (
	"context"
	"strconv"
	"testing"
	"time"

	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// A REGRA OPCIONAL CHEGA À FICHA ABERTA NA MESA.
//
// Desligar a carga muda a conta de cada ficha da campanha sem tocar na linha
// dela, e a "Minha ficha" não é região do fluxo: quem a repede é o cliente,
// quando o fluxo manda o aviso `sheet_version`, que é o carimbo da linha. O
// gesto carimba as fichas da mesa, como a regra da mesa
// (`TestAChangedRuleWakesTheSheetsAtTheTable`); sem isso a ficha aberta ficava
// com a carga velha.
func TestTheOptionalRuleReachesTheOpenSheet(t *testing.T) {
	f := newSceneFixture(t)
	srv := liveServer(t, f)
	versionOf := func() string {
		row, err := f.s.queries.GetCharacter(context.Background(), f.charID)
		if err != nil {
			t.Fatalf("ler a ficha %d: %v", f.charID, err)
		}
		return row.Updatedat
	}
	opened := versionOf()
	table := opensStream(t, srv, f, f.player, f.tableUrl()+"/fluxo")
	// O CONTROLE: a Mesa do jogador abriu e avisou a versão com que abriu. Sem
	// ele, o silêncio depois não distinguiria o aviso que faltou de um fluxo que
	// nunca abriu — e o aviso de abertura passaria pelo do gesto.
	table.waitsFor(t, 3*time.Second, "a Mesa do jogador não avisou a versão com que abriu, "+opened, containing(opened))

	f.posts(t, f.gm, "/campanhas/"+strconv.FormatInt(f.campaignID, 10)+"/regras/carga", "{}")
	stamped := versionOf()
	if stamped == opened {
		t.Fatalf("o mestre desligou a carga e a ficha %d não foi carimbada: a versão continua %s", f.charID, opened)
	}
	table.waitsFor(t, eventReach, "o mestre desligou a carga e a ficha aberta do jogador não foi avisada da versão "+stamped,
		containing(stamped))
}

// A MESA QUE ABRE DEPOIS DE A FICHA MUDAR AVISA A FICHA.
//
// A página desenhou a ficha com uma versão; até o fluxo abrir — o carregamento,
// ou a reconexão depois de um deploy — a ficha pode ter mudado, e nenhum evento
// dessa mudança alcança um fluxo que ainda não assinou. Por isso o fluxo AVISA a
// versão ao abrir, e quem decide se repede é o cliente, que compara com a versão
// que desenhou (`sheetVersionGuard`).
//
// Era a mesma corrida que fazia o `TestTheOptionalRuleReachesTheOpenSheet`
// reprovar de vez em quando: a versão era SEMEADA calada depois do primeiro
// quadro, e um carimbo que caísse entre o quadro e a semente virava "já avisado"
// sem nunca ter sido.
func TestTheTableThatOpensAfterTheSheetChangedAnnouncesIt(t *testing.T) {
	f := newSceneFixture(t)
	srv := liveServer(t, f)
	stamp := dbvalue.IsoAt(time.Now().Add(time.Hour))
	if err := f.s.queries.TouchCharacter(context.Background(), sqlcgen.TouchCharacterParams{UpdatedAt: stamp, ID: f.charID}); err != nil {
		t.Fatalf("carimbar a ficha %d: %v", f.charID, err)
	}

	table := opensStream(t, srv, f, f.player, f.tableUrl()+"/fluxo")
	table.waitsFor(t, 3*time.Second, "a ficha mudou antes de a Mesa abrir, e o fluxo não avisou a versão "+stamp,
		containing(stamp))
}
