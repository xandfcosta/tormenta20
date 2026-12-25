package engine

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// O PARCEIRO EMPRESTADO (p260): quem o tem o passa a outro personagem, que recebe o bônus. O empréstimo mora só na ficha
// de quem passou, com o parceiro como ele era ali; a de quem recebe o lê de lá a cada montagem, e por isso ele some das
// duas no mesmo instante.

// As durações de um empréstimo: o de passar (p260) vai até o fim da cena, e o da magia que manda o parceiro ajudar outra
// criatura (p179, p185) dura enquanto ela o mantiver.
const (
	LoanForTheScene    = "scene"
	LoanWhileItIsThere = "present"
)

// PartnerLoan é um parceiro que ajuda outro personagem.
type PartnerLoan struct {
	ID int64 `json:"id"`
	// Partner é a chave do parceiro na ficha de quem passou (`Partner.Key`), e EffectID o efeito que o mantém, da magia que o
	// trouxe ou do Usar que o chamou, e zero no que está sempre lá.
	Partner  string `json:"partner"`
	EffectID int64  `json:"effectId"`
	AllyID   int64  `json:"allyId"`
	AllyName string `json:"allyName"`
	// LenderID só vem na leitura de quem recebe: a ficha de quem passou sabe quem ela é.
	LenderID   int64  `json:"lenderId,omitempty"`
	LenderName string `json:"lenderName"`
	Scope      string `json:"scope"`
	// Lent é o parceiro como estava ao ser passado, escrito por `Partner.AsLent`.
	Lent string `json:"lent"`
}

// Of diz se o empréstimo é deste parceiro da ficha de quem passou.
func (l PartnerLoan) Of(p Partner) bool { return l.Partner == p.Key() }

// WithEffect é o empréstimo com o efeito que o mantém no id `effectID`: a decisão cunha um id dela, a gravação o troca, e a
// chave do parceiro da magia leva o id dentro.
func (l PartnerLoan) WithEffect(effectID int64) PartnerLoan {
	if rest, ofASpell := strings.CutPrefix(l.Partner, spellPartnerOf(l.EffectID)); ofASpell {
		l.Partner = spellPartnerOf(effectID) + rest
	}
	l.EffectID = effectID
	return l
}

// lentPartner é o que o empréstimo leva do parceiro: o bastante para quem recebe fazer a conta dele sem a ficha do dono.
type lentPartner struct {
	Source       string        `json:"source"`
	Types        []PartnerType `json:"types"`
	Tier         string        `json:"tier,omitempty"`
	Doubled      bool          `json:"doubled,omitempty"`
	Extra        []Modifier    `json:"extra,omitempty"`
	RaisedBy     string        `json:"raisedBy,omitempty"`
	RaisedType   string        `json:"raisedType,omitempty"`
	RaisedTo     string        `json:"raisedTo,omitempty"`
	Special      bool          `json:"special,omitempty"`
	OutsideLimit bool          `json:"outsideLimit,omitempty"`
	SpellID      string        `json:"spellId,omitempty"`
	Nature       string        `json:"nature,omitempty"`
	Stats        string        `json:"stats,omitempty"`
	Note         string        `json:"note,omitempty"`
}

// AsLent escreve o parceiro para o empréstimo, com cada tipo só no patamar que ele tem.
func (p Partner) AsLent() (string, error) {
	lent := lentPartner{
		Source: p.Source, Types: slices.Clone(p.Types), Tier: p.Tier, Doubled: p.Doubled, Extra: p.extra,
		RaisedBy: p.RaisedBy, RaisedType: p.raisedType, RaisedTo: p.raisedTo,
		Special: p.Special, OutsideLimit: p.OutsideLimit, SpellID: p.SpellID, Nature: p.Nature, Stats: p.Stats, Note: p.Note,
	}
	for i, kind := range lent.Types {
		lent.Types[i].Tiers = slices.DeleteFunc(slices.Clone(kind.Tiers), func(t PartnerTier) bool { return t.Tier != p.tierOf(kind) })
	}
	written, err := json.Marshal(lent)
	if err != nil {
		return "", fmt.Errorf("escrever o parceiro %s para passá-lo: %w", p.Key(), err)
	}
	return string(written), nil
}

