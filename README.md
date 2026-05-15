# dns-control

`dns-control` – клиент-серверное приложение на Go для управления DNS-серверами удаленной машины через файл `/etc/resolv.conf`.

Я реализовала REST-сервер `dns-server` и CLI-клиент `dnsctl`. Приложение умеет получать список DNS-серверов, добавлять новый DNS-сервер и удалять существующий DNS-сервер.

## Сборка

Сборка из корня проекта:

```bash
go build -o bin/dns-server ./cmd/server
go build -o bin/dnsctl ./cmd/client
```

После сборки в директории `bin` появятся два бинарных файла:

- `dns-server` — серверное приложение;
- `dnsctl` — CLI-клиент.

## Запуск сервера

Запуск с явным указанием адреса и пути к `resolv.conf`:

```bash
./bin/dns-server --addr :8080 --resolv-path /etc/resolv.conf
```

Для безопасной локальной проверки можно использовать временный файл:

```bash
printf '# test resolv\n' > /tmp/resolv.conf
./bin/dns-server --addr :8080 --resolv-path /tmp/resolv.conf
```

Также я добавила поддержку переменных окружения:

```bash
DNS_SERVER_ADDR=:8080 RESOLV_CONF_PATH=/etc/resolv.conf ./bin/dns-server
```

## Использование CLI

Общий формат команды:

```bash
dnsctl --server http://localhost:8080 <command>
```

Получить список DNS-серверов:

```bash
./bin/dnsctl --server http://localhost:8080 list
```

Добавить DNS-сервер:

```bash
./bin/dnsctl --server http://localhost:8080 add 8.8.8.8
```

Удалить DNS-сервер:

```bash
./bin/dnsctl --server http://localhost:8080 remove 8.8.8.8
```

Открыть справку:

```bash
./bin/dnsctl --help
```

## Тесты

Запуск всех тестов:

```bash
go test ./...
```
