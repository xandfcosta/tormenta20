package board

import "fmt"

// O CHÃO DO LUGAR — a APARÊNCIA da cena (pedra, taverna, floresta, ermo, cripta,
// papel). Ver GLOSSARY.md: não é o TERRENO, que é o que o quadrado FAZ e mora
// no `terrain.go`; um é como a cena se parece, o outro é quanto custa
// atravessá-la.
//
// Ele mora aqui e não no arquivo de uma tela pelo motivo do `terrain.go`:
// domínio compartilhado não mora em maquinário de renderização.

// PlaceGround é uma das aparências que o lugar pode ter. Ver GLOSSARY.md: é o
// CHÃO, e não o terreno difícil — um é como a cena se parece, o outro é quanto
// custa atravessá-la.
type PlaceGround struct {
	ID    string
	Label string
	// Textured diz que ele é uma foto de chão, que se repete debaixo da grade; os outros são só tinta.
	Textured bool
}

// Texture é o arquivo da textura entre os estáticos, vazio no chão que é só tinta.
//
//	board.GroundNamed("grass").Texture() // "grounds/grass.webp"
func (g PlaceGround) Texture() string {
	if !g.Textured {
		return ""
	}
	return "grounds/" + g.ID + ".webp"
}

// PlaceGrounds é a lista que o mestre escolhe ao abrir uma cena.
//
// Ela vive aqui e não na tela porque o CSS já a tem em `.ground-*`, e uma segunda
// cópia escrita à mão no templ é como nasce a opção que a tela oferece e o CSS
// não sabe pintar. O `TestEveryOfferedGroundCanBePainted` amarra esta lista ao CSS: acrescentar
// um chão aqui sem pintá-lo lá derruba o guarda.
//
// O PRIMEIRO é o padrão de quem não escolhe.
var PlaceGrounds = []PlaceGround{
	{ID: "stone", Label: "Pedra"},
	{ID: "tavern", Label: "Taverna"},
	{ID: "forest", Label: "Floresta"},
	{ID: "wilds", Label: "Ermo"},
	{ID: "crypt", Label: "Cripta"},
	{ID: "paper", Label: "Papel"},
	{ID: "paving", Label: "Calçamento", Textured: true},
	{ID: "tiles", Label: "Lajes", Textured: true},
	{ID: "planks", Label: "Tábuas", Textured: true},
	{ID: "grass", Label: "Grama", Textured: true},
	{ID: "dirt", Label: "Terra", Textured: true},
	{ID: "sand", Label: "Areia", Textured: true},
	{ID: "rock", Label: "Rocha", Textured: true},
	{ID: "snow", Label: "Neve", Textured: true},
}

// DefaultGround é o que o servidor usa quando ninguém escolheu.
func DefaultGround() string { return PlaceGrounds[0].ID }

// KnownGround devolve o chão pedido se ele existe, ou o PADRÃO.
//
// TODO caminho que grava chão passa por ela, e não só o de abrir cena: gravar
// o que chegar do formulário deixa um cliente velho — ou um endereço guardado —
// pôr um chão que a folha não sabe pintar, e o mapa desenha SEM TEXTURA, sem
// erro em lugar nenhum.
//
// O padrão em vez da recusa é a mesma escolha que a cena já fazia: chão é
// APARÊNCIA, e derrubar a criação de um lugar por causa dela seria caro demais
// para o que se perde.
func KnownGround(asked string) string { return GroundNamed(asked).ID }

// GroundNamed é o chão pedido, ou o padrão quando ele não existe.
func GroundNamed(asked string) PlaceGround {
	for _, ground := range PlaceGrounds {
		if ground.ID == asked {
			return ground
		}
	}
	return PlaceGrounds[0]
}

// ChangeGround troca o chão do lugar com ele aberto. Aqui o desconhecido é recusado: quem abre uma cena precisa de algum
// chão, e quem troca já tem um.
func ChangeGround(b *BoardState, asked string) error {
	if GroundNamed(asked).ID != asked {
		return fmt.Errorf("o chão %q não existe", asked)
	}
	if b.Terrain != asked {
		b.Terrain = asked
		b.Version++
	}
	return nil
}
