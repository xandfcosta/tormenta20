package book

import (
	"fmt"
	"strings"
)

// spellSaveNames são os testes de resistência das magias (p172).
var spellSaveNames = map[string]string{"fortitude": "Fortitude", "reflexos": "Reflexos", "vontade": "Vontade"}

// SpellResistanceWritten diz o que se testa para resistir, como o livro escreve, ou "" na magia
// sem resistência. O efeito sozinho não serve: "metade" não diz quem rola o quê.
//
//	SpellResistanceWritten(relampago) // "Reflexos reduz à metade"
func SpellResistanceWritten(m Spell) string {
	if m.ResistanceNote != "" {
		return m.ResistanceNote
	}
	save, known := spellSaveNames[m.SaveType]
	if !known || m.Resistance == "" {
		return ""
	}
	if m.Resistance == "metade" {
		return save + " reduz à metade"
	}
	return save + " " + m.Resistance
}

// SpellExecutionWritten é a execução como o livro escreve. O `Execution` é o custo de ação que o
// motor cobra, e não tem como dizer "duas rodadas" ou "1 hora"; quem diz é a nota.
func SpellExecutionWritten(m Spell) string {
	if m.ExecutionNote != "" {
		return m.ExecutionNote
	}
	return CastingName(m.Execution)
}

// SpellDurationWritten é a duração como o livro escreve.
func SpellDurationWritten(m Spell) string {
	if m.DurationText != "" {
		return m.DurationText
	}
	if m.DurationNote != "" {
		return m.DurationNote
	}
	return DurationName(m.Duration)
}

// SpellRangeWritten é o alcance como o livro escreve, com a nota de quem foge das seis medidas.
func SpellRangeWritten(m Spell) string {
	if m.RangeNote != "" {
		return m.RangeNote
	}
	return RangeName(m.Range)
}

// PowerRequirements é o pré-requisito do poder por extenso, como o livro escreve, ou "" sem
// nenhum. O id sem verbete sai como está: um nome estranho na tela é melhor que uma regra sumida.
//
//	PowerRequirements("acuidade-com-arma") // "Des 1"
func PowerRequirements(id string) string {
	PowerCatalogs()
	var requirements []PowerPrerequisite
	if power, found := poderesDeClassePorID[id]; found {
		requirements = power.Prerequisites
	} else if general, found := poderesGeraisPorID[id]; found {
		requirements = general.Prerequisites
	}
	written := make([]string, 0, len(requirements))
	for _, requirement := range requirements {
		if text := requirement.written(); text != "" {
			written = append(written, text)
		}
	}
	return strings.Join(append(written, tormentaRequirements(poderesGeraisPorID[id])...), ", ")
}

// tormentaRequirements é o pré-requisito que só o poder da Tormenta tem (p136-137), na ordem do livro.
func tormentaRequirements(power GeneralPower) []string {
	written := []string{}
	if power.RequiresPower != "" {
		written = append(written, powerNameOf(power.RequiresPower))
	}
	switch {
	case power.RequiresOtherPowers == 1:
		written = append(written, "outro poder da Tormenta")
	case power.RequiresOtherPowers > 1:
		written = append(written, fmt.Sprintf("%d outros poderes da Tormenta", power.RequiresOtherPowers))
	}
	return written
}

func (p PowerPrerequisite) written() string {
	switch p.Kind {
	case "attribute":
		return fmt.Sprintf("%s %d", AttributeAbbrev(p.Attr), p.Min)
	case "trained":
		return "treinado em " + p.Expertise
	case "power":
		return powerNameOf(p.ID)
	case "anyPower":
		names := make([]string, 0, len(p.IDs))
		for _, id := range p.IDs {
			names = append(names, powerNameOf(id))
		}
		return strings.Join(names, " ou ")
	case "classChoice":
		return p.Label
	case "note":
		return p.Description
	}
	return ""
}

func powerNameOf(id string) string {
	if power, found := poderesDeClassePorID[id]; found {
		return power.Name
	}
	if general, found := poderesGeraisPorID[id]; found {
		return general.Name
	}
	return id
}
