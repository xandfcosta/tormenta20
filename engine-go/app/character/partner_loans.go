package character

import (
	"context"
	"fmt"
	"slices"

	"t20engine/app"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// PASSAR UM PARCEIRO (p260). O empréstimo se grava só na ficha de quem passa (`sheet.PartnerLent`), e aqui mora o que cruza
// as duas: a leitura da ficha de quem recebe, e o aviso a ela quando o empréstimo muda.

// LendPartner passa o parceiro da chave a outro personagem da campanha (`sheet.Decision.LendPartner`), e cobra a ação de
// movimento da vez. Quem alcança a ficha do dono do parceiro basta: o aliado não confirma (decisão do dono).
//
//	err := cmds.LendPartner(ctx, who, 7, "class.druida.companheiro-animal:guardiao", 8)
func (cmds Commands) LendPartner(ctx context.Context, who app.Caller, characterID int64, key string, allyID int64) error {
	return cmds.decideOnTheTurn(ctx, who, characterID, "passar o parceiro",
		func(d *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error) {
			lends := func() error { return d.LendPartner(key, allyID) }
			charges, err := sheet.PassingCostsMovement(*dto, key)
			if err != nil {
				return nil, err
			}
			if !charges {
				return nil, lends()
			}
			return cmds.costsTheTurn(ctx, characterID, engine.TurnCharge{Action: engine.ActionMovement}, withoutRoll(lends))
		})
}

// CallPartnerBack traz de volta o parceiro passado (`sheet.Decision.CallPartnerBack`). O livro não cobra ação disso.
//
//	err := cmds.CallPartnerBack(ctx, who, 7, "class.druida.companheiro-animal:guardiao")
func (cmds Commands) CallPartnerBack(ctx context.Context, who app.Caller, characterID int64, key string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "chamar o parceiro de volta",
		func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.CallPartnerBack(key) })
}

// ReturnBorrowedPartner é quem recebeu o parceiro dispensando-o. O fato vai à ficha de quem o passou, e a permissão é a da
// ficha `characterID`, de quem o recebeu: ela só alcança o empréstimo feito a ela.
//
//	err := cmds.ReturnBorrowedPartner(ctx, who, 8, 12)
func (cmds Commands) ReturnBorrowedPartner(ctx context.Context, who app.Caller, characterID, loanID int64) error {
	q := cmds.gestureTx.Queries(ctx)
	_, dto, err := DecideOnSheet(ctx, q, cmds.catalogs, characterID)
	if err != nil {
		return err
	}
	if err := reaches(ctx, q, who, dto.ID, dto.OwnerID, dto.CampaignID); err != nil {
		return err
	}
	at := slices.IndexFunc(dto.BorrowedPartners, func(l engine.PartnerLoan) bool { return l.ID == loanID })
	if at < 0 {
		return fmt.Errorf("%s não tem o parceiro passado %d: %w", dto.Name, loanID, app.ErrRefused)
	}
	alreadyAllowed := func(sheet.CharacterDTO) error { return nil }
	_, err = cmds.recordedWhenAllowed(ctx, dto.BorrowedPartners[at].LenderID, "devolver o parceiro", alreadyAllowed,
		onlyTheSheet(func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.ReturnLoan(loanID, characterID) }))
	return err
}

// tellTheAllies carimba e avisa a ficha de cada aliado cujo parceiro recebido mudou com a decisão gravada: o bônus dele
// mora nesta ficha, e sem o aviso a dele continuaria aberta com o número antigo.
func tellTheAllies(
	ctx context.Context, q *sqlcgen.Queries, opened *OpenedSheet, sheetChanged func(context.Context, int64),
) error {
	for _, allyID := range opened.alliesTouched() {
		if err := q.TouchCharacter(ctx, sqlcgen.TouchCharacterParams{UpdatedAt: dbvalue.NowISO(), ID: allyID}); err != nil {
			return fmt.Errorf("carimbar a ficha %d, que recebeu ou devolveu um parceiro: %w", allyID, err)
		}
		sheetChanged(ctx, allyID)
	}
	return nil
}

