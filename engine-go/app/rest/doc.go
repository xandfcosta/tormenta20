// Package rest são os gestos do painel de RECUPERAÇÃO, e os dois não fazem a
// mesma coisa.
//
// O glossário já brigou com essa confusão e ganhou (ALE-233): **`rest` é o
// PAINEL**, e dentro dele mora UMA ação de descanso — o **descanso de dia**, que
// é a palavra do livro (T20 p106) e devolve PV e PM. A outra, **expirar efeitos
// de cena**, não devolve ponto nenhum: ela encerra a duração "cena". Os nomes
// daqui seguem essa divisão, e nenhum chama a primeira de descanso.
//
// # A REGRA não está aqui
//
// O que a cena, o dia e a noite fazem com a ficha são passos da decisão dela
// (`domain/sheet/rest_decisions.go`). O que este pacote faz é autorizar,
// escolher as fichas e gravá-las num commit.
package rest
