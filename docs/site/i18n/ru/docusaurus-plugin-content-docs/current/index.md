---
id: index
slug: /
title: Оценки и отчёты
description: Как запустить оценку проекта на Go или открыть сохранённый JSON-отчёт GateProof через CLI или Web.
---

GateProof вносит известные дефекты в копию проекта на Go и показывает,
какие из них ваши проверки находят, а какие пропускают.

[Быстрый старт](./quick-start.md) — запустите оценку локально и узнайте,
как одна правка поможет `go vet` найти дефект.

Ссылки для CLI и Web ниже ведут в README на английском языке в ветке `main`.

## Запустить оценку {#assess}

> **Перед запуском** проверьте проект и команды. Команды выполняются напрямую
> на хосте с правами учётной записи, от которой запущен GateProof. Запускайте
> оценку на доверенном хосте без доступа к конфиденциальным данным и
> рабочей инфраструктуре.

- **CLI** — [Соберите GateProof](https://github.com/unstablehumans/gateproof/blob/main/README.md#build-and-inspect) и [запустите оценку из корня проекта](https://github.com/unstablehumans/gateproof/blob/main/README.md#run-from-the-project-root).
- **Web** — [Запустите оценку разрешённого Git-репозитория](https://github.com/unstablehumans/gateproof/blob/main/README.md#trusted-web-assessment) на доверенном сервере GateProof.

## Открыть сохранённый отчёт {#report}

Откройте JSON-файл GateProof, чтобы посмотреть результаты без повторного запуска оценки.

- **CLI** — [Откройте отчёт командой `gateproof report`](https://github.com/unstablehumans/gateproof/blob/main/README.md#run-from-the-project-root). Пропустите команды `scan` в этом разделе.
- **Web** — На главной странице выберите [Открыть JSON-отчёт](https://github.com/unstablehumans/gateproof/blob/main/README.md#open-a-saved-json-report-in-web). Браузер читает файл локально и не отправляет его на сервер.
