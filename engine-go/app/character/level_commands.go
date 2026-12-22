package character

import (
	"context"
	"fmt"
	"slices"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/sheet"
)

// O NÍVEL DA FICHA, como casos de uso (ADR 0017).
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
//	err := commands.ChangeLevel(ctx, who, 7, "Guerreiro", +1)
func (cmds Commands) ChangeLevel(ctx context.Context, who app.Caller, characterID int64, class string, step int) error {
	return cmds.decideOnSheet(ctx, who, characterID, "mudar o nível de "+class,
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			at := slices.IndexFunc(dto.Classes, func(c sheet.ClassDTO) bool { return c.ClassName == class })
			if at < 0 {
				return fmt.Errorf("%s não é uma classe deste personagem", class)
			}
			target := dto.Classes[at].Level + int64(step)
			if step > 0 {
				return raiseClass(decision, *dto, class, dto.Classes[at].Level, target)
			}
			return lowerLastLevel(decision, *dto, class, target)
		})
}

// raiseClass leva a classe do nível `from` ao `target`.
func raiseClass(decision *sheet.Decision, dto sheet.CharacterDTO, class string, from, target int64) error {
	total := levelOf(dto) + target - from
	if total > maxCharacterLevel {
		return fmt.Errorf("as classes somariam o nível %d, e o %dº é o último (p35)", total, maxCharacterLevel)
	}
	if err := decision.SetClassLevel(class, from, target, total); err != nil {
		return err
	}
	return decision.SettleLevelChange(dto, nil)
}

// lowerLastLevel é o `−`: só o último nível sai, e o que foi escolhido nele sai junto.
func lowerLastLevel(decision *sheet.Decision, dto sheet.CharacterDTO, class string, target int64) error {
	loss, known := sheet.LastLevelOf(dto)
	if known && loss.ClassName != class {
		return fmt.Errorf("o nível %d é de %s: só o último nível desce", loss.Level, loss.ClassName)
	}
	if target < 1 {
		return leaveClass(decision, dto, class)
	}
	if !known {
		return fmt.Errorf("a ficha %d não tem nível guardado para descer", dto.ID)
	}
	// A ficha antiga pode ter o mesmo atributo duas vezes no mesmo patamar, e o `−` não a conserta sozinho: quem
	// resolve é o Trocar.
	if err := sheet.AttributeIncreasesFit(sheet.LoweredBy(dto, loss)); err != nil {
		return err
	}
	if err := decision.LowerLevel(loss); err != nil {
		return err
	}
	return decision.SettleLevelChange(dto, loss.Removed)
}

// leaveClass tira da ficha uma classe que está no 1º nível. Quem diz se ela pode sair é o `sheet.ClassCanLeave`.
func leaveClass(decision *sheet.Decision, dto sheet.CharacterDTO, class string) error {
	if err := sheet.ClassCanLeave(dto, class); err != nil {
		return err
	}
	withoutTheClass := withoutClass(dto, class)
	// A magia que só esta classe concede ficaria na ficha sem ninguém que a conjure. A de fora da lista, que nenhuma
	// classe lançava, não veio desta e não a segura: ela se aprende com aviso (`OffTheList`). A ficha depois da saída
	// é a MESMA com outras classes: montada à mão com só os campos que o conjurador lê hoje, ela perguntaria a uma
	// ficha diferente no dia em que ele lesse mais um.
	before, after := sheet.CasterOf(dto), sheet.CasterOf(withoutTheClass)
	for _, learned := range dto.Spells {
		spell := before.Spell(learned.CatalogSpellID)
		if slices.Contains(spell.Casting, class) && len(after.Spell(learned.CatalogSpellID).Casting) == 0 {
			return fmt.Errorf("não dá para tirar %s: a magia %s veio dela", class, spell.Spell.Name)
		}
	}
	if err := decision.LeaveClass(class, levelOf(dto)-1); err != nil {
		return err
	}
	return decision.SettleLevelChange(dto, nil)
}

// EnterClass dá ao personagem o 1º nível numa classe nova (multiclasse, p35).
//
// Grava só a linha do nível, e é isso que a regra pede: PV e PM derivam dos níveis de classe, e "não ganha as
// perícias treinadas ou proficiências da nova classe". O PV a mais pode levantar quem estava caído (p236), pela
// mesma regra da queda de nível.
func (cmds Commands) EnterClass(ctx context.Context, who app.Caller, characterID int64, class string) error {
	_, classes, _ := book.CharacterCatalogs()
	if !slices.ContainsFunc(classes, func(c book.Class) bool { return c.Name == class }) {
		return fmt.Errorf("%s não é uma classe do livro", class)
	}
	return cmds.decideOnSheet(ctx, who, characterID, "entrar em "+class,
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			if slices.ContainsFunc(dto.Classes, func(c sheet.ClassDTO) bool { return c.ClassName == class }) {
				return fmt.Errorf("o personagem já é %s: suba o nível dela", class)
			}
			total := levelOf(*dto) + 1
			if total > maxCharacterLevel {
				return fmt.Errorf("as classes somariam o nível %d, e o %dº é o último (p35)", total, maxCharacterLevel)
			}
			if err := sheet.EnteringClassKeepsTheDevotion(*dto, class); err != nil {
				return err
			}
			if err := decision.EnterClass(class, total); err != nil {
				return err
			}
			return decision.SettleLevelChange(*dto, nil)
		})
}

// levelOf é o nível do personagem: a soma dos níveis de classe (p35).
func levelOf(dto sheet.CharacterDTO) int64 {
	var total int64
	for _, c := range dto.Classes {
		total += c.Level
	}
	return total
}

// withoutClass é a ficha simulada sem a classe, para perguntar ao conjurador o que ela deixaria de lançar.
func withoutClass(dto sheet.CharacterDTO, class string) sheet.CharacterDTO {
	dto.Classes = slices.DeleteFunc(slices.Clone(dto.Classes), func(c sheet.ClassDTO) bool { return c.ClassName == class })
	return dto
}
