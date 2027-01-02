package book

import "t20engine/domain/catalog/transcript"

// AS TABELAS DO CAPÍTULO 6 e o esqueleto de masmorra, tipados (ALE-278).
//
// Elas moravam na view do Improviso, que lia `catalog.Resource` DIRETO —
// exatamente o defeito que o guarda de fronteira da forja pegou no primeiro dia
// (`items.go` contornando a camada tipada) e que continuou sentado ali por três
// fatias. A regra que decidiu o destino é a mesma daquele achado: **o destino de
// uma função é a DEPENDÊNCIA dela**. Estas lêem catálogo, então são do livro —
// mesmo que só a Mesa do Mestre as use.
//
// Não confundir com `master`, que é a TELA (ver o GLOSSARY): `gm` aqui é o nome
// do recurso no catálogo (`gm-tables`), e a fronteira não se renomeia por
// estética.

// As páginas do livro onde cada tabela do Improviso ESTÁ — e não onde o texto
// fala dela: a 6-7 é mencionada na p278 e o corpo dela está na p279, e quem segue
// a citação quer conferir um resultado. A tela cita estas, e os auditores acham
// cada tabela na página daqui: o do capítulo 6 (`cmd/audit/gmtables`), e o dos
// artefatos para o Baralho do Caos.
const (
	NPCTiersPage           = 259 // Tabela 6-1
	DungeonIdeasPage       = 263 // Tabela 6-2
	DungeonSizesPage       = 263 // o tamanho da masmorra, que não é tabela
	DoorsPage              = 265 // Tabela 6-3
	WeatherPage            = 267 // o clima não tem número: é prosa
	RuinPage               = 269 // a Ruína não tem número: é prosa
	TravelPage             = 270 // Tabela 6-4
	ChaseEventsPage        = 274 // Tabela 6-5
	SearchChallengesPage   = 279 // Tabela 6-6
	SearchConsequencesPage = 279 // Tabela 6-7
	ChaosDeckPage          = 347 // o Baralho do Caos, que é do Cap 8: a regra própria de um artefato
)

// TableLabels são os rótulos de uma tabela, pela chave que a linha guarda, na ordem em que foram escritos.
type TableLabels = transcript.OrderedMap[string]

// ChaosCard é uma carta do BARALHO DO CAOS (p347), que casa por faixa de 1d%.
//
// Ela é a única das tabelas daqui que não é do Capítulo 6: o Baralho é um
// ARTEFATO, e as 22 cartas são a regra própria do verbete dele. Mora aqui pela
// mesma razão que as outras — é tabela que o MESTRE rola, e o Improviso é o
// lugar onde se procura uma tabela para rolar.
type ChaosCard = transcript.ChaosCard

// SearchOutcome é o que tantos sucessos numa busca rendem, e RewardRoll a linha do d6 que diz qual.
type (
	SearchOutcome = transcript.SearchOutcome
	RewardRoll    = transcript.RewardRoll
)

// DungeonIdea é uma linha da tabela de ideias de masmorra, casando por face.
type DungeonIdea = transcript.DungeonIdea

// DungeonSize é uma faixa de salas, com o ritmo que o livro recomenda para ela.
type DungeonSize = transcript.DungeonSize

// GMTables é o recurso `gm-tables` inteiro: as tabelas que se rola e as que só se consulta.
type GMTables = transcript.GMTableBook

// DungeonDesign é o recurso `dungeon-design`: o esqueleto de masmorra.
type DungeonDesign = transcript.DungeonDesignTable

// ImprovTables devolve os dois recursos juntos, porque a cena do Improviso usa os dois na mesma carga. São os
// valores do livro transcrito, lidos direto: quem os recebe só os consulta.
func ImprovTables() (GMTables, DungeonDesign) {
	return transcript.GMTables, transcript.DungeonDesign
}
