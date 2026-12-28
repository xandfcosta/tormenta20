package assets

import (
	"testing"
	"testing/fstest"
)

// O DÍGITO MUDA COM O CONTEÚDO, e só com ele. Se variasse entre dois boots do mesmo binário, todo reinício jogaria
// fora o cache de todo mundo; se não variasse com o arquivo, um deploy serviria a folha velha como imutável.
func TestTheDigestFollowsTheContent(t *testing.T) {
	tree := func(sheet string) fstest.MapFS {
		return fstest.MapFS{"static/app.css": {Data: []byte(sheet)}, "static/scene.js": {Data: []byte("x")}}
	}
	before := digest(tree("a{}"))
	if again := digest(tree("a{}")); again != before {
		t.Errorf("o dígito mudou entre duas leituras do mesmo conteúdo: %q e %q", before, again)
	}
	if after := digest(tree("b{}")); after == before {
		t.Errorf("a folha mudou e o dígito continuou %q: o navegador ficaria com a velha", before)
	}
	if version != digest(files) || version == "" {
		t.Errorf("a versão servida é %q, e não o dígito do que está embutido", version)
	}
}

// O CONTROLE de que o embed alcançou alguma coisa: uma árvore vazia daria um
// dígito estável e um `Handler` que responde 404 para tudo, e os dois passariam
// calados.
func TestTheEmbeddedTreeHasTheFilesThePageAsksFor(t *testing.T) {
	for _, file := range []string{"static/app.css", "static/scene.js", "static/favicon.svg"} {
		if _, err := files.ReadFile(file); err != nil {
			t.Errorf("%s não está embutido: %v", file, err)
		}
	}
}

func TestTheURLCarriesTheVersion(t *testing.T) {
	if got := URL("scene.js"); got != "/static/scene.js?v="+version {
		t.Errorf("URL(scene.js) = %q", got)
	}
}
