/**
 * Gera `engine-go/serve/web/ui/icons.templ` a partir do lucide INSTALADO (ALE-231).
 *
 * Por que gerar em vez de transcrever: as cenas precisam do SVG embutido, e
 * copiar `d="M19 17V5a2 2..."` à mão setenta vezes é transcrição — a mesma
 * classe de erro que a auditoria do bestiário encontrou 44 vezes, e que nenhum
 * teste pega, porque um path errado é um path válido.
 *
 * Ele resolve o APELIDO: a lista abaixo escreve `Users2`, e o lucide guarda esse
 * ícone em `users-round.mjs`. Deixar o gerador achar o arquivo é o que impede o
 * desenho de mudar sozinho quando o pacote renomeia alguma coisa.
 *
 * A VERSÃO do lucide é fixada SEM acento circunflexo no `package.json`, e isso
 * não é zelo: com `^`, o pnpm sobe de minor e redesenha ícone sem ninguém pedir.
 * Medido — de 1.34 para 1.45 mudam cinco traços (ALE-326). Atualizar é ato
 * deliberado, e o diff se confere OLHANDO, como o do oráculo se confere no livro.
 *
 *   node scripts/gen-icons-templ.mjs
 */
import { readFileSync, writeFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const AQUI = dirname(fileURLToPath(import.meta.url))
const LUCIDE = resolve(AQUI, '../node_modules/lucide/dist/esm')
// O destino MUDOU de lugar DUAS vezes e o gerador não foi junto nenhuma delas.
// Na ALE-230 ele escrevia `api/piloto_icones.templ` e criava um órfão não
// rastreado, sem erro nenhum; na ALE-329, quando os pacotes viraram quatro
// grupos, ele ficou apontando para `web/ui/` e passou a ESTOURAR a CI com
// `ENOENT`. Os irmãos `build-css.sh` e `build-js.sh` foram atualizados na
// mesma issue — este não, porque o caminho dele é uma constante de JS e não
// uma linha de shell que aparece na busca por `serve/api`.
const SAIDA = resolve(AQUI, '../serve/web/ui/icons.templ')

/** Os ícones que as cenas pedem. Acrescentar aqui e rodar o gerador. */
const QUERIDOS = [
  // A porta (ALE-524) e a mesa do mestre no Tempestade (ALE-522). Estes sete
  // entraram à mão no `icons.templ`, e o gerador os apagava a cada rodada.
  'CircleAlert',
  'BookOpen',
  'Paintbrush',
  'ListOrdered',
  'PanelLeftClose',
  'PanelRightOpen',
  'PanelRightClose',
  'ArrowLeftRight',
  'Wind',
  'Users2',
  'Scroll',
  // A barra da sessão (ALE-473): a Ficha e as Ações, que na sessão paralela
  // trocam as espadas pelo alvo — as espadas são da seção Combate.
  'ScrollText',
  'Target',
  'Wand2',
  'PlayCircle',
  'Settings',
  'Volume2',
  'VolumeX',
  'Maximize',
  'Minimize',
  'UserPlus',
  'ShieldCheck',
  'LogOut',
  'ChevronLeft',
  'ChevronRight',
  'Search',
  'Plus',
  'KeyRound',
  'Mail',
  'Crown',
  'Trash2',
  'Flame',
  // A trilha de ferramentas do mestre (ALE-257): a mesma escolha de ícones da
  // SPA, para o mestre que aprendeu a trilha num lado a reconhecer no outro.
  'Skull',
  'Swords',
  'Dices',
  'BookMarked',
  // Os oito catálogos viraram paradas do trilho (ALE-264): cada um precisa do
  // ícone dele. `Skull` (bestiário) e `Wand2` (magias) já estavam na lista.
  'Shield',
  'HeartPulse',
  'Church',
  'Zap',
  'Backpack',
  'Star',
  // A MESA em forma de shell (ALE-269). Ela era a única tela do app ainda
  // desenhada com EMOJI, e emoji não obedece `currentColor`: o 🐉 e o 📝 saíam
  // coloridos sobre a paleta de ouro e ferro, não escureciam quando o botão
  // ficava desabilitado e não acendiam em dourado na vez. Os nomes abaixo são
  // os MESMOS que a `session-gm-view` importa do lucide, para o mestre que
  // aprendeu um lado reconhecer o outro.
  'NotebookPen',
  'PanelLeftOpen',
  // O alternador de ONDE as notas vivem (ALE-218): encostadas ou flutuando.
  'PictureInPicture2',
  'ExternalLink',
  'X',
  'Settings2',
  'Hourglass',
  'Moon',
  'Theater',
  'Library',
  'Info',
  'Minus',
  'Pencil',
  'Eye',
  'EyeOff',
  'Eraser',
  'MapPin',
  'Square',
  'SquareCheck',
  // A RÉGUA e o GABARITO (ALE-269, superfície 8), e o `MousePointer2` que passou
  // a nomear o modo de MOVER: com ferramentas na mão do jogador, "nenhuma
  // ferramenta" deixou de ser um estado que se adivinha e virou um botão.
  'Ruler',
  'Radar',
  'MousePointer2',
  // O CENTRALIZADOR (ALE-269, item 9), o mesmo ícone que a `ViewControls` da SPA.
  'Crosshair',
  // DESFAZER A PARADA (ALE-269, item 10), o mesmo da `MoveBar` da SPA.
  'CornerUpLeft',
  // O seletor de superfícies do jogador (ALE-269): os MESMOS ícones que a
  // `PlayerSurfaceSwitch` da SPA importa. `Users2` já estava na lista.
  'LayoutGrid',
  // O menu de contexto da peça (ALE-206): duplicar.
  'Copy',
  // A MÃO que arrasta a vista sobre o plano infinito (ALE-203). É o ícone que
  // toda ferramenta de tela infinita usa para o mesmo gesto — Figma, Excalidraw,
  // Miro —, e reconhecê-lo é metade do que faz a ferramenta ser descoberta.
  'Hand',
  // O DESENHO DAS ESPÉCIES DE TERRENO (ALE-203, escolha do dono): cada uma ganha
  // um ícone num canto próprio da casa, e o mesmo ícone marca o pincel no
  // trilho. `Shield` (cobertura) e `EyeOff` (camuflagem) já estavam na lista —
  // e as duas foram escolhidas por dizerem a REGRA da espécie, não a aparência
  // dela: +5 na Defesa e 20% de chance de falha.
  'Waves',
  'Mountain',
  // O painel de Proficiências (ALE-272) diz o estado de cada categoria por
  // ícone, além do traço e do `aria-pressed` — `X` já estava na lista, e o par
  // dele faltava.
  'Check',
  // O painel de Combate (ALE-272, fatia 3): os MESMOS ícones que a
  // `combat-stats` e a `magic-stats` da SPA importam. `Shield`, `ShieldCheck`,
  // `Crosshair` e `Zap` já estavam na lista.
  //
  // `Sword` no SINGULAR, e ele NÃO é o `Swords` que já está aqui: aquele é o
  // ícone da ABA Combate na barra, este é o do ataque corpo a corpo e o do
  // cartão de arma. Dois desenhos diferentes com nomes a uma letra de distância.
  'Sword',
  'Sparkles',
  // O painel de Perícias (ALE-272, fatia 4): o haltere do treino, o cadeado da
  // perícia que o livro fecha sem treinamento, e a lixeira do ofício. `Star`,
  // `Search`, `Plus` e `Scroll` já estavam na lista.
  'Dumbbell',
  // A gaveta de filtros do celular deitado (ALE-230): a única porta para os
  // filtros naquela forma precisa parecer um controle de filtro.
  'SlidersHorizontal',
  'Lock',
  // A Mochila (ALE-272, fatia 7): o glifo de cada categoria no ladrilho, os
  // mesmos que a `bag-tile` da SPA escolhe. `Sword`, `Shield` e `Wand2` já
  // estavam na lista — a arma, a proteção e o item arcano de empunhar.
  'Shirt',
  'FlaskConical',
  'Utensils',
  'Package',
  'PackagePlus',
  'AlertTriangle',
  'Coins',
  // O sistema novo (ALE-479): a linha que abre a conta e o botão de mais ações.
  'ChevronDown',
  'Ellipsis',
  // O cartão flutuante: a alça visível por onde ele se arrasta.
  'GripVertical',
  // A ENTREGA do mestre, na linha de cada personagem do Grupo.
  'Gift',
]

const indice = readFileSync(resolve(LUCIDE, 'iconsAndAliases.mjs'), 'utf8')

/** Acha o arquivo do ícone seguindo o apelido exportado pelo pacote. */
function arquivoDe(nome) {
  // O nome casa EXATO, e a fronteira não é zelo: `as ScrollText` contém
  // `as Scroll`, e a linha do ScrollText vem ANTES no índice — um casamento por
  // prefixo desenharia o ícone errado sem erro nenhum. A vírgula é opcional
  // porque ícone sem apelido fecha direto: `export { default as Scroll } from`.
  const alvo = new RegExp(`\\bas ${nome}\\s*[,}]`)
  const linha = indice
    .split('\n')
    .find((l) => alvo.test(l) && l.includes("from './icons/"))
  if (!linha) throw new Error(`lucide não exporta ${nome}`)
  return linha.match(/from '\.\/(icons\/[^']+)'/)[1]
}

