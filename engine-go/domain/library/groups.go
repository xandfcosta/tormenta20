package library

// Pose é como a imagem fica no mapa.
type Pose string

const (
	// Glyph é a silhueta: desenho branco sobre a cor da peça.
	Glyph Pose = "glyph"
	// Bordered é o retrato cortado na cintura ou na coxa, que só se sustenta dentro da peça redonda.
	Bordered Pose = "bordered"
	// Standing é o boneco (ver GLOSSARY).
	Standing Pose = "standing"
	// Loose é o objeto visto de cima, sem peça em volta: ele já traz a sombra dele.
	Loose Pose = "loose"
)

// Group é o que se procura junto na Biblioteca.
type Group struct {
	ID, Label string
	Kind      Kind
}

var (
	people              = Group{"people", "Humanos", Creature}
	elves               = Group{"elves", "Elfos e fadas", Creature}
	dwarves             = Group{"dwarves", "Anões", Creature}
	goblinoids          = Group{"goblinoids", "Goblinoides", Creature}
	orcs                = Group{"orcs", "Orcs", Creature}
	giants              = Group{"giants", "Gigantes, ogros e trolls", Creature}
	undead              = Group{"undead", "Mortos-vivos", Creature}
	monsters            = Group{"monsters", "Monstros", Creature}
	dragons             = Group{"dragons", "Dragões", Creature}
	reptiles            = Group{"reptiles", "Povo réptil", Creature}
	seaFolk             = Group{"sea-folk", "Povo do mar", Creature}
	animals             = Group{"animals", "Animais", Creature}
	insects             = Group{"insects", "Insetos e aranhas", Creature}
	furniture           = Group{"furniture", "Móveis e cenário", Object}
	buildings           = Group{"buildings", "Construções", Object}
	nature              = Group{"nature", "Natureza", Object}
	items               = Group{"items", "Itens", Object}
	weapons             = Group{"weapons", "Armas", Object}
	magic               = Group{"magic", "Magia", Object}
	ships               = Group{"ships", "Embarcações", Object}
	creatureSilhouettes = Group{"creature-silhouettes", "Silhuetas", Creature}
	objectSilhouettes   = Group{"object-silhouettes", "Silhuetas", Object}
)

// Groups são os grupos, na ordem em que a Biblioteca os mostra.
var Groups = []Group{
	people, elves, dwarves, goblinoids, orcs, giants, undead, monsters, dragons, reptiles, seaFolk, animals, insects, creatureSilhouettes,
	furniture, buildings, nature, items, weapons, magic, ships, objectSilhouettes,
}
