#!/usr/bin/env bash
# Клиент игры «River War»: один запуск = одна операция. Команды — см. help.
# Токен игрока и адрес сервера — из cli/.env (PLAYER_TOKEN, SERVER_URL).
set -euo pipefail
cd "$(dirname "$0")"

[ -f .env ] && { set -a; . ./.env; set +a; }

die() { echo "$*" >&2; exit 1; }

[ -n "${PLAYER_TOKEN:-}" ] || die "PLAYER_TOKEN не задан (cli/.env)"
[ -n "${SERVER_URL:-}" ] || die "SERVER_URL не задан (cli/.env)"
SERVER=${SERVER_URL%/}

api() { # api <путь> <json> -> тело ответа; при ошибке сервера/сети — stderr и код 1
	local raw code body
	raw=$(curl -sS -w '\n%{http_code}' -H 'Content-Type: application/json' -d "$2" "$SERVER$1") ||
		die "сервер недоступен: $SERVER$1"
	code=${raw##*$'\n'}
	body=${raw%$'\n'*}
	if [ "$code" -ge 300 ]; then
		echo "ошибка $code: $(printf '%s' "$body" | jq -r '.message // "нет тела ошибки"')" >&2
		if [ "$code" = 410 ]; then
			echo "сыграйте с ботом: cli/client.sh hello --bot" >&2
		fi
		exit 1
	fi
	printf '%s\n' "$body"
}

game_token() {
	[ -s .game ] || die "нет gameToken: сначала выполни cli/client.sh hello"
	cat .game
}

req() { jq -nc --arg t "$PLAYER_TOKEN" --arg g "$(game_token)" '{userToken: $t, gameToken: $g}'; }

emit() { # JSON в stdout; доски — в stderr, чтобы вывод можно было передать в jq
	local json=$1 own enemy size
	printf '%s\n' "$json" | jq .
	own=$(printf '%s' "$json" | jq -r '.ownBoard // empty')
	enemy=$(printf '%s' "$json" | jq -r '.enemyView // empty')
	[ -n "$own$enemy" ] || return 0
	size=${#own}
	[ -n "$own" ] || own=$(printf '%*s' "$size" '')
	[ -n "$enemy" ] || enemy=$(printf '%*s' "$size" '')
	{
		awk -v n="$size" 'BEGIN {
			for (i = 0; i < n; i++) { t = t (i % 10 ? " " : int(i / 10)); o = o (i % 10) }
			print "      " t; print "      " o
		}'
		printf 'своё |%s|\nвраг  |%s|\n' "$own" "$enemy"
	} >&2
}

usage() {
	cat <<'EOF'
cli/client.sh <команда> [аргументы]   (настройки: cli/.env)

  hello [--bot]   войти в игру; gameToken сохраняется в cli/.game
  status          состояние партии: JSON в stdout, доски в stderr
  placement ...   токены длина:позиция через пробел | auto
  shot N          выстрел по клетке N (0..fieldSize-1)
  ping            проверка доступности сервера

Пример: cli/client.sh hello --bot; cli/client.sh placement auto; cli/client.sh shot 7
EOF
}

# auto_placement <fieldSize> <ships через запятую> -> токены длина:позиция
auto_placement() {
	local size=$1 ships=$2 s p i L ok
	local -a lens tokens
	IFS=, read -ra lens <<<"$ships"
	while :; do
		s=$(printf '%*s' "$size" '' | tr ' ' '.')
		tokens=()
		ok=1
		for L in "${lens[@]}"; do
			p=$((RANDOM % (size - L + 1)))
			for ((i = p; i < p + L; i++)); do
				[ "${s:i:1}" = "." ] || { ok=0; break; }
			done
			if [ "$ok" = 1 ]; then # зазор ≥ 1 клетка до уже расставленных
				for i in "$((p - 1))" "$((p + L))"; do
					if [ "$i" -ge 0 ] && [ "$i" -lt "$size" ] && [ "${s:i:1}" != "." ]; then ok=0; break; fi
				done
			fi
			[ "$ok" = 1 ] || break
			for ((i = p; i < p + L; i++)); do s=${s:0:i}'*'${s:i+1}; done
			tokens+=("$L:$p")
		done
		[ "$ok" = 1 ] && break
	done
	printf '%s' "${tokens[*]}"
}

case ${1:-help} in
hello)
	shift
	body=$(jq -nc --arg t "$PLAYER_TOKEN" '{userToken: $t}')
	if [ "${1:-}" = "--bot" ]; then
		body=$(jq -nc --arg t "$PLAYER_TOKEN" '{userToken: $t, bot: true}')
	fi
	resp=$(api /hello "$body")
	gt=$(printf '%s' "$resp" | jq -r '.gameToken // empty')
	[ -n "$gt" ] || die "сервер не вернул gameToken"
	printf '%s\n' "$gt" >.game
	emit "$resp"
	;;
status)
	resp=$(api /state "$(req)")
	emit "$resp"
	;;
ping)
	curl -sS "$SERVER/ping"
	echo
	;;
placement)
	shift
	[ $# -ge 1 ] || die "placement: нужны токены длина:позиция или auto"
	if [ "$1" = auto ]; then
		st=$(api /state "$(req)")
		size=$(printf '%s' "$st" | jq -r '.fieldSize // empty')
		[ -n "$size" ] || die "сервер не в фазе расстановки (см. status)"
		ships=$(printf '%s' "$st" | jq -r '.ships | join(",")')
		p=$(auto_placement "$size" "$ships")
	else
		p=$(printf '%s' "$*")
	fi
	echo "расстановка: [$p]" >&2
	resp=$(api /placement "$(jq -nc --arg t "$PLAYER_TOKEN" --arg g "$(game_token)" --arg p "$p" '{userToken: $t, gameToken: $g, placement: $p}')")
	emit "$resp"
	;;
shot)
	shift
	[ $# -eq 1 ] || die "shot: нужно ровно одно число"
	[[ ${1:-} =~ ^[0-9]+$ ]] || die "shot: позиция — целое число 0..fieldSize-1"
	resp=$(api /shoot "$(jq -nc --arg t "$PLAYER_TOKEN" --arg g "$(game_token)" --argjson p "$1" '{userToken: $t, gameToken: $g, position: $p}')")
	emit "$resp"
	;;
help | *)
	usage
	[ "${1:-help}" = help ] || die "неизвестная команда: $1"
	;;
esac
