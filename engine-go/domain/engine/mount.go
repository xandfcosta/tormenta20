package engine

import (
	"fmt"
	"slices"
	"strings"
)

// A MONTARIA (p261-262): o parceiro que se monta. A espécie é o tipo dele, e o benefício dela só vale MONTADO —
// o estado que a ficha guarda em `Character.Mount`, pela chave do parceiro, até ele desmontar. Montado, o
// personagem troca o deslocamento pelo da montaria, usa o tamanho dela na Furtividade e sofre −2 no ataque à
// distância, que o Ginete tira. O resto das regras de montar — a condição ruim para magia, os testes de
// Cavalgar — a ficha mostra e não arbitra.

// GinetePowerID é o Ginete (p128): "não sofre nenhuma dessas penalidades" de atacar e conjurar montado (p262).
const GinetePowerID = "ginete"

// sizeKeysByRank são os tamanhos do menor ao maior, na chave do catálogo (`normalizeSizeKey`).
var sizeKeysByRank = []string{"minusculo", "pequeno", "medio", "grande", "enorme", "colossal"}

// sizeLabels é como a tela escreve cada tamanho.
var sizeLabels = map[string]string{
	"minusculo": "Minúsculo", "pequeno": "Pequeno", "medio": "Médio",
	"grande": "Grande", "enorme": "Enorme", "colossal": "Colossal",
}

// mountTypeOf é a espécie de montaria do parceiro — o tipo original ou o segundo —, ou nil se ele não é uma.
func mountTypeOf(p Partner) *PartnerType {
	for i := range p.Types {
		if p.Types[i].Mount != nil {
			return &p.Types[i]
		}
	}
	return nil
}

// mountTierOf é o patamar da espécie de montaria do parceiro, ou nil.
func mountTierOf(p Partner) *PartnerTier {
	kind := mountTypeOf(p)
	if kind == nil {
		return nil
	}
	for i := range kind.Tiers {
		if kind.Tiers[i].Tier == p.tierOf(*kind) {
			return &kind.Tiers[i]
		}
	}
	return nil
}

// sizeKeyOnFoot é o tamanho que o personagem tem agora, fora da montaria: o da Forma Selvagem que o muda (p63), senão o da
// raça, e Médio para a raça que o catálogo não conhece.
func (r *Ruleset) sizeKeyOnFoot(ch Character) string {
	if stats, shaped := activeWildShape(ch); shaped && stats.Size != "" {
		return stats.Size
	}
	if key := r.raceSizeKey(ch); key != "" {
		return key
	}
	return "medio"
}

// mountSizeFor é o porte em que a montaria leva o personagem: o menor dos portes dela que seja MAIOR que ele
// ("um personagem só pode montar uma montaria maior do que ele mesmo", p261). O cão de caça é "médio ou pequeno"
// (p262): o hynne monta o Médio, e o Minúsculo, o Pequeno. Falso quando nenhum porte dela é maior.
func (r *Ruleset) mountSizeFor(ch Character, kind PartnerType) (string, bool) {
	rider := slices.Index(sizeKeysByRank, r.sizeKeyOnFoot(ch))
	for _, size := range kind.Mount.Sizes {
		if slices.Index(sizeKeysByRank, size) > rider {
			return size, true
		}
	}
	return "", false
}

// settleTheMount é o VEREDITO de montar, num lugar só: se o parceiro se monta no patamar dele, em que porte leva o
// personagem, por que não pode montá-lo agora e se ele está nele. Montado só vale na montaria que cabe no limite e
// que é maior que ele: a que passou do limite não dá nada (p260). A folha e o gesto leem a mesma recusa.
func (r *Ruleset) settleTheMount(p *Partner, ch Character, limit int) {
	kind, tier := mountTypeOf(*p), mountTierOf(*p)
	if tier != nil {
		p.LandMetres, p.FlyMetres = tier.LandMetres, tier.FlyMetres
	}
	p.Rideable = tier != nil && !tier.Unrideable
	name := strings.ToLower(p.Name())
	switch {
	case p.Idle != "":
		p.MountRefusal = p.Idle
	case p.Absent:
		p.MountRefusal = fmt.Sprintf("o %s não está presente: chame-o com o Usar", name)
	case p.WithAlly:
		p.MountRefusal = fmt.Sprintf("o %s ajuda um aliado, e quem o monta é ele", name)
	// O animal comprado não tem a escolha de espécie em Por nível: o tipo dele é o que ele serve (o cão perseguidor).
	// Nem o parceiro da magia, cujo tipo se escolheu ao conjurar, nem o que outro passou.
	case kind == nil && (p.ItemID != 0 || p.EffectID != 0 || p.LoanID != 0):
		p.MountRefusal = fmt.Sprintf("o %s não é uma montaria (p%d)", name, p.Types[0].BookPage)
	case kind == nil:
		p.MountRefusal = fmt.Sprintf("o %s não é uma montaria; para montar, escolha a espécie em Por nível (p262)", name)
	case !p.Rideable:
		p.MountRefusal = fmt.Sprintf("o %s %s ainda não se monta (p262)", name, p.Tier)
	case !p.InLimit:
		p.MountRefusal = fmt.Sprintf("o %s passou do limite de %d parceiros, e não dá nada (p260)", name, limit)
	default:
		size, fits := r.mountSizeFor(ch, *kind)
		if !fits {
			largest := kind.Mount.Sizes[len(kind.Mount.Sizes)-1]
			p.MountRefusal = fmt.Sprintf("o %s é %s, e só se monta uma montaria maior que você, que é %s (p261)",
				strings.ToLower(kind.Name), sizeLabels[largest], sizeLabels[r.sizeKeyOnFoot(ch)])
		}
		p.MountSize = size
	}
	p.Mounted = p.MountRefusal == "" && ch.Mount == p.Key()
}

