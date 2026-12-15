package live

import (
	"errors"
	"fmt"
)

// OS FATOS DO GOLPE DEPOIS DA PROPOSTA, um por gesto e só com o que o gesto decidiu: a decisão do mestre, a linha
// do dano, o dano rolado e o rolado de novo, a dose, o ✓ e o que a decisão abre na vez. O `applyTo` é o único
// lugar que muda o estado (ver os fatos do teste estendido), e quem muda o golpe troca o ponteiro por uma cópia
// (`changedAttack`).

// changedAttack muda uma CÓPIA do golpe na mesa e troca o ponteiro: o golpe de antes pode estar guardado por quem
// leu o estado (a cópia do gesto, o diário). Sem golpe na mesa não há o que mudar.
func changedAttack(st *SessionRuntimeState, what string, change func(*PendingAttack) error) error {
	if st.PendingAttack == nil {
		return fmt.Errorf("%s é de um golpe na mesa, e não há nenhum", what)
	}
	attack := *st.PendingAttack
	if err := change(&attack); err != nil {
		return err
	}
	st.PendingAttack = &attack
	return nil
}

// AttackProposed é o golpe rolado posto na mesa, com o que ele pagou ao nascer. Ele substitui o golpe encerrado
// (o erro, a manobra decidida), e nenhum outro.
type AttackProposed struct {
	Attack PendingAttack `json:"attack"`
}

func (AttackProposed) FactKind() string { return "attack-proposed" }

func (f AttackProposed) applyTo(st *SessionRuntimeState) error {
	if err := RefusesANewAttack(st); err != nil {
		return err
	}
	attack := f.Attack
	st.PendingAttack = &attack
	return nil
}

// AttackRuled é a decisão do mestre sobre o golpe: erro, acerto ou crítico, e o dano a rolar nos dois últimos.
type AttackRuled struct {
	Ruling       string        `json:"ruling"`
	DamageToRoll *DamageToRoll `json:"damageToRoll,omitempty"`
}

func (AttackRuled) FactKind() string { return "attack-ruled" }

func (f AttackRuled) applyTo(st *SessionRuntimeState) error {
	return changedAttack(st, "a decisão do golpe", func(attack *PendingAttack) error {
		if attack.Ruling != "" {
			return fmt.Errorf("o golpe já foi decidido (%s)", attack.Ruling)
		}
		attack.Ruling = f.Ruling
		attack.Hit = f.Ruling == RulingHit || f.Ruling == RulingCritical
		attack.Critical = f.Ruling == RulingCritical
		attack.DamageToRoll = f.DamageToRoll
		return nil
	})
}

// ManeuverRuled é o Sucesso ou a Falha da manobra, que a encerra.
type ManeuverRuled struct {
	Ruling string `json:"ruling"`
}

func (ManeuverRuled) FactKind() string { return "maneuver-ruled" }

func (f ManeuverRuled) applyTo(st *SessionRuntimeState) error {
	return changedAttack(st, "a decisão da manobra", func(attack *PendingAttack) error {
		if attack.Ruling != "" {
			return fmt.Errorf("a manobra já foi decidida (%s)", attack.Ruling)
		}
		attack.Ruling = f.Ruling
		return nil
	})
}

// DamageLineChosen é a linha do dano que quem atacou vai rolar, com a fórmula dela.
type DamageLineChosen struct {
	Line  string      `json:"line"`
	Dice  []DiceGroup `json:"dice"`
	Bonus int         `json:"bonus"`
}

func (DamageLineChosen) FactKind() string { return "damage-line-chosen" }

func (f DamageLineChosen) applyTo(st *SessionRuntimeState) error {
	return changedAttack(st, "a linha do dano", func(attack *PendingAttack) error {
		if attack.DamageToRoll == nil {
			return errors.New("o golpe não tem dano a rolar")
		}
		toRoll := *attack.DamageToRoll
		toRoll.Line, toRoll.Dice, toRoll.Bonus = f.Line, f.Dice, f.Bonus
		attack.DamageToRoll = &toRoll
		return nil
	})
}

// RolledDamage é o que rolar o dano decide no golpe: os dados, a conta e o que o livro reserva a ele.
type RolledDamage struct {
	Dice                  []int               `json:"dice,omitempty"`
	Faces                 int                 `json:"faces,omitempty"`
	ExtraDice             []RolledGroup       `json:"extraDice,omitempty"`
	RawDamage             int                 `json:"rawDamage"`
	Absorbed              int                 `json:"absorbed"`
	Damage                int                 `json:"damage"`
	NonLethal             int                 `json:"nonLethal,omitempty"`
	CriticalExtra         int                 `json:"criticalExtra,omitempty"`
	CritExtraIgnoreChance int                 `json:"critExtraIgnoreChance,omitempty"`
	Announces             []ForeseenCondition `json:"announces,omitempty"`
	Taken                 []TakenRow          `json:"taken,omitempty"`
}

