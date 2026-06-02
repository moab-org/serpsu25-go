# serpsu25-go — дизайн Go-клиента публичного API Serp.Su (V2)

Дата: 2026-06-02
Статус: утверждён (design-уровень), детальный инвентарь эндпоинтов — в плане реализации.

## 1. Цель и охват

Идиоматичная Go-библиотека для взаимодействия со **публичным API Serp.Su V2** — управление проектами мониторинга позиций и получение отчётов. Предназначена для использования сторонними разработчиками в их коде.

**Охват:** все **16 публичных областей** V2 (~73 эндпоинта):
Projects, Meta (шапка отчёта), Phrases, PhrasesImport, Frequency, Report, Charts, Snapshots, Export, Sessions, Folders, Members, Transfer, ShareLinks, Regions, Users.

**Ключевой constraint:** у потребителя — **ноль внешних зависимостей**. Только стандартная библиотека Go (`net/http`, `encoding/json`, `context`, `mime/multipart`, `io`, `net/url`, `time`, `fmt`, `errors`). `go.mod` без блока `require`.

## 2. Не входит (отдельные ветки)

- **Интеграционные тесты со сверкой БД.** Делаются позже, отдельно; в пакет библиотеки **не входят**. Клиент проектируется тестопригодным (подменяемые base URL и `http.Client`), чтобы их потом было легко прогнать. Сверку с локальным Postgres выполняет автор вручную.
- Кодогенерация из OpenAPI — не используем (ручной идиоматичный код ради эргономики и нулевых зависимостей).

## 3. Модуль и раскладка

- Модуль: `github.com/moab-org/serpsu25-go`, пакет `serpsu25`.
- На диске: `c:\ACTUAL_PROJECTS\Go\serpsu25-go`.
- Версия: **Go 1.26** (актуальная на 2026-06-02 — go1.26.3).
- Раскладка — один файл на сервис плюс ядро:

```
serpsu25-go/
  go.mod                # module github.com/moab-org/serpsu25-go; go 1.26; без require
  client.go            # Client, NewClient, Option, внутренний do/request, заголовки
  errors.go            # APIError, парсинг GlobalErrorModel
  enums.go             # типизированные enum-константы
  models.go            # общие типы: PagedResult[T], FileURLResponse, общие сущности
  projects.go          # ProjectsService + его модели
  meta.go              # MetaService
  phrases.go           # PhrasesService
  import.go            # PhrasesImportService
  frequency.go         # FrequencyService
  report.go            # ReportService
  charts.go            # ChartsService
  snapshots.go         # SnapshotsService
  export.go            # ExportService
  sessions.go          # SessionsService
  folders.go           # FoldersService
  members.go           # MembersService
  transfer.go          # TransferService
  sharelinks.go        # ShareLinksService
  regions.go           # RegionsService
  users.go             # UsersService
  doc.go               # пакетная документация (godoc)
  README.md            # установка + примеры
  example_test.go      # компилируемые примеры использования (stdlib testing)
```

Каждый сервис-файл со-локирует свои request/response-структуры. Общие модели — в `models.go`.

## 4. Публичный API (эргономика)

```go
client := serpsu25.NewClient("API-КЛЮЧ")
// опции: WithBaseURL, WithHTTPClient, WithPublicMode, WithUserAgent

projects, err := client.Projects.List(ctx, &serpsu25.ProjectListFilter{PageNo: 1, PageSize: 20})
folder, err   := client.Folders.Create(ctx, serpsu25.CreateFolderRequest{Name: "SEO"})

var apiErr *serpsu25.APIError
if errors.As(err, &apiErr) {
    // apiErr.StatusCode, apiErr.Message, apiErr.TracingID, apiErr.InvalidData
}
```

- `Client` агрегирует 16 сервисов как поля (`client.Projects`, `client.Folders`, …).
- Сигнатура метода: `func (s *XxxService) Method(ctx context.Context, ...) (*Result, error)`. Первый аргумент — всегда `context.Context`.
- Списки → `*PagedResult[T]`.

