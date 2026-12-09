#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Publica o que a vigia preparou (desenho §4.6): a issue de porte ou o PR de base nova. Roda no vigia.yml, no
# checkout do calculadora-rtc-go, com GH_TOKEN.
#
# Rodar de novo não duplica:
# - a issue é achada pelo título e o PR pela branch, abertos ou fechados;
# - fechado é decisão do dono: a vigia não reabre nem abre outro;
# - aberto só recebe comentário quando a decisão muda (a assinatura no topo do corpo, <!-- vigia:... -->);
# - quando a tag chega, a issue "sem tag" da mesma versão é fechada apontando para a nova.
#
#   ferramentas/vigia/publicar.sh <pasta de saída da vigia>
set -euo pipefail

saida=${1:?uso: publicar.sh <pasta de saída da vigia>}
decisao="$saida/decisao.json"
publicar=$(jq -r '.publicar' "$decisao")
titulo=$(jq -r '.titulo // ""' "$decisao")
branch=$(jq -r '.branch // ""' "$decisao")
marca="<!-- vigia:$(jq -r '.assinatura // ""' "$decisao") -->"

# ja_dito <issue|pr> <número>: a assinatura atual já está no corpo ou num comentário.
ja_dito() {
	# A busca fica no jq: um grep -q sai cedo e, com pipefail, o SIGPIPE do jq viraria "não achou" em issue grande.
	gh "$1" view "$2" --json body,comments |
		jq -e --arg m "$marca" '[.body, .comments[].body] | any((. // "") | contains($m))' >/dev/null
}

# fechar_sem_tag <onde está o porte agora>: com tag, fecha as issues abertas "<CALC> <número> (sem tag, ...): porte".
fechar_sem_tag() {
	if [ "$(jq -r '.sem_tag // false' "$decisao")" = true ]; then
		return
	fi
	local prefixo
	prefixo="$(jq -r '.calc | ascii_upcase' "$decisao") $(jq -r '.novo.numero // ""' "$decisao") (sem tag, "
	gh issue list --state open --limit 500 --json number,title |
		jq -r --arg p "$prefixo" '.[] | select((.title | startswith($p)) and (.title | endswith("): porte"))) | .number' |
		while read -r n; do
			gh issue close "$n" --comment "A tag $(jq -r '.novo.tag' "$decisao") chegou; o porte segue em $1."
			echo "vigia: fechou a issue sem tag #$n"
		done
}

case "$publicar" in
nada)
	echo "vigia: nada a fazer"
	;;
issue)
	lista=$(gh issue list --state all --limit 500 --json number,title,state)
	aberta=$(jq -r --arg t "$titulo" '[.[] | select(.title == $t and .state == "OPEN") | .number] | first // empty' <<<"$lista")
	fechada=$(jq -r --arg t "$titulo" '[.[] | select(.title == $t and .state != "OPEN") | .number] | first // empty' <<<"$lista")
	if [ -n "$aberta" ]; then
		if ja_dito issue "$aberta"; then
			echo "vigia: a issue #$aberta já diz isto"
		else
			gh issue comment "$aberta" --body-file "$saida/issue.md"
			echo "vigia: comentou na issue #$aberta ($titulo)"
		fi
		onde="#$aberta"
	elif [ -n "$fechada" ]; then
		echo "vigia: a issue #$fechada ($titulo) foi fechada; decisão do dono, não abre outra"
		onde="#$fechada"
	else
		onde=$(gh issue create --title "$titulo" --body-file "$saida/issue.md")
		echo "vigia: abriu a issue $titulo"
	fi
	fechar_sem_tag "$onde"
	;;
pr)
	calc=$(jq -r '.calc | ascii_upcase' "$decisao")
	tag=$(jq -r '.novo.tag' "$decisao")
	titulo_pr="$calc $tag: base nova (só dados)"
	prs=$(gh pr list --state all --head "$branch" --json number,state)
	aberto=$(jq -r '[.[] | select(.state == "OPEN") | .number] | first // empty' <<<"$prs")
	fechado=$(jq -r '[.[] | select(.state != "OPEN") | .number] | first // empty' <<<"$prs")
	if [ -n "$aberto" ] && ja_dito pr "$aberto"; then
		echo "vigia: o PR #$aberto já diz isto"
	elif [ -z "$aberto" ] && [ -n "$fechado" ]; then
		echo "vigia: o PR #$fechado ($branch) foi fechado; decisão do dono, não abre outro"
	else
		git checkout -B "$branch"
		git add -A internal porte README.md CHANGELOG.md
		git -c user.name="github-actions[bot]" -c user.email="41898282+github-actions[bot]@users.noreply.github.com" \
			commit -q -m "$titulo_pr" -m "Gerado pela vigia (ferramentas/vigia)."
		git push --force origin "$branch"
		if [ -n "$aberto" ]; then
			gh pr edit "$aberto" --body-file "$saida/pr.md"
			gh pr comment "$aberto" --body "A vigia rodou de novo, a decisão mudou e a branch \`$branch\` foi atualizada."
			echo "vigia: atualizou o PR #$aberto"
		else
			gh pr create --base main --head "$branch" --title "$titulo_pr" --body-file "$saida/pr.md"
			echo "vigia: abriu o PR $titulo_pr"
		fi
	fi
	fechar_sem_tag "o PR da branch \`$branch\`"
	;;
*)
	echo "vigia: publicar desconhecido: $publicar" >&2
	exit 1
	;;
esac
