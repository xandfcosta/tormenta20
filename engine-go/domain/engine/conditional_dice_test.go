package engine

import (
	"encoding/json"
	"testing"

	"t20engine/domain/catalog/transcript"
)

// LIGAR QUALQUER CONDICIONAL NÃO PODE APAGAR O DADO DE OUTRO ENCANTO.
//
// A segunda passada que encaixava os ligados (que não existe mais) remontava o
// `ItemEffects` no `return` e não repassava `ExtraDamage`, `Announced` nem `CriticalBonus`. Com NENHUM
// condicional ligado ele devolve `effects` intacto, então o defeito só aparece
// quando a pessoa liga alguma coisa — e aí o +1d6 de fogo da Flamejante some da
// carta da arma sem nada acusar.
//
// É a terceira vez que esta remontagem perde um campo: o `Factors` já foi (a
// Torre Inabalável), e agora as três parcelas que não são somáveis.
func TestSwitchingSomethingOnDoesNotEraseAnotherEnchantsDice(t *testing.T) {
	wielded := "wielded"
	items := []ActiveItem{
		{SourceID: "espada", Source: "Espada flamejante", Equipped: &wielded, Modifiers: []Modifier{{
			Target: ModifierTarget{K: "damage", Scope: "this", DamageType: "fogo"},
			Dice:   "1d6", BonusType: "enchantment",
			Condition: &ModifierCondition{C: "wielded"},
		}}},
		{SourceID: "lacerante", Source: "Lacerante", Equipped: &wielded, Modifiers: []Modifier{{
			Target: ModifierTarget{K: "damage", Scope: "this"}, Amount: 10,
			BonusType: "untyped", Condition: &ModifierCondition{C: "onCritical"},
		}}},
		{SourceID: "excruciante", Source: "Excruciante", Equipped: &wielded, Modifiers: []Modifier{{
			Target:    ModifierTarget{K: "announcedCondition", Name: "sangrando"},
			BonusType: "untyped", Condition: &ModifierCondition{C: "wielded"},
		}}},
		{SourceID: "torre", Source: "Torre", Equipped: &wielded, Modifiers: stoppedByTheTower()},
	}
	base := resolveInWorld(items, nil)
	// O DENOMINADOR do arranjo: sem as três parcelas presentes ANTES, as
	// asserções de baixo comparam zero com zero e passam sobre nada.
	if len(base.ExtraDamage) != 1 || len(base.Announced) != 1 || len(base.CriticalBonus) != 1 {
		t.Fatalf("o arranjo não produziu as três parcelas: dado=%+v anúncio=%+v crítico=%+v",
			base.ExtraDamage, base.Announced, base.CriticalBonus)
	}

	ligado := resolveInWorld(items, map[string]bool{FlagGroupID("class.cavaleiro.postura-torre-inabalavel"): true})
	if len(ligado.ExtraDamage) != 1 {
		t.Errorf("ligar a postura apagou o dado da Flamejante: %+v", ligado.ExtraDamage)
	}
	// AS OUTRAS DUAS DO MESMO `return`. Elas não são caso à parte: as três são
	// os campos que a remontagem esqueceu, e prender só o dado deixaria as
	// outras caírem no próximo que mexer na função.
	if len(ligado.Announced) != len(base.Announced) {
		t.Errorf("ligar a postura apagou a condição anunciada: %d virou %d",
			len(base.Announced), len(ligado.Announced))
	}
	if len(ligado.CriticalBonus) != len(base.CriticalBonus) {
		t.Errorf("ligar a postura apagou o bônus de crítico: %d virou %d",
			len(base.CriticalBonus), len(ligado.CriticalBonus))
	}
}