## 5. Соглашения

- **Аутентификация:** заголовок `X-ClientId: <api-key>` на каждом запросе. Опция `WithPublicMode()` добавляет `X-Public-Mode: true` для анонимных read-методов отчёта (см. публичный режим в референсе).
- **Базовый URL:** дефолт — прод-хост (по умолчанию `https://serp.su`); все пути добавляются под `/api/v2`. Переопределяется `WithBaseURL` (напр. локальный стенд).
- **Ошибки:** не-2xx → `*APIError{StatusCode int, Message string, TracingID string, InvalidData json.RawMessage}` из `GlobalErrorModel`. Реализует `error`. Сетевые/парсинг-ошибки возвращаются как есть (обёрнутые).
- **Пагинация:** `PagedResult[T]{ Items []T; TotalCount int; PageNo int; PageSize int }` (дженерик).
- **Enum-ы:** типизированные `int`-константы ровно по референсу: `JobStatus`, `SessionStatus`, `SearchSystem`, `Device`, `Top`, `SearchDomainType`, `Language`, `Syntax`, `ProjectPermission` (битовая маска), `ChartPointType`, `PhraseStatus`, `TransferStatus`, `QuickFilter`. В JSON сериализуются числом.
- **Идентификаторы:** проекты/фразы/папки — `string` (Guid); subCheckId — `int`.
- **Даты:** `time.Time`, ISO-8601 в query/JSON.
- **Файлы:** загрузки — `multipart/form-data`, метод принимает `io.Reader` + имя файла (только `.xlsx`); выгрузки — возвращают `FileURLResponse{ URL string }` (pre-signed, ~15 мин; тело файла не отдаётся).
- **Контекст/таймауты:** управляются вызывающим через `context.Context` и собственный `http.Client` (`WithHTTPClient`).
- **Без комментариев-шумов в коде**, godoc-комментарии — только на экспортируемых типах/методах (идиоматично для публичной библиотеки).

## 6. Внутреннее устройство ядра (`client.go`)

- `Client` хранит `baseURL`, `apiKey`, `httpClient`, `userAgent`, `publicMode` и указатели на сервисы.
- Внутренний `do(ctx, method, path string, query url.Values, body any, out any) error`:
  1. строит URL (`baseURL` + `/api/v2/` + `path` + query);
  2. маршалит `body` в JSON (или multipart для загрузок — отдельный путь);
  3. ставит заголовки (`X-ClientId`, опц. `X-Public-Mode`, `Content-Type`, `User-Agent`);
  4. выполняет запрос через `httpClient`;
  5. на не-2xx — читает тело, парсит `GlobalErrorModel` → `*APIError`;
  6. на 2xx с телом — анмаршалит в `out`; на 204 — `out` не трогает.
- Сервисы — тонкие обёртки: формируют путь/тело и зовут `c.do(...)`.

## 7. Тестопригодность (для будущей ветки тестов)

- `WithBaseURL` → нацелить на локальный стенд; `WithHTTPClient` → подменить транспорт.
- Будущие интеграционные тесты (отдельно, не в пакете): создать API-ключ → вызвать методы **parent→child** (Folders → Projects → Phrases → Import → Sessions → Report/Charts/Snapshots → Members/Transfer/ShareLinks) → автор сверяет появление/изменение/удаление записей в локальном Postgres.

## 8. Открытые детали для плана реализации

- Точный пер-эндпоинтный инвентарь (verb, путь, request/response-поля, уровень доступа, зависимости) — собирается в плане реализации вычиткой всех 16 контроллеров `SerpSu25/Controllers/api/V2/*.cs` и их DTO; служит чек-листом полного покрытия.
- Порядок реализации: ядро (`client.go`/`errors.go`/`enums.go`/`models.go`) → сервисы по областям в порядке зависимостей.
