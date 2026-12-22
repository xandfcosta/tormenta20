package sheetui

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"

	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// OS GESTOS DA FICHA QUE JÁ SÃO CASO DE USO (ADR 0017): a rota lê o pedido do caminho e chama o comando, que
// confere quem pede, decide e grava. Eles passam pelo `sheetUseCase`, que não abre transação.

// touchesVital soma o passo ao PV ou ao PM. Ver `character.Commands.TouchVital`.
func touchesVital(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	step, err := uRLStep(r)
	if err != nil {
		return err
	}
	return s.commands.TouchVital(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "qual"), step)
}

// touchesTempVital soma ou tira os temporários do PV ou do PM. O sinal do passo diz qual.
func touchesTempVital(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	step, err := uRLStep(r)
	if err != nil {
		return err
	}
	return s.commands.TouchTempVital(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "qual"), step)
}

// spendsVital é o "Dano" e o "Gastar" do diálogo, que drenam os temporários primeiro.
func spendsVital(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	amount, err := uRLStep(r)
	if err != nil {
		return err
	}
	return s.commands.SpendVital(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "qual"), amount)
}

// sacrificesThePartner é o "Dano, sacrificando o cadáver" do diálogo do PV: metade do dano, e o parceiro sai.
func sacrificesThePartner(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	damage, err := uRLStep(r)
	if err != nil {
		return err
	}
	return s.commands.SacrificeThePartner(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "chamada"), damage)
}

// setAttributeValue grava o valor livre que o diálogo do atributo escreveu. O `−` e o `+` mandam o valor
// já calculado, então o gesto é um só, e a recusa de um POST escrito à mão é a mesma do campo.
func setAttributeValue(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	written, err := url.PathUnescape(chi.URLParam(r, "valor"))
	if err != nil {
		return fmt.Errorf("%q não é um valor válido", chi.URLParam(r, "valor"))
	}
	value, err := sheet.AttributeValueRead(written)
	if err != nil {
		return err
	}
	return s.commands.SetAttribute(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "atributo"), value)
}

// entersClass dá o 1º nível numa classe que o personagem ainda não tem. Ver `character.Commands.EnterClass`.
func entersClass(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	class, err := url.PathUnescape(chi.URLParam(r, "classe"))
	if err != nil {
		return fmt.Errorf("classe %q não é um nome válido", chi.URLParam(r, "classe"))
	}
	return s.commands.EnterClass(r.Context(), s.caller(r), row.ID, class)
}

// changesLevel sobe ou desce UMA CLASSE, e o nível do personagem, que é a soma delas, acompanha. Ver
// `character.Commands.ChangeLevel`.
func changesLevel(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	step, err := uRLStep(r)
	if err != nil {
		return err
	}
	class, err := url.PathUnescape(chi.URLParam(r, "classe"))
	if err != nil {
		return fmt.Errorf("classe %q não é um nome válido", chi.URLParam(r, "classe"))
	}
	return s.commands.ChangeLevel(r.Context(), s.caller(r), row.ID, class, step)
}