/** Extrai o `iconNode` do módulo. É um literal JS válido, avaliado como tal. */
function nosDe(arquivo) {
  const fonte = readFileSync(resolve(LUCIDE, arquivo), 'utf8')
  const bruto = fonte.match(/const \w+ = (\[[\s\S]*?\]);\n/)
  if (!bruto) throw new Error(`sem o arranjo do ícone em ${arquivo}`)
  // biome-ignore lint/security/noGlobalEval: dado do pacote que nós instalamos, lido do disco, nunca de rede.
  return eval(bruto[1])
}

function atributos(props) {
  return Object.entries(props)
    .filter(([k]) => k !== 'key')
    .map(([k, v]) => ` ${k}="${String(v).replaceAll('"', '&quot;')}"`)
    .join('')
}

const casos = QUERIDOS.map((nome) => {
  const arquivo = arquivoDe(nome)
  const filhos = nosDe(arquivo)
    .map(([tag, props]) => `\t\t\t\t<${tag}${atributos(props)}></${tag}>`)
    .join('\n')
  return `\t\t\tcase "${nome}":\n${filhos}\n\t\t\t\t// lucide: ${arquivo}`
}).join('\n')

const conteudo = `package ui

// GERADO por \`node scripts/gen-icons-templ.mjs\` — não edite à mão.
//
// Os SVGs vêm do lucide INSTALADO, não transcritos: copiar path à mão é a classe
// de erro que nenhum teste pega, porque um path errado é um path válido. O
// gerador segue o APELIDO do pacote (a SPA escreve \`Users2\`, o lucide 1.x
// guarda em \`users-round.mjs\`), então as duas portas do app desenham o mesmo
// desenho mesmo quando o pacote renomeia alguma coisa.
//
// Ícone novo: acrescente o nome em \`QUERIDOS\` e rode o gerador.

// Icon desenha um ícone do lucide. \`name\` é o nome que a SPA usa.
//
// Sempre \`aria-hidden\`: nos doze usos deste app o ícone acompanha um rótulo em
// texto, e um nome acessível a mais faria o leitor de tela dizer a mesma coisa
// duas vezes. Ícone que precisar de nome próprio pede um componente próprio.
templ Icon(name, class string) {
	<svg
		xmlns="http://www.w3.org/2000/svg"
		width="24"
		height="24"
		viewBox="0 0 24 24"
		fill="none"
		stroke="currentColor"
		stroke-width="2"
		stroke-linecap="round"
		stroke-linejoin="round"
		aria-hidden="true"
		class={ class }
	>
		switch name {
${casos}
		}
	</svg>
}
`

writeFileSync(SAIDA, conteudo)
console.log(`${QUERIDOS.length} ícones → ${SAIDA}`)
