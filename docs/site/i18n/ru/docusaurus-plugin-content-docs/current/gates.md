---
id: gates
slug: /gates
title: Подключить проверку
description: Готовые конфигурации GateProof для go vet, go test, golangci-lint, Gitleaks, SARIF и своего формата вывода. Узнайте, как убедиться, что проверка нашла дефект.
---

Выберите пример для своего инструмента. В каждом примере **одна проверка
и один сценарий**. Начните с [go vet](#vet), затем попробуйте
[go test](#test). Вы увидите, почему тесты проходят даже с дефектом,
который обнаруживает другая проверка.

> **Команды выполняются напрямую** с правами вашей учётной записи.
> Изучите их заранее. Используйте доверенный хост без учётных данных
> и доступа к рабочей инфраструктуре. В Web проект и команду должен
> разрешить администратор сервера.

## Как проверить пример {#try}

1. Возьмите учебный модуль `hello` из [быстрого старта](./quick-start.md).
   Оставьте исходные `hello.go` и `go.mod`. Понадобятся Go 1.26 и выбранный
   инструмент в `PATH`. Мы проверили примеры с golangci-lint 2.16.0
   и Gitleaks 8.30.1.
2. В этом каталоге замените содержимое `.gateproof.yaml` **одним**
   примером целиком. Сохраните свои правки отдельно. Для Web следуйте
   [инструкции по настройке](./configuration.md) на разрешённом репозитории.
3. Выполните `gateproof validate`, затем `gateproof scan`. В терминале
   из быстрого старта вместо `gateproof` укажите `"$lab/gateproof"`.
   Опустите параметры профиля и фильтры, чтобы сохранить выбор из файла.
4. В разделе **Baseline** проверьте, что код выхода равен `0` и находок
   нет. Затем найдите строку сценария. Команды выполняются из корня
   проекта, на каждый запуск отведено пять минут. Код `1` задан как
   блокирующий. Прежде чем считать дефект обнаруженным, сверьте
   подтверждение в разделе **Evidence**.

Чтобы запускать vet для разных сервисов, используйте [общую проверку](./configuration.md#common).
Для `service1` значение `scope: cmd` в `target_gates` задаёт каталог
`service1/cmd`. В корневом списке `gates` это каталог `cmd`. Аргументы
команды сохраняются.

## go vet {#vet}

Выберите `text` для сообщений вида `file:line:column: message` в потоке
ошибок. Рекурсивная проверка охватит пакет, который добавит GateProof.

```yaml example=gate-vet
version: 1
selection:
  profile: custom
  include: {ids: [QLT-001]}
gates:
  - name: vet
    executable: go
    args: [vet, ./...]
    adapter: text
    findings: stderr
    timeout: 5m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
```

Ожидайте `QLT-001 BLOCKED`. Найдите `unreachable.go:9` и
`unreachable code`. При `MISSED` проверьте путь к пакетам и убедитесь,
что `findings` указывает на поток с диагностикой.

## go test {#test}

Адаптер `go-test` читает поток событий JSON от `go test -json`.
При сбое теста из него можно получить имя теста и место ошибки в коде.

```yaml example=gate-test
version: 1
selection:
  profile: custom
  include: {ids: [QLT-001]}
gates:
  - name: test
    executable: go
    args: [test, -json, ./...]
    adapter: go-test
    findings: stdout
    timeout: 5m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
```

На учебном модуле вы увидите `QLT-001 MISSED`. Команда вернёт `0` даже
при наличии недостижимого кода. Добавленный код не покрыт тестами.
Для такого дефекта сохраните [проверку vet](#vet). Если убрать `-json`,
файл пройдёт валидацию, но при разборе вывода возникнет ошибка.

## golangci-lint {#lint}

Направьте JSON из golangci-lint v2 в стандартный вывод. Чтобы воспроизвести
проверки по умолчанию, пример игнорирует настройки линтеров в проекте.

```yaml example=gate-lint
version: 1
selection:
  profile: custom
  include: {ids: [QLT-001]}
gates:
  - name: lint
    executable: golangci-lint
    args: [run, --no-config, --output.json.path, stdout,
           --output.text.path, none]
    adapter: golangci-lint
    findings: stdout
    timeout: 5m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
```

Ожидайте `QLT-001 BLOCKED` с сообщением `unreachable code` на строке 9.
Если нужен `gosec`, проверьте настройки golangci-lint в проекте,
включите в них этот линтер и уберите `--no-config`. Сохраните тот же
адаптер и вывод в JSON.

## Gitleaks {#leaks}

Проверьте файлы рабочей копии без истории Git. Сценарий добавляет
синтетический токен. Никогда не используйте для проверки настоящий секрет.

```yaml example=gate-leaks
version: 1
selection:
  profile: custom
  include: {ids: [SECRET-001]}
gates:
  - name: leaks
    executable: gitleaks
    args: [detect, --no-git, --source, ., --redact,
           --report-format, json,
           --report-path, leaks.json]
    adapter: gitleaks
    findings: {file: leaks.json}
    timeout: 5m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
```

Ожидайте `SECRET-001 BLOCKED` и правило `github-pat` в `defect.go:4`.
Адаптер читает JSON-отчёт и исключает значение секрета из находок.
Ограничьте доступ к исходному выводу инструмента.

## SARIF {#sarif}

Выберите `sarif` для инструмента с выводом в SARIF 2.1.0. В этом примере
golangci-lint пишет отчёт в файл. Инструмент должен создать новый обычный
файл по заданному пути в рабочем каталоге проверки.

```yaml example=gate-sarif
version: 1
selection:
  profile: custom
  include: {ids: [QLT-001]}
gates:
  - name: sarif
    executable: golangci-lint
    args: [run, --no-config, --output.sarif.path,
           findings.sarif, --show-stats=false,
           --output.text.path, none]
    adapter: sarif
    findings: {file: findings.sarif}
    timeout: 5m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
```

Ожидайте `QLT-001 BLOCKED` в `unreachable.go:9`. При ошибке чтения
сравните оба имени файла. При ошибке разбора проверьте версию SARIF,
имя драйвера и массив результатов. Для каждого активного результата нужны
правило, сообщение и одно место в локальном файле с положительным номером
строки. GateProof не загружает данные по внешним ссылкам.

## Свой формат вывода {#pattern}

Используйте `pattern`, если команда выводит по одному сообщению на строку.
Начните со знакомого вывода `go vet`, затем подставьте свою проверенную
команду. Передавайте каждый аргумент отдельно. GateProof не добавляет
командную оболочку.

```yaml example=gate-pattern
version: 1
selection:
  profile: custom
  include: {ids: [QLT-001]}
gates:
  - name: pattern
    executable: go
    args: [vet, ./...]
    adapter: pattern
    pattern: '^(?P<file>.+):(?P<line>[0-9]+):[0-9]+: (?P<message>.+)$'
    findings: stderr
    timeout: 5m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
```

Ожидайте `QLT-001 BLOCKED` в `unreachable.go:9`. Подберите регулярное
выражение Go под формат вывода. Сохраните именованные группы `file`
и `message`. Можно также указать `line` для номера строки из цифр
и `rule` для названия правила. Строки без совпадений игнорируются.
Без выражения файл может пройти `validate`, а проверка исходного
проекта завершится с ошибкой `cannot parse gate output`.

## Если результат отличается {#retry}

При сбое на исходном проекте запустите проверенную команду **на отдельной
временной копии** модуля. Сверьте версию, рабочий каталог и вывод.
Перед повторной оценкой убедитесь, что в рабочем каталоге проверки
нет готового `leaks.json` или `findings.sarif`. Если файл уже есть,
сохраните его вне проекта или выберите новое имя в аргументах команды
и в `findings`. GateProof принимает только новый отчёт.

Сбой инструмента, посторонняя находка или отсутствие отчёта
не подтверждают обнаружение дефекта.

[Поля конфигурации](./configuration.md) · [Оценки и отчёты](./index.md)