// rolledDamageOf tira do golpe rolado a parte que rolar o dano decide.
func rolledDamageOf(rolled PendingAttack) RolledDamage {
	return RolledDamage{
		Dice: rolled.Dice, Faces: rolled.Faces, ExtraDice: rolled.ExtraDice,
		RawDamage: rolled.RawDamage, Absorbed: rolled.Absorbed, Damage: rolled.Damage, NonLethal: rolled.NonLethal,
		CriticalExtra: rolled.CriticalExtra, CritExtraIgnoreChance: rolled.CritExtraIgnoreChance,
		Announces: rolled.Announces, Taken: rolled.Taken,
	}
}

func (d RolledDamage) into(attack *PendingAttack) {
	attack.Dice, attack.Faces, attack.ExtraDice = d.Dice, d.Faces, d.ExtraDice
	attack.RawDamage, attack.Absorbed, attack.Damage, attack.NonLethal = d.RawDamage, d.Absorbed, d.Damage, d.NonLethal
	attack.CriticalExtra, attack.CritExtraIgnoreChance = d.CriticalExtra, d.CritExtraIgnoreChance
	attack.Announces, attack.Taken = d.Announces, d.Taken
	attack.DamageRolled = true
}

// AttackDamageRolled é o dano rolado depois da decisão. Ninguém perde PV com ele: o dano pousa no ✓.
type AttackDamageRolled struct {
	Damage RolledDamage `json:"damage"`
}

func (AttackDamageRolled) FactKind() string { return "attack-damage-rolled" }

func (f AttackDamageRolled) applyTo(st *SessionRuntimeState) error {
	return changedAttack(st, "o dano rolado", func(attack *PendingAttack) error {
		if attack.DamageRolled {
			return errors.New("o dano deste golpe já foi rolado")
		}
		f.Damage.into(attack)
		return nil
	})
}

// AttackDamageRerolled é o dano rolado de novo (o Destruidor, p41, p65), com os dados da arma de antes.
type AttackDamageRerolled struct {
	Damage RolledDamage `json:"damage"`
	From   []int        `json:"from"`
}

func (AttackDamageRerolled) FactKind() string { return "attack-damage-rerolled" }

func (f AttackDamageRerolled) applyTo(st *SessionRuntimeState) error {
	return changedAttack(st, "o dano rolado de novo", func(attack *PendingAttack) error {
		if attack.DamageRerolledFrom != nil {
			return errors.New("o dano deste golpe já foi rolado de novo")
		}
		f.Damage.into(attack)
		attack.DamageRerolledFrom = f.From
		return nil
	})
}

// AttackDoseSpent é o que o acerto fez com a dose da Injeção alquímica (p165): saiu da arma, ou já não estava lá
// e o golpe segue sem ela.
type AttackDoseSpent struct {
	Spent bool `json:"spent"`
}

func (AttackDoseSpent) FactKind() string { return "attack-dose-spent" }

func (f AttackDoseSpent) applyTo(st *SessionRuntimeState) error {
	return changedAttack(st, "a dose do golpe", func(attack *PendingAttack) error {
		if attack.Dose == nil {
			return errors.New("o golpe não leva dose")
		}
		if !f.Spent {
			attack.Dose = nil
			return nil
		}
		dose := *attack.Dose
		dose.Spent = true
		attack.Dose = &dose
		return nil
	})
}

// AttackCleared é o ✓ do mestre tirando o golpe da mesa: o dano já foi para quem o leva.
type AttackCleared struct{}

func (AttackCleared) FactKind() string { return "attack-cleared" }

func (AttackCleared) applyTo(st *SessionRuntimeState) error {
	if st.PendingAttack == nil {
		return errors.New("o ✓ tira o golpe da mesa, e não há nenhum")
	}
	st.PendingAttack = nil
	return nil
}

// ExtraStrikeOpened é o ataque extra que a resposta a agredir abriu na vez (p25), e o adicional do estilo (p125).
type ExtraStrikeOpened struct {
	EntryID   string `json:"entryId"`
	Barred    string `json:"barred,omitempty"`
	Unarmed   bool   `json:"unarmed,omitempty"`
	Style     string `json:"style,omitempty"`
	StyleItem int64  `json:"styleItem,omitempty"`
}

func (ExtraStrikeOpened) FactKind() string { return "extra-strike-opened" }

func (f ExtraStrikeOpened) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "o ataque extra", func(scene *Scene) error {
		scene.ExtraStrikeEntry, scene.ExtraStrikeBarred = f.EntryID, f.Barred
		scene.ExtraOpenedUnarmed = f.Unarmed
		scene.ExtraStyle, scene.ExtraStyleItem = f.Style, f.StyleItem
		return nil
	})
}

// FollowUpOpened é a manobra em seguida aberta na vez: pela decisão do mestre, ou de volta, quando o cancelamento
// desfez o gesto que a gastou.
type FollowUpOpened struct {
	Open OpenFollowUp `json:"open"`
}

func (FollowUpOpened) FactKind() string { return "follow-up-opened" }

func (f FollowUpOpened) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "a manobra em seguida", func(scene *Scene) error {
		open := f.Open
		scene.FollowUpOpen = &open
		return nil
	})
}
