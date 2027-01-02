#!/usr/bin/env bash
# Confere o catálogo com o livro: roda todo `cmd/audit/<nome>` e reprova se algum reprovar.
#
#   engine-go/scripts/audit-catalog.sh
#
# A LISTA É A PASTA: auditor novo entra sozinho, e não há uma segunda lista para alguém esquecer. Fora fica só o
# `pointers`, que dá candidatos para uma pessoa julgar, e não veredito.
#
# Só o portão local (`scripts/ci-local.sh`) chama este script: quase todos leem o PDF, que é gitignorado e não existe na
# CI. Lá roda só o `coverage`, que não o lê. SEM O LIVRO ESTE SCRIPT REPROVA em vez de pular: auditor que não rodou é
# lacuna, e um "ok" por cima dela seria mentira.
set -uo pipefail
cd "$(dirname "$0")/.." || exit 2
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/bin"
go build -o "$work/bin/" ./cmd/audit/... || exit 1
rm "$work/bin/pointers"

# Em paralelo: um por um, a espera é a soma; juntos, é a do mais lento.
for auditor in "$work"/bin/*; do
  name=$(basename "$auditor")
  ("$auditor" >"$work/$name.log" 2>&1 || touch "$work/$name.failed") &
done
wait

failed=0
for log in "$work"/*.log; do
  name=$(basename "$log" .log)
  if [ -e "$work/$name.failed" ]; then
    failed=$((failed + 1))
    echo "== REPROVOU $name"
    cat "$log"
  fi
done
if [ "$failed" -gt 0 ]; then
  echo
  echo "Auditores que reprovaram: $failed. Rode um só com: cd engine-go && go run ./cmd/audit/<nome>"
  exit 1
fi
