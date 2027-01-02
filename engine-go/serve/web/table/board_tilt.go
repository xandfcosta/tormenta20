package table

// A VISTA 2,5D (ver GLOSSARY): o mesmo mapa inclinado, com as peças em pé como miniaturas de papel. É só desenho, e de quem
// olha: o servidor não sabe dela, e por isso o sinal é local (o `_`). A inclinação mora inteira na folha (`board-tilt.css`), e
// quem desfaz a conta do ponteiro é o `lib/board-tilt.ts`.

// tiltKey é onde o aparelho guarda a escolha. Sem ela, a vista é a 2D.
const tiltKey = "t20-board-tilted"

const tiltSignals = "_board_tilted: localStorage.getItem('" + tiltKey + "') === 'on', _pointer_awake: false"

const togglesTilt = "$_board_tilted = !$_board_tilted; localStorage.setItem('" + tiltKey + "', $_board_tilted ? 'on' : 'off')"

// boardTilts é quando a cena se inclina. Encaixar o mapa de fundo é trabalho rente à grade, e pede a vista de cima.
const boardTilts = "$_board_tilted && !$map_card"

// pointerWakes mostra o botão da Tela da mesa enquanto o mouse anda: ali ninguém o segura, e um botão parado taparia o mapa.
const pointerWakes = "$_pointer_awake = true; clearTimeout(el.pointerTimer); el.pointerTimer = setTimeout(() => $_pointer_awake = false, 2500)"