// lendThePartners marca os parceiros que ajudam outro personagem.
func lendThePartners(partners []Partner, loans []PartnerLoan) {
	for _, loan := range loans {
		if at := slices.IndexFunc(partners, loan.Of); at >= 0 {
			partners[at].WithAlly, partners[at].HelpsName = true, loan.AllyName
		}
	}
}

// borrowedPartners são os parceiros que outros personagens passaram a este, na ordem em que chegaram, ainda sem vaga.
// Eles vêm depois de todos os outros, e por isso disputam a última vaga (decisão do dono).
func borrowedPartners(ch Character) []Partner {
	var out []Partner
	for _, loan := range ch.BorrowedPartners {
		var lent lentPartner
		if err := json.Unmarshal([]byte(loan.Lent), &lent); err != nil || len(lent.Types) == 0 {
			continue
		}
		out = append(out, Partner{
			SourceID: fmt.Sprintf("loan:%d", loan.ID), LoanID: loan.ID, LenderName: loan.LenderName,
			Source: lent.Source + " de " + loan.LenderName, Types: lent.Types, Tier: lent.Tier, Doubled: lent.Doubled, extra: lent.Extra,
			RaisedBy: lent.RaisedBy, raisedType: lent.RaisedType, raisedTo: lent.RaisedTo,
			Special: lent.Special, OutsideLimit: lent.OutsideLimit, SpellID: lent.SpellID, Nature: lent.Nature, Stats: lent.Stats, Note: lent.Note,
		})
	}
	return out
}

// animalTraining é a perícia que o livro pede de quem passa um animal (p260).
const animalTraining = "Adestramento"

// loanRefusal é por que o personagem não pode passar este parceiro agora, ou vazio quando pode.
func loanRefusal(ch Character, p Partner) string {
	name := strings.ToLower(p.Name())
	switch {
	case p.LoanID != 0:
		return fmt.Sprintf("o %s é de %s, e só o dono o passa", name, p.LenderName)
	case p.WithAlly && p.HelpsName != "":
		return fmt.Sprintf("o %s já ajuda %s: chame-o de volta antes (p260)", name, p.HelpsName)
	case p.Absent:
		return fmt.Sprintf("o %s não está presente: chame-o com o Usar", name)
	case p.Idle != "":
		return p.Idle
	case p.Animal && !isTrainedIn(ch, animalTraining):
		return fmt.Sprintf("para passar um animal você precisa ser treinado em %s (p260)", animalTraining)
	}
	return ""
}

func isTrainedIn(ch Character, skill string) bool {
	return slices.ContainsFunc(ch.Expertises, func(e CharacterExpertise) bool { return e.Name == skill && e.Trained })
}

// keyAttributeOf é o atributo-chave que o bônus do parceiro usa: o da classe que o deu, ou, no recebido, o de quem ele
// ajuda agora, pela primeira classe que conjura.
func keyAttributeOf(ch Character, p Partner) string {
	if p.LoanID == 0 {
		return spellcastingAttributeFor(ch, p.class)
	}
	for _, class := range ch.Classes {
		if key := spellcastingAttributeFor(ch, class.ClassName); key != "" {
			return key
		}
	}
	return ""
}

// TakesSeat diz se o parceiro conta no limite (p260).
func (p Partner) TakesSeat() bool { return !p.Special && !p.OutsideLimit }

// FreePartnerSeats são as vagas de parceiro que o personagem ainda tem.
//
//	world.FreePartnerSeats(rogue) // 0: a ladina já tem os dois do patamar dela
func (r *Ruleset) FreePartnerSeats(ch Character) int {
	partners, free := r.PartnersOf(ch)
	for _, p := range partners {
		if p.InLimit && p.TakesSeat() {
			free--
		}
	}
	return free
}
