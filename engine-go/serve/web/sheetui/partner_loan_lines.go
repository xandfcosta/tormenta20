package sheetui

import (
	"strconv"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// O PARCEIRO PASSADO NA TELA (p260): a quem ele pode ir, na linha de quem o tem, e a linha dele em Em vigor, na ficha de quem
// o recebeu.

// passOption é um personagem da campanha que pode receber o parceiro.
type passOption struct {
	Name string
	// Route é o fim do endereço do gesto, e Full diz que o limite dele está cheio: o parceiro chegaria sem somar.
	Route string
	Full  bool
}

// label é o nome no botão, com o aviso de que o parceiro chegaria sem somar.
func (o passOption) label() string {
	if o.Full {
		return o.Name + " · limite cheio, não somaria"
	}
	return o.Name
}

// passListPrefix abre o `$sheet_dialog` da lista de quem pode receber um parceiro, com a chave dele depois.
const passListPrefix = "pass-partner:"

// offerPassing põe na linha a quem o parceiro pode ir, ou o chamar de volta do que já foi.
func offerPassing(line *partnerLine, p engine.Partner, companions []sheet.Companion) {
	if p.HelpsName != "" && !p.Commanded {
		line.CallBack = p.Key()
		return
	}
	if len(companions) == 0 || p.LoanID != 0 || p.HelpsName != "" || p.Absent || p.Idle != "" {
		return
	}
	line.PassTitle = "Passar a outro personagem"
	line.PassHelp = "Ação de movimento no início do seu turno, em alcance curto, até o fim da cena (p260)."
	if p.Commanded {
		line.PassTitle, line.PassHelp = "Mandar ajudar um personagem", "Ele ajuda enquanto a magia durar, ou até você o chamar de volta."
	} else if line.CannotPass = p.LoanRefusal; line.CannotPass != "" {
		return
	}
	line.PassList = passListPrefix + p.Key()
	for _, ally := range companions {
		line.PassTo = append(line.PassTo, passOption{
			Name: ally.Name, Route: strconv.FormatInt(ally.ID, 10) + "/" + p.Key(),
			Full: p.TakesSeat() && ally.FreeSeats != nil && *ally.FreeSeats <= 0,
		})
	}
}

// loanPartnerHome é a linha do parceiro recebido em Em vigor (ver `partnerHome`).
func loanPartnerHome(loanID int64) string { return "loan:" + strconv.FormatInt(loanID, 10) }

// borrowedRow é um parceiro que outro personagem passou a este (p260), em vigor até voltar.
type borrowedRow struct {
	LoanID int64
	From   string
	Line   partnerLine
}

// borrowedRowsOf são os parceiros que outros passaram: eles não têm poder nem item nesta ficha, e moram em Em vigor.
func borrowedRowsOf(dto sheet.CharacterDTO) []borrowedRow {
	if len(dto.BorrowedPartners) == 0 {
		return nil
	}
	partners, limit := partnersOf(dto)
	lines := partnerLinesByHome(partners, limit, nil)
	var rows []borrowedRow
	for _, loan := range dto.BorrowedPartners {
		for _, line := range lines[loanPartnerHome(loan.ID)] {
			rows = append(rows, borrowedRow{LoanID: loan.ID, From: loan.LenderName, Line: line})
		}
	}
	return rows
}
