-- Os PODERES CONCEDIDOS do devoto (p127, p132-136) saem da coluna JSON
-- characters.godPowers e passam a ter tabela propria, uma linha por poder, na
-- ordem em que foram escolhidos (o id AUTOINCREMENT, como em character_races).
--
-- A coluna guardava o NOME do poder; a tabela guarda o ID do catalogo. O SQL
-- nao conhece o catalogo, entao o mapa nome -> id vai escrito abaixo, tirado
-- do livro transcrito no dia desta migracao. Um nome fora do mapa passa como
-- esta: os leitores ignoram o que nao casa com um poder do livro, como ja
-- ignoravam, e apaga-lo perderia o dado em silencio.
--
-- O OR IGNORE guarda a chave UNIQUE de um array antigo que repetisse um poder:
-- fica o primeiro, que e o que a leitura de antes (um conjunto ordenado) via.
-- +goose Up
CREATE TABLE character_granted_powers (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  characterId INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  powerId     TEXT    NOT NULL,
  UNIQUE (characterId, powerId)
);

INSERT OR IGNORE INTO character_granted_powers (characterId, powerId)
WITH granted(name, id) AS (VALUES
  ('Afinidade com a Tormenta', 'afinidade-com-a-tormenta'),
  ('Almejar o Impossível', 'almejar-o-impossivel'),
  ('Anfíbio', 'anfibio'),
  ('Apostar com o Trapaceiro', 'apostar-com-o-trapaceiro'),
  ('Armas da Ambição', 'armas-da-ambicao'),
  ('Arsenal das Profundezas', 'arsenal-das-profundezas'),
  ('Astúcia da Serpente', 'astucia-da-serpente'),
  ('Ataque Piedoso', 'ataque-piedoso'),
  ('Aura Restauradora', 'aura-restauradora'),
  ('Aura de Medo', 'aura-de-medo'),
  ('Aura de Paz', 'aura-de-paz'),
  ('Bênção do Mana', 'bencao-do-mana'),
  ('Carícia Sombria', 'caricia-sombria'),
  ('Centelha Mágica', 'centelha-magica'),
  ('Compreender os Ermos', 'compreender-os-ermos'),
  ('Conhecimento Enciclopédico', 'conhecimento-enciclopedico'),
  ('Conjurar Arma', 'conjurar-arma'),
  ('Coragem Total', 'coragem-total'),
  ('Cura Gentil', 'cura-gentil'),
  ('Curandeira Perfeita', 'curandeira-perfeita'),
  ('Dedo Verde', 'dedo-verde'),
  ('Descanso Natural', 'descanso-natural'),
  ('Dom da Esperança', 'dom-da-esperanca'),
  ('Dom da Imortalidade', 'dom-da-imortalidade'),
  ('Dom da Profecia', 'dom-da-profecia'),
  ('Dom da Ressurreição', 'dom-da-ressurreicao'),
  ('Dom da Verdade', 'dom-da-verdade'),
  ('Escamas Dracônicas', 'escamas-draconicas'),
  ('Escudo Mágico', 'escudo-magico'),
  ('Espada Justiceira', 'espada-justiceira'),
  ('Espada Solar', 'espada-solar'),
  ('Familiar Ofídico', 'familiar-ofidico'),
  ('Farsa do Fingidor', 'farsa-do-fingidor'),
  ('Forma de Macaco', 'forma-de-macaco'),
  ('Fulgor Solar', 'fulgor-solar'),
  ('Fé Guerreira', 'fe-guerreira'),
  ('Fúria Divina', 'furia-divina'),
  ('Golpista Divino', 'golpista-divino'),
  ('Habitante do Deserto', 'habitante-do-deserto'),
  ('Inimigo de Tenebra', 'inimigo-de-tenebra'),
  ('Kiai Divino', 'kiai-divino'),
  ('Liberdade Divina', 'liberdade-divina'),
  ('Manto da Penumbra', 'manto-da-penumbra'),
  ('Mente Analítica', 'mente-analitica'),
  ('Mente Vazia', 'mente-vazia'),
  ('Mestre dos Mares', 'mestre-dos-mares'),
  ('Olhar Amedrontador', 'olhar-amedrontador'),
  ('Palavras de Bondade', 'palavras-de-bondade'),
  ('Percepção Temporal', 'percepcao-temporal'),
  ('Pesquisa Abençoada', 'pesquisa-abencoada'),
  ('Poder Oculto', 'poder-oculto'),
  ('Presas Primordiais', 'presas-primordiais'),
  ('Presas Venenosas', 'presas-venenosas'),
  ('Rejeição Divina', 'rejeicao-divina'),
  ('Reparar Injustiça', 'reparar-injustica'),
  ('Sangue Ofídico', 'sangue-ofidico'),
  ('Sangue de Ferro', 'sangue-de-ferro'),
  ('Servos do Dragão', 'servos-do-dragao'),
  ('Sopro do Mar', 'sopro-do-mar'),
  ('Sorte dos Loucos', 'sorte-dos-loucos'),
  ('Talento Artístico', 'talento-artistico'),
  ('Teurgista Místico', 'teurgista-mistico'),
  ('Tradição de Lin-Wu', 'tradicao-de-lin-wu'),
  ('Transmissão da Loucura', 'transmissao-da-loucura'),
  ('Tropas Duyshidakk', 'tropas-duyshidakk'),
  ('Urro Divino', 'urro-divino'),
  ('Visão nas Trevas', 'visao-nas-trevas'),
  ('Voz da Civilização', 'voz-da-civilizacao'),
  ('Voz da Natureza', 'voz-da-natureza'),
  ('Voz dos Monstros', 'voz-dos-monstros'),
  ('Zumbificar', 'zumbificar'),
  ('Êxtase da Loucura', 'extase-da-loucura')
)
SELECT c.id, COALESCE(granted.id, j.value)
FROM characters c, json_each(c.godPowers) j
LEFT JOIN granted ON granted.name = j.value
WHERE json_valid(c.godPowers)
ORDER BY c.id, j.key;

ALTER TABLE characters DROP COLUMN godpowers;

-- +goose Down
-- A volta guarda o id, e nao o nome: o mapa inverso seria uma segunda copia do
-- livro. Quem desce precisa que os leitores de antes leiam id, o que eles nao
-- fazem; a descida existe para a forma do esquema, nao para o dado.
ALTER TABLE characters ADD COLUMN godPowers TEXT NOT NULL DEFAULT '[]';

UPDATE characters SET godPowers = COALESCE(
  (SELECT json_group_array(powerId) FROM
    (SELECT powerId FROM character_granted_powers WHERE characterId = characters.id ORDER BY id)),
  '[]');

DROP TABLE character_granted_powers;
