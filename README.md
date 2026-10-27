# lab01 — воспроизводимое окружение Go в ОС Альт

## 1. Назначение программы
`cmd/standcheck` — учебная утилита, которая печатает строку готовности
платформы сборки и версию Go toolchain, использованную при сборке.

## 2. Требования к стенду
- ОС: Альт Рабочая станция 11.x, ветка репозиториев: p11
- Архитектура: x86_64, 64 бита
- Go: см. `toolchain.txt` (нужен Go >= 1.21)
- Пакеты: golang, git-core, gcc, glibc-devel

## 3. Установка пакетов
    apt-get update
    apt-get install golang git-core gcc glibc-devel

## 4. Проверка
    bash scripts/check.sh

## 5. Ожидаемый вывод `bin/standcheck`
    standcheck: ready (linux/amd64)
    toolchain: go<версия>

## 6. `toolchain.txt` и условие повторения
`toolchain.txt` — фактическая версия toolchain, которой собран бинарник.
Повторение сборки требует той же версии toolchain и того же рецепта.
