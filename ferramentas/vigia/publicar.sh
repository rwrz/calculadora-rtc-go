#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Publica o que a vigia preparou (desenho §4.6): a issue de porte ou o PR de base nova. Roda no vigia.yml, no
# checkout do calculadora-rtc-go, com GH_TOKEN. A issue é achada pelo título e o PR pela branch: rodar de novo
# comenta e atualiza, não duplica.
#
#   ferramentas/vigia/publicar.sh <pasta de saída da vigia>
set -euo pipefail

saida=${1:?uso: publicar.sh <pasta de saída da vigia>}
decisao="$saida/decisao.json"
publicar=$(jq -r '.publicar' "$decisao")
titulo=$(jq -r '.titulo // ""' "$decisao")
branch=$(jq -r '.branch // ""' "$decisao")

case "$publicar" in
nada)
	echo "vigia: nada a fazer"
	;;
issue)
	num=$(gh issue list --state open --limit 200 --json number,title |
		jq -r --arg t "$titulo" '[.[] | select(.title == $t) | .number] | first // empty')
	if [ -n "$num" ]; then
		gh issue comment "$num" --body-file "$saida/issue.md"
		echo "vigia: comentou na issue #$num ($titulo)"
	else
		gh issue create --title "$titulo" --body-file "$saida/issue.md"
		echo "vigia: abriu a issue $titulo"
	fi
	;;
pr)
	calc=$(jq -r '.calc | ascii_upcase' "$decisao")
	tag=$(jq -r '.novo.tag' "$decisao")
	titulo_pr="$calc $tag: base nova (só dados)"
	git checkout -B "$branch"
	git add -A internal porte README.md CHANGELOG.md
	git -c user.name="github-actions[bot]" -c user.email="41898282+github-actions[bot]@users.noreply.github.com" \
		commit -q -m "$titulo_pr" -m "Gerado pela vigia (ferramentas/vigia)."
	git push --force origin "$branch"
	num=$(gh pr list --state open --head "$branch" --json number | jq -r 'first.number // empty')
	if [ -n "$num" ]; then
		gh pr edit "$num" --body-file "$saida/pr.md"
		gh pr comment "$num" --body "A vigia rodou de novo e atualizou a branch \`$branch\`."
		echo "vigia: atualizou o PR #$num"
	else
		gh pr create --base main --head "$branch" --title "$titulo_pr" --body-file "$saida/pr.md"
		echo "vigia: abriu o PR $titulo_pr"
	fi
	;;
*)
	echo "vigia: publicar desconhecido: $publicar" >&2
	exit 1
	;;
esac
