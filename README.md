# jade

Прототип игрового движка на чистом Go (zero CGO) и демо-сцена.

```
engine/   — прототип движка (без ECS)
sandbox/  — пример: окно, FPS-камера, физика, WASD, space, кубы
```

## Стек

| Подсистема | Библиотека | Статус в прототипе |
|---|---|---|
| Window & Input | `gogpu/gogpu` | окно, цикл, клавиатура, мышь, pointer lock |
| Graphics API | `gogpu/wgpu` | через `g3d`, pure-Go бэкенд |
| Shader compiler | `gogpu/naga` | транзитивно через `wgpu/g3d` |
| 3D Renderer | `gogpu/g3d` | сцена, камера, меши, свет, рендер |
| Physics | `gataengine/box3d-go` | пол, динамические кубы, коллайдер игрока |
| ECS | — | **намеренно нет**: обычные структуры и срезы |
| Audio | `gogpu/audio` | точка интеграции, в демо не используется |
| UI | `gogpu/ui` | точка интеграции; HUD демо рисуется через `gogpu/gg` |
| Gamepad | `gogpu/gamepad` | точка интеграции, в демо не используется |
| Math | `go-gl/mathgl` | `mgl32` для векторов камеры/движения |
| Networking | Go stdlib | точка интеграции |
| Multithreading | Go runtime | воркеры `box3d`, потоки ввода/рендера `gogpu` |
| Profiling | `pprof`, `runtime/trace` | точка интеграции |

## Запуск

```bash
just run          # или: CGO_ENABLED=0 go run ./sandbox
just --list       # все рецепты (software, X11, uncapped, debug)
```

Бэкенд можно выбрать через окружение:

```bash
CGO_ENABLED=0 GOGPU_GRAPHICS_API=software go run ./sandbox
CGO_ENABLED=0 GOGPU_GRAPHICS_API=vulkan  go run ./sandbox
```

Управление: `WASD` — движение, мышь — обзор (клик по окну захватывает курсор),
`Space` — прыжок, `Esc` — выход.

## Управление без ECS

`engine` хранит игровые объекты как обычный срез `*engine.Body`: у каждого есть
указатель на узел сцены `g3d` и идентификатор тела `box3d`. Синхронизация
трансформов — явный цикл в `Physics.Sync`. Никаких компонентов, архетипов и
систем-querieв.

## Roadmap (целевая архитектура)

Текущий прототип — минимальный слой поверх готовых библиотек. Целевой движок:

- **WebGPU-first**: `wgpu` как единственный графический API, WGSL как основной язык шейдеров; `naga` для компиляции.
- **Свой слой GPU-ресурсов** поверх WebGPU: device/queue/surface, adaptive resize, device-lost recovery, frames in flight; явное время жизни VRAM, пулы, ring buffer для dynamic upload, suballocation, dirty-range uploads, deferred destruction.
- **Render graph**: pass-декларации reads/writes/creates, автоматические порядок и время жизни временных ресурсов; свои pass'ы без патчинга движка.
- **Рендер**: Forward PBR → Forward+/clustered → GPU-driven culling/LOD/indirect; HDR, shadow mapping, IBL, instancing; deferred не планируется.
- **Shader system**: модули и импорты WGSL, reflection, pipeline cache и варианты, hot reload, валидация binding'ов, генерация Go-структур из layout с правильным alignment.
- **Scene без ECS**: типизированные generational handles + плотные SoA-хранилища (`Transforms`, `Bounds`, `Geometry`, `Materials`, `Flags`), dirty flags, иерархия, spatial queries/BVH, layers, инстансинг, сериализация. ECS остаётся опциональным.
- **Свой math** (`Vec2/3/4`, `Mat4`, `Quat`, SIMD где оправдано) вместо внешнего `mathgl`.
- **Job system** поверх Go runtime: батчи крупных задач вместо горутины на объект; fixed timestep, variable update, интерполяция, render snapshot, double/triple buffering, frame pacing.
- **Подсистемы**: assets (glTF/GLB, KTX2, async, refcount), animation, audio 3D, input с action mapping и геймпадом, GPU-частицы, UI/HUD, netcode (snapshots/prediction/interpolation), navigation, debug gizmos.
- **Headless-режим** для игровых серверов.
- **Профилирование как часть ядра**: CPU frame, GPU timestamp queries, разбивка по pass'ам, draw calls/triangles, heap/allocations, экспорт trace в Perfetto / Chrome Trace Event JSON, запись по кнопке.

Приоритеты возможностей рендера: P0 — Forward PBR, HDR, frustum culling, instancing, lights, shadows, IBL; P1 — skinning, Forward+, GPU culling/indirect, LOD, GPU particles, bloom/tonemapping; P2 — occlusion/Hi-Z, TAA/SSAO/SSR, volume fog; P3 — ray tracing.

`g3d` используется только как стартовый рендерер: он уже поддерживает внешний GPU device и запись в переданный `CommandEncoder`, что позволяет постепенно заменить его собственным рендером без смены остальных подсистем.
