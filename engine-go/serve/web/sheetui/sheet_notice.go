package sheetui

import (
	"strconv"

	"github.com/starfederation/datastar-go/datastar"
)

// SheetNotice é o aviso da ficha numa CONEXÃO: o sinal `sheet_version`, que diz a uma ficha aberta que a
// versão dela mudou (ver GLOSSARY, **aviso da ficha**). Os dois fluxos que o dão, a Mesa e a ficha solta,
// leem a versão cada um do seu jeito e a entregam aqui; a regra de QUANDO avisar mora só aqui.
//
// A memória do que já foi avisado é da conexão, e não do servidor: duas abas da mesma pessoa merecem o
// aviso cada uma. E remendo de sinal NÃO é idempotente como o de HTML — repetir a versão a cada quadro
// faria o cliente repedir a ficha sem parar, se não fosse a guarda dele (`sheetVersionGuard`).
//
//	var notice sheetui.SheetNotice
//	notice.Open(sse, row.Updatedat)     // ao abrir
//	notice.Changed(sse, row.Updatedat)  // a cada evento que mexeu na ficha
type SheetNotice struct {
	told string
}

// Open avisa a versão de agora, mesmo que a página tenha acabado de desenhá-la. Entre desenhar e o fluxo
// assinar — o carregamento, a reconexão depois de um deploy — a ficha pode ter mudado sem evento que
// alcance o fluxo, e semear a versão calada como "já avisada" perdia essa mudança. O aviso de uma versão
// que a página já tem não custa nada: a guarda do cliente só repede quando ela difere da desenhada.
func (n *SheetNotice) Open(sse *datastar.ServerSentEventGenerator, version string) error {
	n.told = ""
	return n.Changed(sse, version)
}

// Changed avisa a versão só quando ela difere da última avisada nesta conexão. Versão vazia é quem não
// tem ficha ali (o mestre, o jogador sem personagem), e não recebe nada. O envio que falhou devolve o
// erro e não conta como avisado.
func (n *SheetNotice) Changed(sse *datastar.ServerSentEventGenerator, version string) error {
	if version == "" || version == n.told {
		return nil
	}
	if err := sse.PatchSignals([]byte(`{"sheet_version":` + strconv.Quote(version) + `}`)); err != nil {
		return err
	}
	n.told = version
	return nil
}
