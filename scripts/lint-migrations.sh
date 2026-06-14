#!/usr/bin/env bash
# scripts/lint-migrations.sh — Migration Linter.
#
# Использование:
#   scripts/lint-migrations.sh [base-ref]
#
#   base-ref   — ветка для сравнения, по умолчанию origin/dev.
#
# Что делает:
#   Для каждого домена в migrations/ ищет два класса проблем относительно base-ref:
#
#   1) Локальная миграция «в середину истории» — добавленный в текущей ветке
#      файл с timestamp <= максимального существующего timestamp в том же домене
#      на base-ref. Это out-of-order: на base уже смерджена более поздняя
#      миграция, и при накатывании goose по умолчанию ОТКАЗЫВАЕТСЯ стартовать
#      (`found N missing migrations before current version`). Это ОШИБКА —
#      блокирует push. Чинится переномерацией файла в конец истории домена
#      (timestamp > base_max).
#
#   2) base-ref ушёл вперёд — на base-ref есть миграции с timestamp меньше
#      текущего локального максимума, которых нет в HEAD. Они применятся ДО
#      твоих новых миграций, что может сломать ожидания. Это ВНИМАНИЕ —
#      рекомендация сделать `git merge base-ref` перед созданием новых миграций.
#
# Коды выхода:
#   0 — ошибок нет (предупреждения допустимы).
#   1 — найдена хотя бы одна проблема класса (1) ИЛИ техническая ошибка
#       (base-ref недоступен и т.п.). Push блокируется pre-push хуком.
#
# Аварийный обход класса (1) (например, миграция гарантированно идемпотентна и
# переномерация невозможна): ALLOW_MIGRATION_OUT_OF_ORDER=1. Использовать
# осознанно — out-of-order сломает чистый старт goose у тех, кто ещё не
# применял эту миграцию.

set -euo pipefail

BASE_REF="${1:-origin/dev}"
REPO_ROOT="$(git rev-parse --show-toplevel)"
MIGRATIONS_DIR="$REPO_ROOT/migrations"

cd "$REPO_ROOT"

MIGRATION_RX='^[0-9]{14}_.+\.(sql|go)$'

echo "Migration Linter — проверка против $BASE_REF"

if ! git rev-parse --verify "$BASE_REF" >/dev/null 2>&1; then
  echo "  Пропущено: ref '$BASE_REF' не найден локально."
  echo "  Запусти 'git fetch origin ${BASE_REF#origin/}' для актуальной проверки."
  exit 0
fi

if [[ ! -d "$MIGRATIONS_DIR" ]]; then
  echo "Итог: миграционная директория $MIGRATIONS_DIR не найдена, нечего проверять."
  exit 0
fi

# Список доменов: объединение HEAD и base-ref, чтобы не пропустить домены,
# которые есть на base-ref, но отсутствуют в локальном checkout (и наоборот).
# Читаем из git tree (не из файловой системы) для обоих refs.
_raw_domains=$(
  { git ls-tree --name-only HEAD -- "migrations/" 2>/dev/null; \
    git ls-tree --name-only "$BASE_REF" -- "migrations/" 2>/dev/null; } \
  | sed 's|migrations/||' | sort -u
)
domains=()
while IFS= read -r d; do
  [[ -n "$d" ]] && domains+=("$d")
done <<< "$_raw_domains"

