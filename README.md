# Лабораторная работа №7

[![CI](https://github.com/tsukuri1/devops-lab7/actions/workflows/ci.yml/badge.svg)](https://github.com/tsukuri1/devops-lab7/actions/workflows/ci.yml)
[![Release](https://github.com/tsukuri1/devops-lab7/actions/workflows/release.yml/badge.svg)](https://github.com/tsukuri1/devops-lab7/actions/workflows/release.yml)
Вариант 3. CI/CD для Go-сервиса «Студенты».

- `ci.yml` проверяет проект на Go 1.21 и 1.22, запускает линтер и сохраняет профили покрытия.
- `docker.yml` собирает Docker-образ после успешного CI. Публикация включается при наличии секретов `DOCKERHUB_USERNAME` и `DOCKERHUB_TOKEN`.
- `release.yml` реагирует на Git-теги формата `v*` и публикует бинарники для Linux amd64, macOS arm64 и Windows amd64.

Перед созданием тега проверьте, что main защищена обязательными проверками Build and Test для обеих версий Go и Lint.

```sh
cd student-service
go test -race ./...
go run ./cmd
```
