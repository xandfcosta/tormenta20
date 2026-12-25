package sheetui

import "github.com/a-h/templ"

// opensLazyDialog é o clique que abre um diálogo pesado: marca qual está aberto e pede a cena, que volta
// com o corpo dele (`lazyBody`). O `command="show-modal"` do botão abre o diálogo no mesmo toque.
func opensLazyDialog(v View, id string) string {
	return "$sheet_dialog = '" + id + "'; " + sheetGet(v)
}

// togglesLazyList é o toque na dobra de um `<details>` pesado (`open?={ v.OpenDialog == id }`): abrir pede a cena com o
// corpo dela, e fechar só limpa o sinal. O clique chega antes de o navegador virar a dobra, e por isso `open` é o estado de
// antes dele.
func togglesLazyList(v View, id string) string {
	return "if (el.parentElement.open) { $sheet_dialog = '' } else { " + opensLazyDialog(v, id) + " }"
}

// lazyDialogCloses limpa o `$sheet_dialog` quando o diálogo fecha, por qualquer caminho: o X, o Esc, o
// toque no fundo e o `command="close"` disparam o `close` do `<dialog>`.
var lazyDialogCloses = templ.Attributes{"data-on:close": "$sheet_dialog = ''"}
