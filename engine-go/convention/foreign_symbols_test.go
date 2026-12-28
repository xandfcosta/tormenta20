package convention

// foreignSymbols são os nomes que a prosa cita e o código do repositório não tem, cada um com a razão. A entrada que
// ninguém mais cita reprova.
//
// Símbolo NOSSO que foi apagado não entra: a frase diz a regra sem o nome dele, e a história está no `git log`.
//
// Ela mora num arquivo só dela porque o `declaredSymbols` não o lê: a lista de perdões não declara o que perdoa.
var foreignSymbols = map[string]string{
	"DisableCompression": "`http.Transport`: a opção que o teste do gzip evita",
	"ErrNotSupported":    "`net/http`: o que o `ResponseController` devolve quando a pilha não sabe a operação",
	"SetWriteDeadline":   "`http.ResponseController`: a operação que o gzip não atende",
	"WriteTimeout":       "`http.Server`: não é definido de propósito, porque mataria o fluxo SSE",
	"ipNet":              "`net`: o tipo do endereço que a interface devolve",

	"InvalidStateError": "navegador: o `showModal` num diálogo já aberto",
	"NotFoundError":     "navegador: o `setPointerCapture` de um ponteiro inventado",
	"scrollTo":          "navegador: a rolagem que o enquadramento faz sem ele",
	"sessionStorage":    "navegador: a marca de foco do trilho entre duas navegações",
	"rAF":               "abreviação do `requestAnimationFrame`",
	"dragTo":            "Playwright: o arrasto sem passos intermediários",

	"buscaCriatura": "o exemplo do sinal em camelCase que o HTML minuscula e quebra",
}
