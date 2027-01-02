package master

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/serve/web/bookui"
	"t20engine/serve/web/ui"

	"github.com/a-h/templ"
)

// OS GRUPOS das tabelas e o que o mestre consulta ou conta nelas: a busca, a viagem, as portas e os NPCs. Os mesmos
// cartões servem à cena do Improviso, que mostra tudo, e ao módulo Tabelas da mesa, que mostra um grupo por vez.

// improvGroup é o momento em que o mestre procura uma tabela.
type improvGroup struct{ ID, Label string }

var (
	dungeonGroup  = improvGroup{"dungeon", "Masmorra"}
	travelGroup   = improvGroup{"travel", "Viagem"}
	searchGroup   = improvGroup{"search", "Buscas"}
	npcGroup      = improvGroup{"npcs", "NPCs"}
	artifactGroup = improvGroup{"artifact", "Artefato"}
)

var improvGroups = []improvGroup{dungeonGroup, travelGroup, searchGroup, npcGroup, artifactGroup}

// opensImprovGroup é a condição do grupo aberto no módulo.
func opensImprovGroup(g improvGroup) string { return fmt.Sprintf("$tables_group === '%s'", g.ID) }

// improvGroupShown mostra o grupo aberto, ou todos quando a tela não escolhe grupo. O começo vem do servidor porque cada
// resposta traz a cena inteira.
func improvGroupShown(g improvGroup, v improvView) templ.Attributes {
	starts := ui.StartsHidden
	if v.Group == "" || v.Group == g.ID {
		starts = ui.StartsShown
	}
	return ui.ShownWhen("$tables_group === '' || "+opensImprovGroup(g), starts)
}

// TablesModule são as tabelas do Improviso dentro da mesa do mestre, com um grupo por vez. As rolagens e as contas vão às
// rotas do Improviso, que devolvem a mesma cena (`improvScene`).
//
//	master.TablesModule(view.Book)
func TablesModule(address bookui.BookAddress) templ.Component {
	v := freshImprov()
	v.Group, v.Book = improvGroups[0].ID, address
	return tablesModule(loadImprov(v))
}

// ── a busca ──────────────────────────────────────────────────────────────────

// noSearchYet é o número de sucessos de quem ainda não disse nenhum.
const noSearchYet = -1

// rollSearchChallenge: Tabela 6-6, 2d12, p279. A perícia é a manchete, porque é ela que se testa.
func rollSearchChallenge() (roll, error) {
	t, _ := book.ImprovTables()
	sum, err := engine.RollDice(2, 12)
	if err != nil {
		return roll{}, err
	}
	row, err := engine.RowForRoll(t.SearchChallenges, sum, "Tabela 6-6")
	if err != nil {
		return roll{}, err
	}
	return roll{Roll: sum, Text: row.Skill, Detail: row.Example}, nil
}

// rollSearchConsequence rola o que a Tabela 6-7 (p279) manda para tantos sucessos: um d6 por recompensa ou castigo, e
// nenhum com um sucesso só. Quantos foram é o mestre quem diz.
func rollSearchConsequence(successes int) ([]roll, error) {
	t, _ := book.ImprovTables()
	for _, outcome := range t.SearchOutcomes {
		if outcome.Successes != successes {
			continue
		}
		var given []roll
		for range outcome.Punishments {
			r, err := rollConsequence(t, "Castigo", func(row book.RewardRoll) string { return labelOrRaw(t.PunishmentLabels, row.Punishment) })
			if err != nil {
				return nil, err
			}
			given = append(given, r)
		}
		for i := range outcome.Rewards {
			r, err := rollConsequence(t, rewardName(i, outcome.Rewards), func(row book.RewardRoll) string { return labelOrRaw(t.RewardLabels, row.Reward) })
			if err != nil {
				return nil, err
			}
			given = append(given, r)
		}
		return given, nil
	}
	return nil, fmt.Errorf("a busca são três testes, de 0 a 3 sucessos, e vieram %d", successes)
}

