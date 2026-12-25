package sheet

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"t20engine/domain/engine"
)

// PASSAR UM PARCEIRO A OUTRO PERSONAGEM (p260). O empréstimo mora na ficha de quem passa, e a de quem recebe o lê dela
// (`CampaignContext.Borrowed`): gravar nas duas deixaria o bônus com o aliado quando a magia que trouxe o parceiro acaba.

// Companion é outro personagem da mesma campanha: a quem se pode passar um parceiro.
type Companion struct {
	ID   int64
	Name string
	// FreeSeats são as vagas de parceiro livres na ficha dele, e nulo quando ninguém as leu: só a tela que oferece passar um
	// parceiro as pede, porque custam montar a ficha dele.
	FreeSeats *int
}

// PartnerLent é o parceiro passado a um aliado, com ele como estava.
type PartnerLent struct {
	Loan engine.PartnerLoan `json:"loan"`
}

func (PartnerLent) FactKind() string { return "partner-lent" }

func (f PartnerLent) applyTo(s *CharacterState) error {
	s.Loans = with(s.Loans, f.Loan, loanOrder)
	return nil
}

func (f PartnerLent) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.Loan.ID = mint(MintedPartnerLoan, f.Loan.ID)
	f.Loan = f.Loan.WithEffect(mint(MintedEffect, f.Loan.EffectID))
	return f
}

// PartnersReturned são os parceiros que voltaram: quem os passou chamou, quem os recebeu dispensou, a cena acabou, ou eles
// foram embora da ficha.
type PartnersReturned struct {
	LoanIDs []int64 `json:"loanIds"`
}

func (PartnersReturned) FactKind() string { return "partners-returned" }

func (f PartnersReturned) applyTo(s *CharacterState) error {
	s.Loans = without(s.Loans, func(l engine.PartnerLoan) bool { return slices.Contains(f.LoanIDs, l.ID) })
	return nil
}

func loanOrder(a, b engine.PartnerLoan) int { return cmp.Compare(a.ID, b.ID) }

// loansWhere são os empréstimos que `leaves` aponta.
func (s *CharacterState) loansWhere(leaves func(engine.PartnerLoan) bool) []int64 {
	var ids []int64
	for _, loan := range s.Loans {
		if leaves(loan) {
			ids = append(ids, loan.ID)
		}
	}
	return ids
}

// returnTheLent traz de volta os parceiros que `leaves` aponta, e não faz nada quando não há nenhum.
func (d *Decision) returnTheLent(leaves func(engine.PartnerLoan) bool) error {
	ids := d.sheet.loansWhere(leaves)
	if len(ids) == 0 {
		return nil
	}
	return d.add(PartnersReturned{LoanIDs: ids})
}

// returnTheGone traz de volta os parceiros passados que não estão mais na ficha: o animal vendido, a escolha trocada, o
// parceiro da magia dispensado.
func (d *Decision) returnTheGone() error {
	if len(d.sheet.Loans) == 0 {
		return nil
	}
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	partners, err := partnersOnSheet(dto, "devolver os parceiros passados")
	if err != nil {
		return err
	}
	return d.returnTheLent(func(l engine.PartnerLoan) bool {
		at := slices.IndexFunc(partners, l.Of)
		return at < 0 || partners[at].Absent
	})
}

// picksAtHand são as escolhas dos poderes sem a do parceiro que está com outro personagem: o gesto que a escolha dá é do
// parceiro (a coruja e o corvo do familiar, p38), e foi com ele.
func picksAtHand(dto CharacterDTO) map[string][]string {
	picks := PowerPicks(dto.PowerChoices)
	for powerID, chosen := range picks {
		picks[powerID] = without(chosen, func(pick string) bool {
			return slices.ContainsFunc(dto.LentPartners, func(l engine.PartnerLoan) bool { return l.Partner == powerID+":"+pick })
		})
	}
	return picks
}

// PassingCostsMovement diz se passar o parceiro desta chave gasta a ação de movimento da vez (p260). O que a magia manda
// ajudar outra criatura (p179) não a cobra: ali a mesma ação move os objetos todos, e quem a conta é a mesa.
func PassingCostsMovement(dto CharacterDTO, key string) (bool, error) {
	partner, err := partnerOnSheet(dto, key, "passar o parceiro")
	return !partner.Commanded, err
}

// PassingNeedsSeat diz se o parceiro desta chave pode ser passado e ocuparia uma vaga na outra ficha.
func PassingNeedsSeat(dto CharacterDTO, key string) bool {
	partner, err := partnerOnSheet(dto, key, "passar o parceiro")
	return err == nil && partner.LoanRefusal == "" && partner.TakesSeat()
}