// presenceOf é o efeito que mantém o parceiro na ficha — o da magia que o trouxe, ou o do Usar que o chamou —, ou zero no que
// está sempre lá (o que não é chamado, e o que a regra da mesa mantém). O Montar e o passar gravam o que fizeram preso a ele,
// e o efeito que sai os leva junto.
func presenceOf(ch Character, p Partner) int64 {
	if p.KeptBy != "" {
		return 0
	}
	if p.EffectID != 0 {
		return p.EffectID
	}
	for _, effect := range ch.ActiveEffects {
		if p.CalledBy != "" && effect.CatalogID == p.CalledBy {
			return effect.ID
		}
	}
	return 0
}

// Riding é a montaria em que o personagem está, como a ficha a mostra.
type Riding struct {
	Partner Partner
	// Size é o porte em que ela o leva, escrito ("Grande").
	Size string
	// Ginete diz que o personagem tem o Ginete, que tira as penalidades de atacar e conjurar montado e o teste de
	// Cavalgar ao sofrer dano (p262).
	Ginete bool
}

// RidingOf é a montaria em que o personagem está, ou falso a pé.
//
//	riding, mounted := world.RidingOf(knight) // {Partner: Cavalo veterano, Size: "Grande"}, true
func (r *Ruleset) RidingOf(ch Character) (Riding, bool) {
	if ch.Mount == "" {
		return Riding{}, false
	}
	partners, _ := r.PartnersOf(ch)
	at := slices.IndexFunc(partners, func(p Partner) bool { return p.Mounted })
	if at < 0 {
		return Riding{}, false
	}
	return Riding{
		Partner: partners[at], Size: sizeLabels[partners[at].MountSize],
		Ginete: parseChoiceSet(ch.ClassPowers).has[GinetePowerID],
	}, true
}

// ridingSourceID é a fonte de estar montado na coleta.
const ridingSourceID = "montado"

// ridingAsAnItem é estar montado como fonte da ficha, e é a ÚNICA fonte do que isso faz (decisão do dono): o bônus
// da espécie e o dos aprimoramentos da montaria (`WhenMounted`), o deslocamento dela no lugar do da raça, o tamanho
// dela na Furtividade e o −2 no ataque à distância.
func (r *Ruleset) ridingAsAnItem(ch Character) []ActiveItem {
	riding, mounted := r.RidingOf(ch)
	if !mounted {
		return nil
	}
	mods := append([]Modifier{}, riding.Partner.WhenMounted...)
	add := func(target ModifierTarget, amount int) {
		if amount != 0 {
			mods = append(mods, Modifier{Target: target, Amount: amount, BonusType: "untyped"})
		}
	}
	if riding.Partner.LandMetres > 0 {
		add(ModifierTarget{K: "displacement"}, squaresOf(riding.Partner.LandMetres)-r.raceDisplacement(ch))
	}
	add(ModifierTarget{K: "flySpeed"}, squaresOf(riding.Partner.FlyMetres))
	add(ModifierTarget{K: "expertise", Name: "Furtividade"}, sizesOnTheSheet[riding.Partner.MountSize].stealth-sizesOnTheSheet[r.sizeKeyOnFoot(ch)].stealth)
	if !riding.Ginete {
		add(ModifierTarget{K: "attack", Scope: "ranged"}, -2)
	}
	return []ActiveItem{{
		SourceID: ridingSourceID, Source: "Montado: " + riding.Partner.Label(),
		Equipped: &vestedWear, Modifiers: mods,
	}}
}