// rollConsequence rola o d6 da Tabela 6-7 e lê da linha a coluna que `column` escolhe.
func rollConsequence(t book.GMTables, name string, column func(book.RewardRoll) string) (roll, error) {
	d, err := engine.RollDie(6)
	if err != nil {
		return roll{}, err
	}
	row, err := engine.RowForRoll(t.RewardPunishment, d.Value, "Tabela 6-7")
	if err != nil {
		return roll{}, err
	}
	return roll{Roll: d.Value, Text: column(row), Detail: name}, nil
}

func rewardName(index, of int) string {
	if of == 1 {
		return "Recompensa"
	}
	return []string{"Primeira recompensa", "Segunda recompensa"}[index]
}

// successesLabel e consequenceLabel são as duas linhas do botão de cada resultado da busca.
func successesLabel(o book.SearchOutcome) string {
	return ui.Plural(int64(o.Successes), "sucesso", "sucessos")
}

func consequenceLabel(o book.SearchOutcome) string {
	switch {
	case o.Punishments > 0:
		return ui.Plural(int64(o.Punishments), "castigo", "castigos")
	case o.Rewards > 0:
		return ui.Plural(int64(o.Rewards), "recompensa", "recompensas")
	}
	return "Nada"
}

// ── a viagem ─────────────────────────────────────────────────────────────────

const (
	travelSpeedDefault    = 9
	travelDistanceDefault = 60
	// Os tetos só barram o número que ninguém quis digitar.
	travelSpeedMax    = 1000
	travelDistanceMax = 100_000
)

// answerTrip faz a conta do caminho, e não responde nada quando falta um dos números.
func answerTrip(v improvView) improvView {
	if v.TravelSpeed > travelSpeedMax || v.TravelDistance > travelDistanceMax {
		return v
	}
	pace := engine.TravelPaceAt(v.TravelSpeed).Under(engine.TravelConditions{
		DifficultTerrain: v.DifficultTerrain, BadWeather: v.BadWeather, ForcedMarch: v.ForcedMarch,
	})
	trip, err := engine.TimeToTravel(pace, v.TravelDistance)
	if err != nil {
		return v
	}
	v.Trip = tripWritten(trip)
	v.Pace = fmt.Sprintf("%s km por hora, %s km por dia", decimalComma(pace.KmPerHour), decimalComma(pace.KmPerDay))
	if v.ForcedMarch {
		v.March = marchWritten(trip)
	}
	return v
}

// tripWritten é a duração como se fala: "1 dia e 5 h 20 min".
func tripWritten(trip engine.TravelTime) string {
	var clock []string
	if trip.Hours > 0 {
		clock = append(clock, fmt.Sprintf("%d h", trip.Hours))
	}
	if trip.Minutes > 0 {
		clock = append(clock, fmt.Sprintf("%d min", trip.Minutes))
	}
	var parts []string
	if trip.Days > 0 {
		parts = append(parts, ui.Plural(int64(trip.Days), "dia", "dias"))
	}
	if len(clock) > 0 {
		parts = append(parts, strings.Join(clock, " "))
	}
	if len(parts) == 0 {
		return "Menos de 1 min"
	}
	return strings.Join(parts, " e ")
}

// marchWritten são os testes da marcha forçada. Quem passou e quem falhou é da mesa: o cartão só diz a CD e o que se perde.
func marchWritten(trip engine.TravelTime) string {
	climbs := ""
	if hours := trip.ForcedMarchHours(); hours > 1 {
		climbs = fmt.Sprintf(", e +1 por teste até CD %d na %dª", engine.ForcedMarchDC(hours), hours)
	}
	return fmt.Sprintf("Fortitude a cada hora: CD %d na 1ª%s. Quem falha perde 1d6 PV.", engine.ForcedMarchDC(1), climbs)
}

// decimalComma é o número como o livro o escreve, com até duas casas: 2,25.
func decimalComma(n float64) string { return numberPtBR(math.Round(n*100) / 100) }

// fieldNumber é o valor de um campo numérico, que o HTML só aceita com ponto.
func fieldNumber(n float64) string { return strconv.FormatFloat(n, 'f', -1, 64) }

func withSign(n int) string { return fmt.Sprintf("%+d", n) }