// NENHUM DADO DO CATÁLOGO DISPARA NO CRÍTICO, e este guarda é o que mantém
// assim (ALE-457).
//
// O `harvestWeaponRiders` manda todo dado CONDICIONAL para o `deferConditionals`, e lá
// ele vira interruptor na aba Efeitos. Isso é certo para o `terrain`, o
// `against` e o `context` — são circunstâncias que a pessoa declara —, e é
// ERRADO para o `onCritical`: crítico não se liga, e o `itemeffects.go` já diz
// isso por extenso duas vezes.
//
// Hoje não existe nenhum, então a linha de base é VAZIA e o guarda só precisa
// recusar o primeiro. Ele falha com o nome do verbete, que é a diferença entre
// "decida onde este dado mora" e "procure o que está errado" — e a decisão é
// real: um `+2d6 no crítico` precisa de um `riders` próprio, porque não é
// parcela somável nem interruptor.
func TestNoDiceInTheCatalogIsTriggeredByACritical(t *testing.T) {
	medidos := 0
	for _, arquivo := range transcript.Resources {
		bruto := bookResource(t, arquivo)
		var cru any
		if err := json.Unmarshal(bruto, &cru); err != nil {
			t.Fatalf("%s não é JSON: %v", arquivo, err)
		}
		medidos += dadosNoCritico(t, arquivo+".json", cru)
	}
	// O DENOMINADOR: um `Glob` que deixasse de casar, ou uma varredura que
	// parasse de descer, diria "nenhum dado no crítico" sobre nada.
	if medidos == 0 {
		t.Fatal("o guarda não achou um único modificador com dado: ele parou de medir")
	}
	t.Logf("modificadores com dado medidos: %d", medidos)
}

// dadosNoCritico desce o JSON e conta os modificadores com `dice`, reprovando
// os que também trazem `onCritical`.
func dadosNoCritico(t *testing.T, arquivo string, no any) int {
	t.Helper()
	switch v := no.(type) {
	case map[string]any:
		achados := 0
		if dado, temDado := v["dice"].(string); temDado && dado != "" {
			achados++
			if c, ok := v["condition"].(map[string]any); ok && c["c"] == "onCritical" {
				t.Errorf("%s: um modificador soma %q no acerto crítico, e o motor não "+
					"tem casa para isso — o dado condicional vira INTERRUPTOR, e crítico "+
					"não se liga.\n    verbete: %v", arquivo, dado, v["note"])
			}
		}
		for _, filho := range v {
			achados += dadosNoCritico(t, arquivo, filho)
		}
		return achados
	case []any:
		achados := 0
		for _, filho := range v {
			achados += dadosNoCritico(t, arquivo, filho)
		}
		return achados
	}
	return 0
}

// O DADO EXTRA DE UM CONDICIONAL SÓ VALE COM A CONDIÇÃO: "quando você usa o machado silvestre em um ambiente
// ermo e ao ar livre, causa +1d8 de dano" (p338), e não em masmorra nem em cidade.
//
// O `harvestWeaponRiders` que colhesse o dado antes de olhar a condição daria o +1d8 de graça, e a marca
// `Suppressed` ainda tiraria dele o interruptor na aba Efeitos. Por isso o caso confere as duas metades: a
// oferta e a carta. O personagem é inteiro e o verbete é o do livro, porque quem lê o `ExtraDamage` é a
// resolução do ataque, e a tela da ficha não acusaria a diferença.
func TestTheWeaponCardOnlyGetsTheDiceWithTheTerrainOn(t *testing.T) {
	catalogs := primeBook(t)
	ptr := func(s string) *string { return &s }

	ch := Character{
		Level: 10, Strength: 4,
		Proficiencies: `["armas-marciais"]`,
		Items: []CharacterItem{{
			CatalogID: ptr("machado-silvestre"), Name: "Machado silvestre",
			Equipped: ptr("wielded"), Improvements: "[]",
		}},
	}
	regra := BookRuleset(catalogs)

	desligado := wieldedCards(regra.ComputeWeaponCards(ch, map[string]bool{}))
	if len(desligado) != 1 {
		t.Fatalf("o Machado empunhado virou %d cartas", len(desligado))
	}
	if n := len(desligado[0].ExtraDamage); n != 0 {
		t.Errorf("o +1d8 desceu FORA do ermo: %+v", desligado[0].ExtraDamage)
	}

	// A CHAVE vem do próprio opt-in, e não escrita à mão: o `TermID` é um
	// endereço composto, e transcrevê-lo aqui seria derivar o esperado da
	// implementação com um passo a mais.
	efeitos := resolveInWorld(regra.ActiveItemsFor(ch), nil)
	if len(efeitos.Conditional) != 1 {
		t.Fatalf("o Machado não ofereceu o opt-in do terreno: %d", len(efeitos.Conditional))
	}
	ligado := wieldedCards(regra.ComputeWeaponCards(ch, map[string]bool{efeitos.Conditional[0].Term: true}))
	if len(ligado[0].ExtraDamage) != 1 {
		t.Fatalf("o terreno ligado não pôs o dado na carta: %+v", ligado[0].ExtraDamage)
	}
	if got := ligado[0].ExtraDamage[0].Dice; got != "1d8" {
		t.Errorf("a carta ligada traz %q, e a p338 dá 1d8", got)
	}
}
