#!/usr/bin/env node
// Confere que todo link RELATIVO dos `.md` versionados aponta para um arquivo que existe.
//
// Só o relativo, de propósito: o link para fora (http) depende da rede, e um portão que reprova
// porque um site caiu ensina a ignorar o portão. O alvo depois do `#` também fica de fora — a
// âncora é o título da seção, e conferir exigiria reimplementar a regra de âncora do GitHub.
//
// Uso: node scripts/check-md-links.mjs (da raiz do repositório).
import { execFileSync } from 'node:child_process';
import { existsSync, readFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';

const root = resolve(dirname(new URL(import.meta.url).pathname), '..');
const files = execFileSync('git', ['-C', root, 'ls-files', '-z', '--', '*.md'], { encoding: 'utf8' })
  .split('\0')
  .filter(Boolean);

// O alvo de `[texto](alvo)`, de `![texto](alvo)` e da definição `[rótulo]: alvo`.
const inline = /!?\[[^\]]*\]\(\s*<?([^)\s>]+)>?(?:\s+"[^"]*")?\s*\)/g;
const definition = /^\s*\[[^\]]+\]:\s*<?(\S+?)>?(?:\s+"[^"]*")?\s*$/;
const external = /^(?:[a-z][a-z0-9+.-]*:|#|\/\/)/i;

// O alvo que o `.gitignore` exclui é arquivo LOCAL de propósito — o PDF do livro, que não se
// versiona —, e não existe na worktree nem na CI. Perguntar ao git, e não a uma lista, faz o próximo
// arquivo local valer sem ninguém lembrar de acrescentá-lo aqui.
function ignoredByGit(absolute) {
  try {
    execFileSync('git', ['-C', root, 'check-ignore', '-q', '--no-index', absolute]);
    return true;
  } catch {
    return false;
  }
}

const broken = [];
for (const file of files) {
  const lines = readFileSync(join(root, file), 'utf8').split('\n');
  let fenced = false;
  lines.forEach((raw, index) => {
    if (/^\s*(```|~~~)/.test(raw)) {
      fenced = !fenced;
      return;
    }
    if (fenced) return;
    // O trecho em crase é código citado, e não link: `[a](b)` dentro dele é exemplo.
    const line = raw.replace(/`[^`]*`/g, '');
    const targets = [...line.matchAll(inline)].map((m) => m[1]);
    const def = line.match(definition);
    if (def) targets.push(def[1]);
    for (const target of targets) {
      if (external.test(target)) continue;
      const path = decodeURIComponent(target.split('#')[0].split('?')[0]);
      if (path === '') continue;
      // O alvo que começa em `/` é relativo à raiz do repositório, como o GitHub o lê.
      const absolute = path.startsWith('/') ? join(root, path) : join(root, dirname(file), path);
      if (existsSync(absolute) || ignoredByGit(absolute)) continue;
      broken.push(`${file}:${index + 1} aponta para "${target}", que não existe`);
    }
  });
}

if (broken.length > 0) {
  console.error(broken.join('\n'));
  console.error(`\n${broken.length} link(s) relativo(s) quebrado(s). Conserte o caminho ou tire o link.`);
  process.exit(1);
}
console.log(`links relativos conferidos em ${files.length} arquivos .md`);
