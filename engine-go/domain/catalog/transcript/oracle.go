package transcript

import (
	"fmt"
	"reflect"
)

// FirstDifference aponta o primeiro verbete em que a leitura em Go de um recurso difere da do JSON dele, para a
// falha do oráculo dizer onde procurar. Serve aos oráculos do motor e do `book`, que comparam o leitor em Go com o
// `ResourceJSON` decodificado. O uso está no `TestEveryResourceTheBookReadsInGoMatchesItsJSON`: quando o
// `reflect.DeepEqual` reprova, a mensagem diz o verbete e mostra os dois lados.
func FirstDifference(got, want any) string {
	g, w := reflect.ValueOf(got), reflect.ValueOf(want)
	if g.Kind() == reflect.Map && w.Kind() == reflect.Map {
		if g.Len() != w.Len() {
			return fmt.Sprintf("o Go tem %d verbetes e o JSON %d", g.Len(), w.Len())
		}
		for _, key := range w.MapKeys() {
			if gv := g.MapIndex(key); !gv.IsValid() || !reflect.DeepEqual(gv.Interface(), w.MapIndex(key).Interface()) {
				return fmt.Sprintf("verbete %v:\nGo   %+v\nJSON %+v", key, gv, w.MapIndex(key))
			}
		}
		return "a diferença não está nos verbetes"
	}
	if g.Kind() != reflect.Slice || w.Kind() != reflect.Slice {
		return fmt.Sprintf("o recurso não é lista nem mapa:\nGo   %+v\nJSON %+v", got, want)
	}
	if g.Len() != w.Len() {
		return fmt.Sprintf("o Go tem %d verbetes e o JSON %d", g.Len(), w.Len())
	}
	for i := range g.Len() {
		if !reflect.DeepEqual(g.Index(i).Interface(), w.Index(i).Interface()) {
			return fmt.Sprintf("verbete %d:\nGo   %+v\nJSON %+v", i, g.Index(i).Interface(), w.Index(i).Interface())
		}
	}
	return "a diferença não está nos verbetes"
}
