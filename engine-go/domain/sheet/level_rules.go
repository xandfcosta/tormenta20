package sheet

import (
	"fmt"
	"slices"
)

// O NÍVEL DA FICHA, como decisões (ADR 0017).
//
// O nível de um personagem é a SOMA dos níveis de classe — *"seu nível de personagem é a soma dos níveis de todas as
// suas classes"* (p35) —, e por isso nenhum gesto escreve o total direto: escrever 13 com as classes somando 12
// deixa o número subir sem o personagem ficar mais forte, porque PV e PM derivam das classes. Cada degrau carrega
// três garantias que a tela não reescreve:
//
//   - a classe TEM de ser do personagem — subir "Bardo" em quem não é bardo criaria um nível que não existe;
//   - o TOTAL para em 20, que é onde a Tabela 1-4 termina (p35);
//   - os POÇOS acompanham. Com o máximo derivado e o DANO gravado, mudar o nível já move o teto, e um herói que
//     apanhou sobe ganhando os PV novos sem ganhar a cura; o que ele deve continua sendo o que ele deve. O que se
//     acerta aqui é a vida que cai abaixo de zero, ou que volta acima dele (`FollowMaximumChange`, p236).
//
// Depois do degrau, a mesma decisão o fecha (`SettleLevelChange`): as escolhas se re-situam sobre o nível novo, as
// que saíram levam o que davam, e o PV segue o máximo novo.

// maxCharacterLevel é o último nível da Tabela 1-4 (p35).
const maxCharacterLevel = 20

// ChangeLevel sobe ou desce UMA classe em `step` níveis. Descer só tira o ÚLTIMO nível, e o que foi escolhido nele
// sai junto; descer do 1º tira a classe.
//
//	err := d.ChangeLevel(&dto, "Guerreiro", +1)
func (d *Decision) ChangeLevel(dto *CharacterDTO, class string, step int) error {
	before := *dto
	at := slices.IndexFunc(before.Classes, func(c ClassDTO) bool { return c.ClassName == class })
	if at < 0 {
		return fmt.Errorf("%s não é uma classe deste personagem", class)
	}
	from := before.Classes[at].Level
	target := from + int64(step)
	if before.Training != nil && (step < 0 || before.Training.ClassName != class) {
		if err := d.loseTraining(before); err != nil {
			return err
		}
	}
	if step > 0 {
		return raiseClass(d, before, class, from, target, trainingCarriedBy(before))
	}
	return lowerLastLevel(d, before, class, target)
}

// EnterClass dá ao personagem o 1º nível numa classe nova (multiclasse, p35): ele ainda não pode tê-la, e o total
// para no 20º.
//
//	err := d.EnterClass(&dto, "Bardo")
func (d *Decision) EnterClass(dto *CharacterDTO, class string) error {
	if slices.ContainsFunc(dto.Classes, func(c ClassDTO) bool { return c.ClassName == class }) {
		return fmt.Errorf("o personagem já é %s: suba o nível dela", class)
	}
	total := classLevelSum(*dto) + 1
	if total > maxCharacterLevel {
		return fmt.Errorf("as classes somariam o nível %d, e o %dº é o último (p35)", total, maxCharacterLevel)
	}
	if err := EnteringClassKeepsTheDevotion(*dto, class); err != nil {
		return err
	}
	if dto.Training != nil {
		if err := d.loseTraining(*dto); err != nil {
			return err
		}
	}
	if err := d.recordClassEntered(class, total); err != nil {
		return err
	}
	return d.SettleLevelChange(*dto, nil)
}

// raiseClass leva a classe do nível `from` ao `target`, com o treino que passa para o próximo nível, ou nenhum.
func raiseClass(d *Decision, dto CharacterDTO, class string, from, target int64, carried *TrainingCarried) error {
	total := classLevelSum(dto) + target - from
	if total > maxCharacterLevel {
		return fmt.Errorf("as classes somariam o nível %d, e o %dº é o último (p35)", total, maxCharacterLevel)
	}
	if err := d.recordClassLevelSet(class, from, target, total); err != nil {
		return err
	}
	if carried != nil && carried.Class == class {
		if err := d.add(*carried); err != nil {
			return err
		}
	}
	return d.SettleLevelChange(dto, nil)
}

// lowerLastLevel é o `−`: só o último nível sai, e o que foi escolhido nele sai junto.
func lowerLastLevel(d *Decision, dto CharacterDTO, class string, target int64) error {
	loss, known := LastLevelOf(dto)
	if known && loss.ClassName != class {
		return fmt.Errorf("o nível %d é de %s: só o último nível desce", loss.Level, loss.ClassName)
	}
	if target < 1 {
		return leaveTheClass(d, dto, class)
	}
	if !known {
		return fmt.Errorf("a ficha %d não tem nível guardado para descer", dto.ID)
	}
	// A ficha antiga pode ter o mesmo atributo duas vezes no mesmo patamar, e o `−` não a conserta sozinho: quem
	// resolve é o Trocar.
	if err := AttributeIncreasesFit(LoweredBy(dto, loss)); err != nil {
		return err
	}
	if err := d.recordLevelLowered(loss); err != nil {
		return err
	}
	if _, loses := lostPath(dto, class, target); loses {
		if err := d.closePath(d.sheet.ClassChoices, class); err != nil {
			return err
		}
	}
	return d.SettleLevelChange(dto, loss.Removed)
}

// leaveTheClass tira da ficha uma classe que está no 1º nível. Quem diz se ela pode sair é o `ClassCanLeave`.
func leaveTheClass(d *Decision, dto CharacterDTO, class string) error {
	if err := ClassCanLeave(dto, class); err != nil {
		return err
	}
	withoutTheClass := withoutClass(dto, class)
	// A magia que só esta classe concede ficaria na ficha sem ninguém que a conjure. A de fora da lista, que nenhuma
	// classe lançava, não veio desta e não a segura: ela se aprende com aviso (`OffTheList`). A ficha depois da saída
	// é a MESMA com outras classes: montada à mão com só os campos que o conjurador lê hoje, ela perguntaria a uma
	// ficha diferente no dia em que ele lesse mais um.
	before, after := CasterOf(dto), CasterOf(withoutTheClass)
	for _, learned := range dto.Spells {
		spell := before.Spell(learned.CatalogSpellID)
		if slices.Contains(spell.Casting, class) && len(after.Spell(learned.CatalogSpellID).Casting) == 0 {
			return fmt.Errorf("não dá para tirar %s: a magia %s veio dela", class, spell.Spell.Name)
		}
	}
	if err := d.recordClassLeft(class, classLevelSum(dto)-1); err != nil {
		return err
	}
	return d.SettleLevelChange(dto, nil)
}

// classLevelSum é o nível do personagem: a soma dos níveis de classe (p35).
func classLevelSum(dto CharacterDTO) int64 {
	var total int64
	for _, c := range dto.Classes {
		total += c.Level
	}
	return total
}

// withoutClass é a ficha simulada sem a classe, para perguntar ao conjurador o que ela deixaria de lançar.
func withoutClass(dto CharacterDTO, class string) CharacterDTO {
	dto.Classes = slices.DeleteFunc(slices.Clone(dto.Classes), func(c ClassDTO) bool { return c.ClassName == class })
	return dto
}
