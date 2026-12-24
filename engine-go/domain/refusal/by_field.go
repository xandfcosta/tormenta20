// Package refusal é a RECUSA de um formulário como a regra a diz: por campo, na frase que a pessoa lê. Como ela é
// desenhada numa resposta HTTP é do `infra/httpio`, e numa tela, da cena.
package refusal

// ByField é a recusa por campo: nome do campo → as frases que a pessoa lê.
//
//	errs := refusal.ByField{"name": {"O nome é obrigatório."}}
type ByField map[string][]string