// alliesTouched são os personagens que ganharam ou perderam um parceiro passado nesta decisão.
func (o *OpenedSheet) alliesTouched() []int64 {
	before, after := o.loansBefore, o.LoansAfter()
	var allies []int64
	collect := func(in, notIn []engine.PartnerLoan) {
		for _, loan := range in {
			same := func(l engine.PartnerLoan) bool { return l.ID == loan.ID }
			if !slices.ContainsFunc(notIn, same) && !slices.Contains(allies, loan.AllyID) {
				allies = append(allies, loan.AllyID)
			}
		}
	}
	collect(before, after)
	collect(after, before)
	return allies
}

// companionsOf são os outros personagens da campanha da ficha.
func companionsOf(ctx context.Context, q *sqlcgen.Queries, characterID int64) ([]sheet.Companion, error) {
	rows, err := q.ListCompanionsOf(ctx, characterID)
	if err != nil {
		return nil, fmt.Errorf("ler os companheiros de campanha da ficha %d: %w", characterID, err)
	}
	var companions []sheet.Companion
	for _, row := range rows {
		companions = append(companions, sheet.Companion{ID: row.ID, Name: row.Name})
	}
	return companions, nil
}

// partnersBorrowedBy são os parceiros que outros personagens passaram a cada ficha, lidos da ficha de quem os passou.
func partnersBorrowedBy(ctx context.Context, q *sqlcgen.Queries, characterIDs []int64) (map[int64][]engine.PartnerLoan, error) {
	rows, err := q.ListPartnerLoansToAllies(ctx, characterIDs)
	if err != nil {
		return nil, fmt.Errorf("ler os parceiros passados às fichas %v: %w", characterIDs, err)
	}
	borrowed := map[int64][]engine.PartnerLoan{}
	for _, row := range rows {
		loan := partnerLoanFrom(row)
		loan.LenderID = row.Characterid
		borrowed[row.Allyid] = append(borrowed[row.Allyid], loan)
	}
	return borrowed, nil
}

func partnerLoanFrom(row sqlcgen.CharacterPartnerLoan) engine.PartnerLoan {
	return engine.PartnerLoan{
		ID: row.ID, Partner: row.Partner, EffectID: row.Effectid.Int64, Position: row.Position,
		AllyID: row.Allyid, AllyName: row.Allyname, LenderName: row.Lendername, Scope: row.Scope, Lent: row.Lent,
	}
}

// CompanionsWithSeats são os companheiros da ficha com as vagas livres de cada um, para a tela avisar que o parceiro
// chegaria sem somar (p260). Sem parceiro que se possa passar e que ocupe vaga, a ficha deles não é montada.
//
//	dto.Companions, err = reads.CompanionsWithSeats(ctx, dto)
func (r Reads) CompanionsWithSeats(ctx context.Context, dto sheet.CharacterDTO) ([]sheet.Companion, error) {
	if len(dto.Companions) == 0 || dto.Ruleset == nil {
		return dto.Companions, nil
	}
	ec, err := sheet.EngineCharacterFrom(dto)
	if err != nil {
		return nil, err
	}
	partners, _ := dto.Ruleset.PartnersOf(ec)
	if !slices.ContainsFunc(partners, func(p engine.Partner) bool { return p.LoanRefusal == "" && p.TakesSeat() }) {
		return dto.Companions, nil
	}
	companions := slices.Clone(dto.Companions)
	for i, ally := range companions {
		free, err := r.freePartnerSeats(ctx, ally.ID)
		if err != nil {
			return nil, fmt.Errorf("contar as vagas de parceiro da ficha %d: %w", ally.ID, err)
		}
		companions[i].FreeSeats = &free
	}
	return companions, nil
}

func (r Reads) freePartnerSeats(ctx context.Context, characterID int64) (int, error) {
	row, err := r.gestureTx.Queries(ctx).GetCharacter(ctx, characterID)
	if err != nil {
		return 0, err
	}
	dto, err := r.Sheet(ctx, row)
	if err != nil {
		return 0, err
	}
	ec, err := sheet.EngineCharacterFrom(dto)
	if err != nil {
		return 0, err
	}
	return dto.Ruleset.FreePartnerSeats(ec), nil
}
