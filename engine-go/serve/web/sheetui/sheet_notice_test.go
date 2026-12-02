package sheetui

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/starfederation/datastar-go/datastar"
)

// failingWriter é a conexão que caiu: todo envio falha.
type failingWriter struct{ header http.Header }

func (w *failingWriter) Header() http.Header       { return w.header }
func (w *failingWriter) Write([]byte) (int, error) { return 0, errors.New("a conexão caiu") }
func (w *failingWriter) WriteHeader(int)           {}
func (w *failingWriter) Flush()                    {}

// O AVISO DA FICHA segue uma regra só nos dois fluxos que o dão: a versão de agora ao abrir — a página
// pode ter desenhado uma mais velha —, depois só quando ela muda, e nada para quem não tem ficha. Um
// envio que falhou não conta como avisado: contar faria a mudança ser dada por entregue numa tela que
// nunca a recebeu.
func TestTheSheetNoticeTellsTheVersionAtOpenAndThenOnlyWhenItChanges(t *testing.T) {
	recorder := httptest.NewRecorder()
	sse := datastar.NewSSE(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	told := func() int { return strings.Count(recorder.Body.String(), "sheet_version") }

	var notice SheetNotice
	if err := notice.Open(sse, "v1"); err != nil || told() != 1 || !strings.Contains(recorder.Body.String(), `"v1"`) {
		t.Fatalf("ao abrir, avisou %d vez(es) (erro %v); want a versão de agora, v1, uma vez", told(), err)
	}
	if err := notice.Changed(sse, "v1"); err != nil || told() != 1 {
		t.Errorf("a versão não mudou e o aviso saiu de novo (%d avisos, erro %v): o cliente repediria a ficha à toa", told(), err)
	}
	if err := notice.Changed(sse, "v2"); err != nil || told() != 2 || !strings.Contains(recorder.Body.String(), `"v2"`) {
		t.Errorf("a versão mudou para v2 e o aviso não saiu (%d avisos, erro %v)", told(), err)
	}

	var keeperless SheetNotice
	if err := keeperless.Open(sse, ""); err != nil || told() != 2 {
		t.Errorf("quem não tem ficha (versão vazia) recebeu aviso: %d avisos, erro %v", told(), err)
	}

	var dropped SheetNotice
	broken := datastar.NewSSE(&failingWriter{header: http.Header{}}, httptest.NewRequest(http.MethodGet, "/", nil))
	if err := dropped.Open(broken, "v3"); err == nil {
		t.Error("a conexão caiu e o aviso não devolveu erro: o fluxo não saberia que perdeu o leitor")
	}
	if err := dropped.Changed(sse, "v3"); err != nil || told() != 3 {
		t.Errorf("o aviso de v3 falhou e ficou dado por entregue: no envio seguinte ele não saiu (%d avisos, erro %v)", told(), err)
	}
}