if (( ${#domains[@]} == 0 )); then
  echo "Итог: миграционных доменов не найдено."
  exit 0
fi

warnings=0
errors=0
ALLOW_OUT_OF_ORDER="${ALLOW_MIGRATION_OUT_OF_ORDER:-0}"

# domain_files REF DOMAIN — печатает basename'ы файлов миграций для домена на ref-е.
domain_files() {
  local ref="$1" domain="$2"
  git ls-tree -r --name-only "$ref" -- "migrations/$domain/" 2>/dev/null \
    | while IFS= read -r path; do
        [[ -z "$path" ]] && continue
        local b="${path##*/}"
        [[ "$b" =~ $MIGRATION_RX ]] && echo "$b"
      done
}

# local_files DOMAIN — basename'ы файлов миграций для домена в HEAD (git tree).
# Читаем из git HEAD, а не из файловой системы: это то, что реально пушится.
local_files() {
  local domain="$1"
  git ls-tree -r --name-only HEAD -- "migrations/$domain/" 2>/dev/null \
    | while IFS= read -r path; do
        [[ -z "$path" ]] && continue
        local b="${path##*/}"
        [[ "$b" =~ $MIGRATION_RX ]] && echo "$b"
      done
}

extract_ts() {
  echo "${1%%_*}"
}

max_ts() {
  local max=0 b ts
  while IFS= read -r b; do
    [[ -z "$b" ]] && continue
    ts=$(extract_ts "$b")
    (( ts > max )) && max=$ts
  done
  echo "$max"
}

for domain in "${domains[@]}"; do
  echo "  Проверяю $domain/"

  # Снимки списков базовая ветка / HEAD.
  base_list_file="$(mktemp)"
  head_list_file="$(mktemp)"
  domain_files "$BASE_REF" "$domain" | sort -u > "$base_list_file"
  local_files "$domain"             | sort -u > "$head_list_file"

  base_max=$(max_ts < "$base_list_file")
  head_max=$(max_ts < "$head_list_file")

  # Класс (1): локально появились файлы с ts <= base_max — out-of-order, ОШИБКА.
  if (( base_max > 0 )); then
    while IFS= read -r b; do
      [[ -z "$b" ]] && continue
      # Файл присутствует в HEAD, но НЕ в base — он добавлен в текущей ветке.
      if ! grep -qxF "$b" "$base_list_file"; then
        ts=$(extract_ts "$b")
        if (( ts <= base_max )); then
          if [[ "$ALLOW_OUT_OF_ORDER" == "1" ]]; then
            echo "  ВНИМАНИЕ [$domain]: $b"
            echo "            вставляется в середину истории (ts=$ts <= max=$base_max),"
            echo "            но ALLOW_MIGRATION_OUT_OF_ORDER=1 — пропущено как предупреждение."
            echo "            Миграция ОБЯЗАНА быть идемпотентной (IF NOT EXISTS / ON CONFLICT)."
            warnings=$((warnings + 1))
          else
            echo "  ОШИБКА [$domain]: $b"
            echo "          вставляется в середину истории (ts=$ts <= max=$base_max на $BASE_REF)."
            echo "          goose откажется стартовать с out-of-order миграцией."
            echo "          Почини: переномеруй файл в конец истории домена (ts > $base_max)."
            echo "          Аварийный обход (только для гарантированно идемпотентных):"
            echo "          ALLOW_MIGRATION_OUT_OF_ORDER=1 git push ..."
            errors=$((errors + 1))
          fi
        fi
      fi
    done < "$head_list_file"
  fi

  # Класс (2): на base-ref есть файлы с ts < head_max, которых нет локально.
  if (( head_max > 0 )); then
    missing_lines=""
    missing_count=0
    while IFS= read -r b; do
      [[ -z "$b" ]] && continue
      if ! grep -qxF "$b" "$head_list_file"; then
        ts=$(extract_ts "$b")
        if (( ts < head_max )); then
          missing_lines+=$'\n'"              - $b (ts=$ts)"
          missing_count=$((missing_count + 1))
        fi
      fi
    done < "$base_list_file"

    if (( missing_count > 0 )); then
      echo "  ВНИМАНИЕ [$domain]: на $BASE_REF есть миграции с timestamp < $head_max,"
      echo "            которых нет локально. Они применятся ДО твоих новых миграций."
      echo "            Рекомендация: git merge $BASE_REF перед созданием новых миграций."
      echo "            Отсутствующие файлы:${missing_lines}"
      warnings=$((warnings + 1))
    fi
  fi

  rm -f "$base_list_file" "$head_list_file"
done

echo "Итог: $errors ошибок, $warnings предупреждений."
if (( errors > 0 )); then
  echo "Push заблокирован: устрани ОШИБКИ выше (out-of-order миграции)."
  exit 1
fi

exit 0