// LendPartner passa o parceiro desta chave (`engine.Partner.Key`) a outro personagem da campanha, até o fim da cena
// (p260), ou enquanto a magia o mantiver, no que ela manda ajudar outra criatura. Quem estava montado nele desce.
//
//	err := d.LendPartner("class.druida.companheiro-animal:guardiao", 8)
func (d *Decision) LendPartner(key string, allyID int64) error {
	return d.lend(key, allyID, engine.LoanForTheScene)
}

func (d *Decision) lend(key string, allyID int64, scope string) error {
	at := slices.IndexFunc(d.campaign.Companions, func(c Companion) bool { return c.ID == allyID })
	if at < 0 {
		return fmt.Errorf("o personagem %d não está na mesma campanha que %s, e não pode receber o parceiro", allyID, d.sheet.Name)
	}
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	partner, err := partnerOnSheet(dto, key, "passar o parceiro")
	if err != nil {
		return err
	}
	if partner.LoanRefusal != "" && scope == engine.LoanForTheScene {
		return errors.New(partner.LoanRefusal)
	}
	if partner.Commanded {
		scope = engine.LoanWhileItIsThere
	}
	loan := engine.PartnerLoan{
		ID: d.newID(), Partner: key, EffectID: partner.PresenceEffectID, Scope: scope,
		AllyID: allyID, AllyName: d.campaign.Companions[at].Name, LenderName: d.sheet.Name,
	}
	if loan.Lent, err = partner.AsLent(); err != nil {
		return err
	}
	// Quem ajudava uma criatura sem ficha passa a ajudar o personagem, e volta para o dono quando for chamado.
	if partner.WithAlly {
		if err := d.add(PartnerHelpSet{EffectID: partner.EffectID, Position: partner.EffectPosition}); err != nil {
			return err
		}
	}
	if d.sheet.Riding != nil && d.sheet.Riding.Partner == key {
		if err := d.Dismount(); err != nil {
			return err
		}
	}
	return d.add(PartnerLent{Loan: loan})
}

// lendTheCalled passa os parceiros que a conjuração acabou de trazer para os personagens que quem conjurou escolheu, pela
// variedade de cada um (um elemental de cada tipo, p185). Eles ajudam o aliado enquanto a magia durar.
func (d *Decision) lendTheCalled(effectID int64, allies map[string]int64) error {
	if len(allies) == 0 {
		return nil
	}
	at := slices.IndexFunc(d.sheet.Effects, func(e ActiveEffect) bool { return e.ID == effectID })
	if at < 0 {
		return fmt.Errorf("o efeito %d da conjuração não está na ficha %d", effectID, d.sheet.ID)
	}
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	partners, err := partnersOnSheet(dto, "passar os parceiros da magia")
	if err != nil {
		return err
	}
	for _, brought := range d.sheet.Effects[at].Partners {
		allyID, helps := allies[brought.Variety]
		if !helps {
			continue
		}
		source := engine.SpellPartnerSource(effectID, brought.Position)
		called := slices.IndexFunc(partners, func(p engine.Partner) bool { return p.SourceID == source })
		if called < 0 {
			return fmt.Errorf("o parceiro %s que a conjuração trouxe não está na ficha %d", source, d.sheet.ID)
		}
		if err := d.lend(partners[called].Key(), allyID, engine.LoanWhileItIsThere); err != nil {
			return err
		}
	}
	return nil
}

// CallPartnerBack traz de volta o parceiro passado, pela chave dele na ficha de quem o passou.
//
//	err := d.CallPartnerBack("class.druida.companheiro-animal:guardiao")
func (d *Decision) CallPartnerBack(key string) error {
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	if _, err := partnerOnSheet(dto, key, "chamar o parceiro de volta"); err != nil {
		return err
	}
	return d.returnTheLent(func(l engine.PartnerLoan) bool { return l.Partner == key })
}

// ReturnLoan encerra o empréstimo `loanID` feito a `allyID`: é o dispensar de quem o recebeu. O que já acabou recusa.
//
//	err := d.ReturnLoan(12, 8)
func (d *Decision) ReturnLoan(loanID, allyID int64) error {
	ids := d.sheet.loansWhere(func(l engine.PartnerLoan) bool { return l.ID == loanID && l.AllyID == allyID })
	if len(ids) == 0 {
		return errors.New("este parceiro já voltou para quem o passou")
	}
	return d.add(PartnersReturned{LoanIDs: ids})
}

// LoansAfter são os parceiros passados a outros depois da decisão: quem grava avisa os aliados pela diferença.
func (d *Decision) LoansAfter() []engine.PartnerLoan { return d.sheet.Loans }
