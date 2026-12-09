# Запуск: just run  (список: just --list)
set shell := ["bash", "-uc"]

default:
    @just --list

run:
    CGO_ENABLED=0 go run ./sandbox

# Без ограничения отрисовки (для сравнения/профиля)
run-uncapped:
    JADE_TARGET_FPS=-1 CGO_ENABLED=0 go run ./sandbox

# Через XWayland: XGrabPointer часто надёжнее wayland pointer constraints
run-x11:
    env -u WAYLAND_DISPLAY CGO_ENABLED=0 go run ./sandbox

# Мягкий софтверный бэкенд (без GPU)
run-software:
    CGO_ENABLED=0 GOGPU_GRAPHICS_API=software go run ./sandbox

# Диагностика захвата: ждём lock_pointer и locked() в логе
run-debug:
    GOGPU_LOG=debug WAYLAND_DEBUG=1 JADE_FPS_LOG=1 CGO_ENABLED=0 go run ./sandbox 2>&1 | grep -Ei 'lock_pointer|pointer constraint|locked|relative|SetCursorMode|requires surface|fps='

# Лог FPS раз в секунду
run-fps:
    JADE_FPS_LOG=1 CGO_ENABLED=0 go run ./sandbox

build:
    CGO_ENABLED=0 go build ./...

check: build
    CGO_ENABLED=0 go vet ./...

fmt:
    gofmt -w engine sandbox

tidy:
    go mod tidy
