# dns-control

Это клиент-серверное приложение на Golang для управления DNS-серверами удаленной машины через `/etc/resolv.conf`.

Я реализовала сервер с REST API и CLI-клиент `dnsctl`, который умеет получать список DNS-серверов, добавлять DNS-сервер и удалять DNS-сервер.

## Как собрать

```bash
go build -o bin/dns-server ./cmd/server
go build -o bin/dnsctl ./cmd/client
```

## Как запустить сервер

```bash
./bin/dns-server --addr :8080 --resolv-path /etc/resolv.conf
```

Также я поддержала переменные окружения:

```bash
DNS_SERVER_ADDR=:8080 RESOLV_CONF_PATH=/etc/resolv.conf ./bin/dns-server
```

## Как использовать CLI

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

## Как запустить тесты

```bash
go test ./...
```
