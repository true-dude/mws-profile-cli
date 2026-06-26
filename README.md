# mws-profile-cli

Небольшая CLI для работы с профилями.

## Что умеет

CLI поддерживает:

- создание профиля;
- просмотр профиля по имени;
- вывод списка профилей;
- удаление профиля;
- вывод справки по командам.

Профили хранятся в текущей папке в YAML-файлах. Для профиля с именем `test` создаётся файл `test.yaml`.

Файл профиля содержит два строковых поля:

```yaml
user: "example"
project: "new-project"
```

## Требования

- Go 1.22+

## Сборка

```bash
go build -o mws .
```

## Варианты запуска

### 1. Без Docker

Собрать бинарник:

```bash
go build -o mws .
```

Запустить команду:

```bash
./mws profile list
```

### 2. С Docker

В проекте есть:

- [Dockerfile](Dockerfile) с multi-stage build;
- [docker-compose.yml](docker-compose.yml) для запуска CLI из текущей директории.

Собрать образ:

```bash
docker build -t mws-profile-cli .
```

Запустить CLI в контейнере:

```bash
docker run --rm -v "$PWD:/work" -w /work mws-profile-cli profile list
```

Запустить через Docker Compose:

```bash
docker compose run --rm mws profile create --name=test --user=example --project=new-project
docker compose run --rm mws profile get --name=test
docker compose run --rm mws profile list
```

Контейнер работает с файлами в примонтированной текущей директории, поэтому созданные профили появляются рядом с проектом.

## Запуск

### Создать профиль

```bash
./mws profile create --name=test --user=example --project=new-project
```

После выполнения команды в текущей папке появится файл `test.yaml`.

### Посмотреть профиль

```bash
./mws profile get --name=test
```

Пример вывода:

```text
name: test
user: example
project: new-project
```

### Вывести список профилей

```bash
./mws profile list
```

Пример вывода:

```text
test
```

### Удалить профиль

```bash
./mws profile delete --name=test
```

### Справка

```bash
./mws help
```

## Входные данные

Программа принимает команды и флаги командной строки:

- `profile create --name --user --project` — создаёт YAML-файл профиля;
- `profile get --name` — читает YAML-файл профиля;
- `profile list` — выводит имена всех профилей из текущей папки;
- `profile delete --name` — удаляет YAML-файл профиля;
- `help` — выводит справку.

## Результат работы

Результат работы зависит от команды:

- при создании профиля CLI создаёт файл `<name>.yaml`;
- при просмотре профиля CLI выводит `name`, `user` и `project`;
- при выводе списка CLI печатает имена найденных профилей;
- при удалении профиля CLI удаляет соответствующий YAML-файл.

## Допущения

- Имя профиля считается именем файла без расширения. Например, профиль `test` хранится в файле `test.yaml`.
- CLI работает только с файлами в текущей директории.
- Для безопасности имя профиля не может быть путём и не может содержать `..`.
- В проекте нет внешних зависимостей: YAML-файл записывается и читается в простом формате из двух строковых полей `user` и `project`.
