# Аудит 214 параметров MCP Toolkit

2 января 2027 года · [Исходный код bb06156](https://github.com/serezhenkov-lab/1c-toolkit/tree/bb061561dda7d0b6f507a0210679b4998769afd6) · [Предыдущая проверка выбора инструментов](toolkit-tool-descriptions-comparison-2027-01-02.md)

Аудит фиксирует состояние до изменений на `bb06156`. Первый этап включал 14 новых подсказок, исправление одной существующей, шесть правок описаний команд и пять числовых ограничений. После аудита первый этап реализован и проверен на [27 сценариях](toolkit-parameter-comparison-2027-01-02.md). Номера строк в ссылках ниже относятся к исходной версии.

[Риски и расхождения](#risks) · [Готовые формулировки](#texts) · [Размер каталога](#size) · [Все параметры](#all) · [Проверки](#tests)

## Охват

Проверил 68 определений. Аргументы есть у 56 команд. В них 214 пар «команда и параметр», 103 разных имени. В корневом `required` числятся 98 полей. Среди остальных 116 есть условно обязательные. Отдельный `description` есть у 5 полей. У 209 его нет, но часть правил уже находится в тексте команды, ограничениях схемы и вложенных определениях.

Состав совпадает с [аудитом команд](toolkit-tool-descriptions-audit-2027-01-02.md). Через тестовый клиент GoProxy получены 44 определения из `tools/list` для файлового канала с имитацией доступной формы, диагностики, отладки и профилирования. Добавлены 24 определения из реестра RDP до фильтрации прав, включая Dev. Это совокупный каталог. Отдельный сеанс видит только доступные ему команды.

Сравнивал имя, тип, обязательность, формат, пределы, значения по умолчанию, зависимость от соседних полей и фактическое использование. Вложенные структуры проверены в составе родительского параметра. Например, `registers[].resources` не образует 215-ю строку. Наличие проверки в 1С не означает, что клиент увидит её до вызова.

<a id="risks"></a>
## Что может привести к неверному вызову или выводу

| Приоритет | Поля | Что происходит | Предложение |
|---|---|---|---|
| 1 | [get_event_log.metadata_type](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L10081) | 1С отбрасывает неизвестные имена. Если не узнала ни одного, применяет остальные отборы без ограничения по метаданным. Агент может принять более широкую выборку за точную. | Указать полные имена и риск пропуска фильтра. Предупреждение в ответе при неизвестном имени рассмотреть отдельно от правки текста. |
| 1 | [inspect_form.element и dcs_source](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L28790) | Без instance_id запрос element возвращает перечень форм. Запрос dcs_source без ID или вместе с element даёт invalid_projection. | Две короткие подсказки у полей. Ужесточение element изменит поведение существующих клиентов. |
| 1 | [get_background_jobs](../1c/runtime/diagnostics.bsl#L441) | Схема требует только start и end. Обработчику нужен ещё хотя бы один из job_id, method, scheduled_id. Одного state недостаточно. | Назвать условие один раз в команде. Дать разные подсказки для двух UUID. Если проверять в схеме, использовать anyOf, поскольку комбинации допустимы. |
| 1 | [debug_measure_results.measurement_id](../go-proxy/profile_windows.go#L250) | [Общее описание](../go-proxy/debug_measure.go#L382) обещает отклонять ID другого замера. Обработчик умеет загрузить сохранённый профиль по ID. | Разделить текст для results и для stop, clear. Текущий текст оставить у двух последних. |
| 1 | [request_id в RDP](../go-proxy/internal/rdpops/ledger.go#L158) | Во всех 15 полях указан общий формат uuid. Для действий нужен канонический UUIDv7 в нижнем регистре с вариантом RFC. При регистрации проверяется и время выпуска. | Для 14 действий брать новый next_request_id из rdp_status, при проверке статуса использовать исходный. Для execute_code_operation действует другой контракт. |
| 1 | [rdp_type_test_digits.launch_id](../go-proxy/internal/rdpterminal/form_windows.go#L145) и [rdp_stop_process.launch_id](../go-proxy/rdp_control_windows.go#L175) | Оба выглядят как произвольные строки. Первое поле требует активный запуск ensure_toolkit, второе принимает запуск встроенного отчёта. | Указывать источник ID. У fill_test_field и select_test_item уже назван open_test_form. |
| 2 | [inspect_document](../1c/runtime/diagnostics.bsl#L164) | limit общий для групп движений. details имеет свой предел 20 и допускает один регистр. Код сверяет expected_version только при наличии. | Сохранить рекомендацию передавать версию. Не обещать неизменность движений. Указать оба предела. |
| 2 | [compare_objects](../1c/runtime/diagnostics.bsl#L621) | Схема принимает live без left и key без key. В 1С проверяются пары mode и left, mode и baseline, match и key, а также несовместимость table и register. | Условия уже перечислены один раз в команде. Не дублировать их у каждого поля. Добавить отрицательные примеры в регрессионные тесты. |
| 2 | [RDP, выбор базы](../go-proxy/internal/rdpproject/select_windows.go#L163) | Схема позволяет оставить все селекторы пустыми. Без проекта нужна registration. database имеет смысл внутри проекта. Вместе project и registration допустимы при совпадении базы. Для ensure_toolkit нужен канал DVC в аргументах или настройках. | Уточнить значения project, database и channel. Не вводить взаимоисключение project и registration. |
| 2 | [RDP, файлы](../go-proxy/internal/rdpfiles/store_windows.go#L235) | Схема допускает пути, разные расширения и слишком длинные имена. Ограничения Go заданы в байтах UTF-8. У поиска отдельные правила для [папки и подстроки](../go-proxy/internal/rdpfiles/work_windows.go#L94). | Кратко назвать вид имени. Не заменять байтовый предел одноимённым maxLength в символах. |
| 2 | [get_screenshot.highlight_rects](../native_components/ScreenCapture/src/component.cpp#L736) | Схема допускает 21 прямоугольник. В 1С и компоненте предел 20. | Указать maxItems один раз в определении массива. Правило непересечения оставить в команде. |

### Правила для схемы

Следующие пять ограничений отражают уже существующие пределы. Их публикация может перенести отказ на более раннюю стадию. Указанные изменения не включают новые значения по умолчанию.

| № | Где | Добавить | Что означает ноль |
|---:|---|---|---|
| 110 | `get_screenshot.$defs.HighlightRectsParam` | `maxItems: 20` | Пустой массив не добавляет выделений |
| 157 | `rdp_list_files.limit` | `maximum: 100` | 100 записей |
| 158 | `rdp_list_files.offset` | `maximum: 10000` | С первой записи |
| 171 | `rdp_read_file.limit` | `maximum: 16384` | До 16 КиБ |
| 172 | `rdp_read_file.offset` | `maximum: 8388608` | С начала файла |

У `rdp_read_file` смещение должно попасть на начало символа UTF-8 либо в конец файла. Порция может быть короче limit. Надёжный способ продолжить чтение обеих команд при `data.more=true` состоит в передаче `data.offset` из ответа. [Реализация чтения](../go-proxy/internal/rdpfiles/store_windows.go#L344)

### Где общей схемы недостаточно

- В RDP 23 параметра session. Для них достаточно одной инструкции в rdp_status. Выбирать sessions[].session той строки, где tools содержит нужную команду. При проверке статуса прежнего действия нужен его request_id и актуальный session. Для wait_ms зависимость от session уже выражена через dependentRequired.
- Для request_id можно централизованно проверять версию UUID в построителе схемы. Повторение подробного шаблона в каждом определении увеличит каталог и не проверит время выпуска. Сначала проверить на примерах, достаточно ли уже имеющейся инструкции rdp_status. У новых действий и запроса статуса разный источник ключа.
- Для найденных файлов передавать name и sha256 из одной записи. В имени источника возможны подпапки. Для target нужен отдельный файл без пути. Обычная передача поддерживает epf, erf, cfe, cf, cfu, xml, zip, dt, mxl, csv, xlsx. Поиск и обработка в receive ограничены xml, csv, zip. Имя файла для передачи занимает до 240 байт. Ограничения на символы и зарезервированные имена остаются в обработчике.
- У inspect_document в registers[].name указывают полное имя регистра накопления вида Остатки. В resources нужны числовые ресурсы, в dimensions имена измерений. unit_field должен быть измерением или реквизитом. Без него [код добавляет все измерения](../1c/runtime/diagnostics.bsl#L140). В details перечисляют поля движения. Строки деталей ограничены независимо от числа групп.
- В get_event_log, get_link_of_object и find_references_to_object схема object шире допустимой ссылки. [Go проверяет](../go-proxy/validation.go#L16) `_objectRef=true`, непустой `ТипОбъекта` и `УникальныйИдентификатор` в форме UUID с дефисами. Лучше брать ссылку целиком из execute_query. У обычной ссылки e1cib другой формат, в ref нужны 32 шестнадцатеричные цифры.
- В get_event_log значения application, levels и transaction_status уже перечислены в описании. При переносе в enum убрать соответствующие списки из текста только после проверки нормализации, включая пробелы. Аналогично для search_scope и sections. Сами списки дважды не публиковать.
- В get_metadata отсутствие extension_name и пустая строка дают разные результаты. Передача даже нулевого types_offset включает специальный режим. Не подставлять новые default автоматически. [Go применяет значения из схемы до нормализации](../go-proxy/catalog.go#L120).

### Различия маршрутов

[Host](../go-proxy/catalog.go#L63) ограничивает execute_code сервером. [DVC](../go-proxy/dvc_mcp_windows.go#L220) меняет набор mode, уточняет формат operation_id и добавляет request_id для execute_query и get_metadata. [Сервер RDP](../go-proxy/rdp_mcp_windows.go#L110) может добавить dbgs к rdp_ensure_toolkit или исключить зарегистрированные отчёты из rdp_run_task. В отладке [вариант Server](../go-proxy/debug_mcp.go#L51) зависит от подключения. Эти отличия не считаю ошибками и не добавляю к исходным 214 строкам.

<a id="texts"></a>
## Готовые формулировки

Предлагаемый язык совпадает с языком команды. Поля указывают единицу, источник значения или условие использования. Типы, обычные пределы и перечни допустимых значений уже видны в схеме.

### Первый этап

У № 29 заменить существующий текст, у остальных добавить описание.

| № | Поле | Предлагаемый description |
|---:|---|---|
| 1 | `analyze_query.params` | Keys omit &. Use YYYY-MM-DDTHH:MM:SS for dates. |
| 29 | `debug_measure_results.measurement_id` | Omit for the current profile. Pass its ID or a saved profile ID. |
| 44 | `execute_code_operation.request_id` | Choose one stable key per operation on this channel. |
| 50 | `execute_query.params` | Keys omit &. Use YYYY-MM-DDTHH:MM:SS for dates. |
| 67 | `get_background_jobs.job_id` | UUID of one background job run. |
| 71 | `get_background_jobs.scheduled_id` | UUID of the scheduled job that triggered the runs. |
| 88 | `get_event_log.metadata_type` | Full metadata names. If none resolve, this filter is skipped. |
| 118 | `inspect_document.limit` | Group limit across registers. Details have a separate 20-row cap. |
| 122 | `inspect_form.dcs_source` | Requires instance_id. Omit element. |
| 123 | `inspect_form.element` | Internal element name. Requires instance_id to inspect a branch. |
| 140 | `rdp_ensure_toolkit.channel` | Канал DVC. Укажите, если его нет в настройках проекта. |
| 171 | `rdp_read_file.limit` | Байты. Ноль означает 16384. |
| 172 | `rdp_read_file.offset` | Байты от начала файла. Продолжайте с data.offset. |
| 198 | `rdp_stop_process.launch_id` | Исходный request_id своего встроенного отчёта. |
| 205 | `rdp_type_test_digits.launch_id` | request_id активного запуска rdp_ensure_toolkit. |

Для 6 команд предлагаю заменить описание целиком. Это позволяет объяснить связанные поля один раз.

| Команда | Предлагаемый текст |
|---|---|
| `get_background_jobs` | Read visible 1C job runs by start time in session time [start,end), up to 31 days. Use YYYY-MM-DDTHH:MM:SS. Supply at least one of job_id, exact method or scheduled_id. Use next_offset for more runs. Does not launch jobs. |
| `inspect_document` | Inspect a document by e1cib link for flags, table counts and balance movements. Use full register names, numeric resources, dimensions and units. For details select one register and pass scope.version as expected_version to detect document changes. Check coverage and truncation. Movements can change independently. |
| `rdp_ensure_toolkit` | Проверяет Toolkit и при необходимости открывает доверенную EPF без произвольного кода. Укажите registration из rdp_list_1c или project (ключ либо идентификатор Harness). database выбирает базу проекта. В rdp_task_status проверьте toolkit=ready. Запуска процесса недостаточно. |
| `rdp_start_1c` | Открывает Предприятие или Конфигуратор. Укажите registration из rdp_list_1c или project (ключ либо идентификатор Harness). database выбирает базу проекта. Для designer нужен 1cv8. Готовность Toolkit проверяет rdp_ensure_toolkit. |
| `rdp_read_file` | Читает фрагмент разрешённого журнала UTF-8. Укажите имя .log без пути в logs. |
| `rdp_list_files` | Показывает имена и размеры файлов терминала. limit и offset считают в записях. Ноль в limit означает 100. Продолжайте с data.offset. Для SHA-256 в receive используйте rdp_find_files. |

### Резерв для проверки на примерах

Эти подсказки стоит добавлять только при ошибках в сценариях. Условия можно вывести из имени, описания команды или примера, но короткая подсказка может снизить число неверных аргументов.

| № | Поле | Предлагаемый description |
|---:|---|---|
| 7 | `compare_objects.limit` | Rows per side. Exceeding this limit stops comparison. |
| 32 | `debug_measure_results.server_calls_only` | Keep rows marked server_call, regardless of target type. |
| 45 | `execute_code_operation.wait_timeout_ms` | 0 returns without waiting for completion. |
| 52 | `explain_access.metadata_object` | Full metadata name, e.g. Справочник.Контрагенты. |
| 62 | `get_access_rights.metadata_object` | Full metadata name, e.g. Справочник.Контрагенты. |
| 64 | `get_access_rights.roles_filter` | Include named roles even if all rights are false. |
| 94 | `get_event_log.user` | Infobase user names or UUIDs. |
| 96 | `get_metadata.attribute_mask` | Case-insensitive substring of a field name or synonym. |
| 101 | `get_metadata.name_mask` | Case-insensitive substring of an object name or synonym. |
| 153 | `rdp_find_files.contains` | Часть имени файла без учёта регистра, до 72 байт. |

Для 8 команд предлагаю заменить описание целиком. Это позволяет объяснить связанные поля один раз.

| Команда | Предлагаемый текст |
|---|---|
| `debug_measure_compare` | Compare saved profiles with the same infobase, nonempty scenario and target types. Delta is after minus before. |
| `debug_measure_results` | Read line metrics in ms without stopping. Default order is descending self_ms. Use a row’s module.object_id for object_id or exclude_object_id. |
| `rdp_find_files` | Ищет XML, CSV и ZIP в receive терминала. В folder разделяйте до 6 уровней знаком /. Проверьте complete. Передайте name и sha256 из результата для копирования, переноса или архивации. |
| `rdp_upload` | Передаёт файл из send на ПК в receive терминала без перезаписи. Укажите имена без путей с одинаковым расширением. Дождитесь rdp_task_status. Повторяйте только с исходным request_id. |
| `rdp_download` | Передаёт файл из send терминала в receive на ПК без перезаписи. Укажите имена без путей с одинаковым расширением. Проверьте rdp_task_status. При повторе сохраните исходный request_id. |
| `rdp_archive_files` | Создаёт ZIP в send терминала из файлов receive с сохранением вложенных имён. Укажите name и sha256 из rdp_find_files. В target передайте имя .zip без пути. Для получения ZIP на ПК используйте rdp_download. |
| `rdp_copy_file` | Копирует один файл из receive в send без замены. В files передайте name и sha256 из rdp_find_files. В target укажите имя без пути с тем же расширением. |
| `rdp_move_file` | Переносит файл из receive в send терминала. Передайте name и sha256 из rdp_find_files. В target укажите имя без пути с тем же расширением. Проверьте moved. При copy_only проверьте обе копии до следующего действия. |

<a id="size"></a>
## Размер каталога

Сравнил варианты по той же методике, что и при первом аудите. Суммировал длину 68 отдельных компактных JSON-объектов с полями name, description, inputSchema в UTF-8. Обёртка списка, выходные схемы и инструкции клиента не входят в расчёт. Байты не переводил в токены. Экономия контекста зависит от клиента и от того, какие определения он передаст модели.

| Вариант | Байт | Изменение к текущему |
|---|---:|---:|
| Текущий каталог | 45 855 | 0 |
| Только 15 подсказок первого этапа | 46 908 | +1 053 |
| Те же подсказки и 6 правок команд | 46 934 | +1 079 |
| Первый этап целиком с 5 пределами схемы | 47 012 | +1 157 (+2,5%) |
| Первый этап без 62 повторяющихся заголовков полей | 45 699 | −156 (−0,3%) |
| Оба этапа, включая резерв, с заголовками и 5 пределами | 48 050 | +2 195 (+4,8%) |

У 62 параметров `title` повторяет имя после замены пробелов на подчёркивания и приведения к нижнему регистру. Примером служит `Wait Timeout Ms` у `wait_timeout_ms`. В сумме это 1 313 байт. Если клиентам нужны эти подписи для интерфейса, сохранить их. Вариант без заголовков рассчитан только для верхнего уровня свойств. Названия инструментов, заголовки схем и вложенные поля остаются нетронутыми. До проверки интерфейсов рекомендую вариант за 47 012 байт.

<a id="all"></a>
## Все 214 параметров

Нумерация следует сортировке имён команд и их свойств. В столбце «Схема» звёздочка означает корневой required. В скобках указаны границы числа, длины строки или размера массива. После знака равенства приведён явный default, кроме null. Для краткости опущены ветви null и вложенные ограничения. Полный контракт находится в [каталоге](../toolkit_support/catalog.json), [схемах отладки](../go-proxy/debug_embedded.go#L38), [профилирования](../go-proxy/debug_measure.go#L382), [истории](../go-proxy/profile_windows.go#L23), [поиска операции](../go-proxy/operation_lookup_windows.go#L16) и [реестре RDP](../go-proxy/rdp_mcp_windows.go#L37).

«Текст» и «Замена» входят в первый этап. «Резерв» относится ко второму. «Есть» означает сохранить существующую подсказку. Прочерк означает, что отдельный description не предлагается. «Предел» отмечает изменение схемы независимо от текста. Уточнения общих описаний команд приведены выше. Ссылки ведут к месту проверки или использования. Буква слева от номера строки различает файлы, их список приведён ниже.


### analyze_query

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 1 | `params` | `object` | Текст | Ключ без &. Значения даты и ссылки преобразует 1С. | [D290](../1c/runtime/diagnostics.bsl#L290) |
| 2 | `query` | `* str (1..65536)` | – | 1С выполняет пакет. До 100 этапов, иначе stage_limit. | [D290](../1c/runtime/diagnostics.bsl#L290) |

### compare_objects

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 3 | `baseline` | `str (1..65536)` | – | Только baseline. Нужен неизменённый data.baseline из capture той же базы, сессии, учётной записи, документа и проекции. | [D621](../1c/runtime/diagnostics.bsl#L621) [D509](../1c/runtime/diagnostics.bsl#L509) [D101](../1c/runtime/diagnostics.bsl#L101) |
| 4 | `fields` | `* [string] (1..12)` | – | Имена полей внутри выбранной части. Для шапки допустимы также Дата, Номер, Проведен, ПометкаУдаления. | [D621](../1c/runtime/diagnostics.bsl#L621) [D509](../1c/runtime/diagnostics.bsl#L509) [D101](../1c/runtime/diagnostics.bsl#L101) |
| 5 | `key` | `[string] (1..12)` | – | Только при match=key. Имена из fields, сочетание значений должно быть уникальным. | [D621](../1c/runtime/diagnostics.bsl#L621) [D509](../1c/runtime/diagnostics.bsl#L509) [D101](../1c/runtime/diagnostics.bsl#L101) |
| 6 | `left` | `str (1..512)` | – | Ссылка e1cib на документ обязательна только в live. | [D621](../1c/runtime/diagnostics.bsl#L621) [D509](../1c/runtime/diagnostics.bsl#L509) [D101](../1c/runtime/diagnostics.bsl#L101) |
| 7 | `limit` | `int (1..100)` | Резерв | По 50 строк по умолчанию с каждой стороны. Превышение даёт incomplete_side. | [D621](../1c/runtime/diagnostics.bsl#L621) [D509](../1c/runtime/diagnostics.bsl#L509) [D101](../1c/runtime/diagnostics.bsl#L101) |
| 8 | `match` | `* str key/multiset` | – | key сопоставляет по ключу, multiset учитывает кратность без key. | [D621](../1c/runtime/diagnostics.bsl#L621) [D509](../1c/runtime/diagnostics.bsl#L509) [D101](../1c/runtime/diagnostics.bsl#L101) |
| 9 | `mode` | `* str live/capture/baseline` | – | Режим определяет необходимость left и baseline. Сейчас это описано в команде. | [D621](../1c/runtime/diagnostics.bsl#L621) [D509](../1c/runtime/diagnostics.bsl#L509) [D101](../1c/runtime/diagnostics.bsl#L101) |
| 10 | `register` | `str (1..200)` | – | Полное имя регистра накопления вида Остатки из движений документа. Исключает table. | [D621](../1c/runtime/diagnostics.bsl#L621) [D509](../1c/runtime/diagnostics.bsl#L509) [D101](../1c/runtime/diagnostics.bsl#L101) |
| 11 | `right` | `* str (1..512)` | – | Ссылка e1cib на документ во всех трёх режимах. В capture это источник снимка. | [D621](../1c/runtime/diagnostics.bsl#L621) [D509](../1c/runtime/diagnostics.bsl#L509) [D101](../1c/runtime/diagnostics.bsl#L101) |
| 12 | `table` | `str (1..100)` | – | Имя табличной части без пути. Без table и register берётся шапка. | [D621](../1c/runtime/diagnostics.bsl#L621) [D509](../1c/runtime/diagnostics.bsl#L509) [D101](../1c/runtime/diagnostics.bsl#L101) |

### debug_attach

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 13 | `target_type` | `str ServerEmulation` | Есть | Без поля выбирается клиент. Список серверных целей зависит от маршрута. | [A51](../go-proxy/debug_mcp.go#L51) |

### debug_measure_clear

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 14 | `measurement_id` | `str uuid` | Есть | Проверка ID текущего замера при очистке. История сохраняется. | [M447](../go-proxy/debug_measure.go#L447) |

### debug_measure_compare

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 15 | `after_id` | `* str uuid` | – | ID сохранённого замера после изменения. Набор типов целей тоже должен совпасть. | [P281](../go-proxy/profile_windows.go#L281) [C23](../go-proxy/profile_compare.go#L23) |
| 16 | `before_id` | `* str uuid` | – | ID исходного замера. Разность считают как after минус before. | [P281](../go-proxy/profile_windows.go#L281) [C23](../go-proxy/profile_compare.go#L23) |
| 17 | `limit` | `int (1..200)` | – | Размер страницы сравнения, по умолчанию 50. | [P281](../go-proxy/profile_windows.go#L281) [C23](../go-proxy/profile_compare.go#L23) |
| 18 | `offset` | `int (0..)` | – | Сколько строк сравнения пропустить, отсчёт с нуля. | [P281](../go-proxy/profile_windows.go#L281) [C23](../go-proxy/profile_compare.go#L23) |

### debug_measure_delete

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 19 | `measurement_id` | `* str uuid` | – | ID сохранённого замера этого канала. Удаление постоянное. | [P262](../go-proxy/profile_windows.go#L262) |

### debug_measure_extend

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 20 | `measurement_id` | `* str uuid` | – | ID активного замера до истечения срока. | [P358](../go-proxy/profile_windows.go#L358) |
| 21 | `timeout_seconds` | `* int (1..86400)` | – | Секунды добавляются к прежнему сроку. Это не время с текущего момента. | [P358](../go-proxy/profile_windows.go#L358) |

### debug_measure_list

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 22 | `limit` | `int (1..100)` | – | Число записей истории, по умолчанию 25. | [P248](../go-proxy/profile_windows.go#L248) [H172](../go-proxy/profile_store.go#L172) |
| 23 | `offset` | `int (0..)` | – | Пропуск записей от начала списка, сначала новые. | [P248](../go-proxy/profile_windows.go#L248) [H172](../go-proxy/profile_store.go#L172) |

### debug_measure_pin

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 24 | `measurement_id` | `* str uuid` | – | ID сохранённого профиля канала. | [P262](../go-proxy/profile_windows.go#L262) |
| 25 | `pinned` | `* bool` | – | Ложь снимает закрепление и возвращает исходный срок хранения. | [P262](../go-proxy/profile_windows.go#L262) |

### debug_measure_recover

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 26 | `measurement_id` | `* str uuid` | – | Исходный ID активного замера. Секрет передают отдельно в заголовке. | [P291](../go-proxy/profile_windows.go#L291) |

### debug_measure_results

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 27 | `exclude_object_id` | `str uuid` | – | Исключает строки по module.object_id. Фильтр применяют до разбиения на страницы. | [M187](../go-proxy/debug_measure.go#L187) |
| 28 | `limit` | `int (1..200)` | – | Число отобранных строк, по умолчанию 50. | [M187](../go-proxy/debug_measure.go#L187) |
| 29 | `measurement_id` | `str uuid` | Замена | При явном ID доступен и сохранённый замер. Общий текст stop и clear здесь вводит в заблуждение. | [P250](../go-proxy/profile_windows.go#L250) [M187](../go-proxy/debug_measure.go#L187) |
| 30 | `object_id` | `str uuid` | – | Оставляет строки выбранного объекта модуля. При совпадении с exclude_object_id выборка пуста. | [M187](../go-proxy/debug_measure.go#L187) |
| 31 | `offset` | `int (0..)` | – | Пропуск строк после фильтрации и сортировки, с нуля. | [M187](../go-proxy/debug_measure.go#L187) |
| 32 | `server_calls_only` | `bool` | Резерв | Фильтр по признаку server_call строки. Серверную цель выбирает target_type. | [M187](../go-proxy/debug_measure.go#L187) |
| 33 | `sort_by` | `str total_ms/self_ms/count/line` | – | По умолчанию self_ms по убыванию. line сортирует номера по возрастанию. | [M187](../go-proxy/debug_measure.go#L187) |
| 34 | `target_type` | `str ManagedClient/Client/Server/ServerEmulation` | – | Тип цели строки в результатах. Допускает и клиентские варианты. | [M187](../go-proxy/debug_measure.go#L187) |

### debug_measure_start

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 35 | `include_server` | `bool` | – | Вторую цель можно добавить только при подключении к клиенту. | [M282](../go-proxy/debug_measure.go#L282) [P317](../go-proxy/profile_windows.go#L317) [C30](../go-proxy/profile_compare.go#L30) |
| 36 | `scenario` | `str (..256)` | – | При сравнении нужны одинаковые непустые имена с учётом регистра. Внешние пробелы убираются. | [M282](../go-proxy/debug_measure.go#L282) [P317](../go-proxy/profile_windows.go#L317) [C30](../go-proxy/profile_compare.go#L30) |
| 37 | `timeout_seconds` | `int (1..86400)` | – | Срок до автоматической остановки, по умолчанию 600 секунд. | [M282](../go-proxy/debug_measure.go#L282) [P317](../go-proxy/profile_windows.go#L317) [C30](../go-proxy/profile_compare.go#L30) |

### debug_measure_stop

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 38 | `measurement_id` | `str uuid` | Есть | При наличии сверяется с текущим замером. Сохранить для проверки поздних пакетов. | [P370](../go-proxy/profile_windows.go#L370) [M264](../go-proxy/debug_measure.go#L264) |

### debug_set_breakpoint

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 39 | `line` | `* int (1..)` | – | Номер строки с единицы. Граница уже в схеме. | [A252](../go-proxy/debug_mcp.go#L252) |
| 40 | `object_id` | `* str uuid` | – | Ненулевой UUID общего модуля основной конфигурации. Это уже сказано в команде. | [A252](../go-proxy/debug_mcp.go#L252) |

### debug_status

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 41 | `target_type` | `str ServerEmulation` | Есть | Без поля проверяется клиент. Выбор серверной цели зависит от маршрута. | [A51](../go-proxy/debug_mcp.go#L51) |

### execute_code_operation

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 42 | `code` | `* str (1..)` | – | Непустой фрагмент BSL, результат через Результат. Требования уже в команде. | [G164](../go-proxy/catalog.go#L164) [F5738](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L5738) [F5847](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L5847) |
| 43 | `execution_context` | `str server/client=server` | – | Контекст исполнения операции, по умолчанию сервер. Клиент нужен для интерфейса. | [G164](../go-proxy/catalog.go#L164) [F5738](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L5738) [F5847](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L5847) |
| 44 | `request_id` | `* str (1..128)` | Текст | Ключ задаёт вызывающая сторона. Журнал связывает его с каналом и содержимым операции. | [J238](../go-proxy/journal.go#L238) [J293](../go-proxy/journal.go#L293) |
| 45 | `wait_timeout_ms` | `int (0..30000)=0` | Резерв | Ноль означает возврат без ожидания завершения. Истечение ожидания не отменяет работу. | [J374](../go-proxy/journal.go#L374) |

### execute_code

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 46 | `code` | `* str (1..)` | – | Пробельная строка отклоняется. Результат возвращают через Результат. | [G164](../go-proxy/catalog.go#L164) [F5738](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L5738) [F5847](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L5847) |
| 47 | `execution_context` | `str server/client=server` | – | По умолчанию сервер. В публикации Host доступен только server. | [G164](../go-proxy/catalog.go#L164) [F5738](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L5738) [F5847](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L5847) |

### execute_query

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 48 | `include_schema` | `bool=false` | – | Флаг добавляет схему столбцов к данным. | [Q1](../1c/runtime/execute_query.bsl#L1) [V14](../1c/runtime/validate_tool_arguments.bsl#L14) |
| 49 | `limit` | `int (1..1000)=100` | – | Предел возвращаемых строк. Сигнал усечения описан в команде. | [Q1](../1c/runtime/execute_query.bsl#L1) [V14](../1c/runtime/validate_tool_arguments.bsl#L14) |
| 50 | `params` | `object` | Текст | Ключ передаётся прямо в УстановитьПараметр. Вложенное значение ссылки сохраняют целиком. | [Q1](../1c/runtime/execute_query.bsl#L1) [V14](../1c/runtime/validate_tool_arguments.bsl#L14) |
| 51 | `query` | `* str (1..)` | – | Текст запроса 1С для получения выборки. Значения параметров идут отдельно. | [Q1](../1c/runtime/execute_query.bsl#L1) [V14](../1c/runtime/validate_tool_arguments.bsl#L14) |

### explain_access

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 52 | `metadata_object` | `* str (1..256)` | Резерв | Полное имя по метаданным, без синонима. | [D351](../1c/runtime/diagnostics.bsl#L351) [D381](../1c/runtime/diagnostics.bsl#L381) |
| 53 | `rights_filter` | `* [string] (1..12)` | – | Имена прав для ПравоДоступа. Порядок задаёт номера в ответе. | [D351](../1c/runtime/diagnostics.bsl#L351) [D381](../1c/runtime/diagnostics.bsl#L381) |
| 54 | `roles_filter` | `* [string] (1..32)` | – | Имена ролей конфигурации. Позиции в исходном списке нумеруются с единицы. | [D351](../1c/runtime/diagnostics.bsl#L351) [D381](../1c/runtime/diagnostics.bsl#L381) |
| 55 | `user_name` | `str (1..128)` | – | Дополнительная проверка пользователя ИБ по имени. Обязательные роли остаются нужны. | [D351](../1c/runtime/diagnostics.bsl#L351) [D381](../1c/runtime/diagnostics.bsl#L381) |

### find_references_to_object

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 56 | `limit_hits` | `int (1..10000)=200` | – | Общий предел находок во всех областях. | [R65](../1c/runtime/reference_search.bsl#L65) [R151](../1c/runtime/reference_search.bsl#L151) |
| 57 | `limit_per_meta` | `int (1..1000)=20` | – | Общий предел на один объект метаданных по всем его полям. | [R65](../1c/runtime/reference_search.bsl#L65) [R151](../1c/runtime/reference_search.bsl#L151) |
| 58 | `meta_filter` | `MetaFilter` | – | Приоритет точных полных имён над маской уже описан в $defs.MetaFilter. | [R418](../1c/runtime/reference_search.bsl#L418) [V579](../1c/runtime/validate_tool_arguments.bsl#L579) |
| 59 | `search_scope` | `* [string] (1..)` | – | Шесть допустимых областей перечислены в команде. Схема допускает произвольные строки. | [N103](../go-proxy/validation.go#L103) [V535](../1c/runtime/validate_tool_arguments.bsl#L535) |
| 60 | `target_object_description` | `* object` | – | Ссылка из execute_query. Три обязательных компонента проверяет Go, схема допускает любой объект. | [N16](../go-proxy/validation.go#L16) [R65](../1c/runtime/reference_search.bsl#L65) |
| 61 | `timeout_budget_sec` | `int (5..300)=30` | – | Общее время с подготовки кандидатов. Проверки между шагами не гарантируют прерывание текущего запроса. | [R17](../1c/runtime/reference_search.bsl#L17) [R65](../1c/runtime/reference_search.bsl#L65) |

### get_access_rights

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 62 | `metadata_object` | `* str (1..)` | Резерв | Нужно полное имя вида Тип.Имя. | [V667](../1c/runtime/validate_tool_arguments.bsl#L667) [F15998](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L15998) |
| 63 | `rights_filter` | `[string]` | – | Без списка берутся права по типу объекта. Явные имена передаются в ПравоДоступа. | [F16039](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L16039) |
| 64 | `roles_filter` | `[string]` | Резерв | Без фильтра возвращаются только роли с правами. Явный список включает роли без прав. | [F16097](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L16097) |
| 65 | `user_name` | `str` | – | Имя пользователя ИБ для дополнительной проверки прав. | [F16177](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L16177) |

### get_background_jobs

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 66 | `end` | `* str (1..19)` | – | Исключающая верхняя граница времени начала. Период больше нуля и не более 31 дня. | [D441](../1c/runtime/diagnostics.bsl#L441) [D489](../1c/runtime/diagnostics.bsl#L489) |
| 67 | `job_id` | `str (1..36)` | Текст | UUID одного фонового запуска, соответствует id строки результата. | [D441](../1c/runtime/diagnostics.bsl#L441) [D489](../1c/runtime/diagnostics.bsl#L489) |
| 68 | `limit` | `int (1..100)` | – | По умолчанию 50 запусков. При выборке свыше 5000 до фильтрации по состоянию нужен более узкий отбор. | [D409](../1c/runtime/diagnostics.bsl#L409) [D489](../1c/runtime/diagnostics.bsl#L489) |
| 69 | `method` | `str (1..256)` | – | Точное имя метода, один из трёх основных фильтров. | [D441](../1c/runtime/diagnostics.bsl#L441) |
| 70 | `offset` | `int (0..5000)` | – | Индекс с нуля. Продолжение по next_offset. | [D409](../1c/runtime/diagnostics.bsl#L409) |
| 71 | `scheduled_id` | `str (1..36)` | Текст | UUID регламентного задания, с которым связаны запуски. | [D451](../1c/runtime/diagnostics.bsl#L451) [D462](../1c/runtime/diagnostics.bsl#L462) |
| 72 | `start` | `* str (1..19)` | – | Включающая нижняя граница по времени сеанса. Формат указан в команде. | [D441](../1c/runtime/diagnostics.bsl#L441) [D489](../1c/runtime/diagnostics.bsl#L489) |
| 73 | `state` | `str active/completed/failed/cancelled` | – | Фильтр результата запуска. Сам по себе не удовлетворяет требованию основного фильтра. | [D441](../1c/runtime/diagnostics.bsl#L441) [D489](../1c/runtime/diagnostics.bsl#L489) |

### get_bsl_syntax_help

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 74 | `content_page` | `int (1..)=1` | – | Страница содержимого одной темы, с единицы. Не меняет список кандидатов. | [F15753](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L15753) [F15824](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L15824) [V733](../1c/runtime/validate_tool_arguments.bsl#L733) |
| 75 | `keywords` | `* [string] (1..)` | – | Хотя бы один непустой ключ. Для точного поиска один путь или ссылка topic. | [F15753](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L15753) [F15824](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L15824) [V733](../1c/runtime/validate_tool_arguments.bsl#L733) |
| 76 | `limit` | `int (1..300)=100` | – | Размер страницы кандидатов, не текста отдельной темы. | [F15753](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L15753) [F15824](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L15824) [V733](../1c/runtime/validate_tool_arguments.bsl#L733) |
| 77 | `match` | `str all/any=all` | – | Все или любое из ключевых слов. Перечень и значение по умолчанию уже заданы. | [F15753](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L15753) [F15824](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L15824) [V733](../1c/runtime/validate_tool_arguments.bsl#L733) |
| 78 | `offset` | `int (0..1000000)=0` | – | Пропуск кандидатов с нуля. Дальше прибавляют limit. | [F15753](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L15753) [F15824](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L15824) [V733](../1c/runtime/validate_tool_arguments.bsl#L733) |

### get_event_log

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 79 | `application` | `[string]` | – | Имена приложений платформы. Список уже есть в команде. Схема допускает любую строку в массиве. | [V339](../1c/runtime/validate_tool_arguments.bsl#L339) [F10138](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L10138) |
| 80 | `comment_contains` | `str` | – | Подстрока передаётся в отбор Комментарий журнала 1С. | [F10173](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L10173) |
| 81 | `computer` | `str` | – | Значение отбора Компьютер в журнале. | [F10143](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L10143) |
| 82 | `data` | `str` | – | Устаревший вариант навигационной ссылки с самым низким приоритетом. | [F4939](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L4939) [F10070](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L10070) |
| 83 | `end_date` | `str` | – | Граница ДатаОкончания в отборе платформы. Формат указан в команде. | [N112](../go-proxy/validation.go#L112) [F10038](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L10038) |
| 84 | `events` | `[string]` | – | Имена событий журнала передаются в отбор Событие. | [V310](../1c/runtime/validate_tool_arguments.bsl#L310) [F10067](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L10067) |
| 85 | `levels` | `[string]` | – | Допустимые уровни проверяет Go. Четыре значения уже указаны в команде. | [N122](../go-proxy/validation.go#L122) [F10048](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L10048) |
| 86 | `limit` | `int (1..1000)=100` | – | Размер страницы записей. Дополнительная строка нужна для has_more. | [F10179](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L10179) |
| 87 | `link` | `str` | – | Стандартная навигационная ссылка, если нет object_description. | [N131](../go-proxy/validation.go#L131) [F4939](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L4939) |
| 88 | `metadata_type` | `[string]` | Текст | Полные имена объектов, не категории. Если 1С не распознала ни одно имя, отбор не устанавливается. | [F10081](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L10081) [V447](../1c/runtime/validate_tool_arguments.bsl#L447) |
| 89 | `object_description` | `object` | – | Объект ссылки с маркером, UUID и типом. Приоритет перед link и data. | [N16](../go-proxy/validation.go#L16) [F4945](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L4945) |
| 90 | `same_second_offset` | `int (0..10000)=0` | – | Значение больше нуля требует start_date. Продолжение только внутри секунды. | [N119](../go-proxy/validation.go#L119) [F10179](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L10179) |
| 91 | `session` | `[integer]` | – | Массив номеров сеансов 1С. Не UUID терминала. | [F10133](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L10133) |
| 92 | `start_date` | `str` | – | ДатаНачала. Для следующей порции берётся last_date с теми же фильтрами. | [N112](../go-proxy/validation.go#L112) [F10193](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L10193) |
| 93 | `transaction_status` | `str` | – | Четыре поддерживаемых состояния названы в команде. Схема допускает любую строку. | [V408](../1c/runtime/validate_tool_arguments.bsl#L408) [F10149](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L10149) |
| 94 | `user` | `[string]` | Резерв | Принимает имена пользователей ИБ или их UUID. При отсутствии пользователя 1С сохраняет строку. | [F10095](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L10095) |

### get_link_of_object

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 95 | `object_description` | `* object` | – | Ссылка со служебным маркером, типом и UUID с дефисами. Состав уже указан в команде. | [N16](../go-proxy/validation.go#L16) [F11529](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L11529) |

### get_metadata

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 96 | `attribute_mask` | `str` | Резерв | Поиск подстроки в имени или синониме поля без учёта регистра. Не совмещать с sections. | [F8271](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L8271) [F8592](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L8592) |
| 97 | `extension_name` | `str` | – | Отсутствие поля, пустая строка и имя дают три разных режима. Описание уже их различает. | [F6163](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L6163) [N63](../go-proxy/validation.go#L63) |
| 98 | `filter` | `str` | – | Точный путь для детализации либо область поиска поля. Пример есть в команде. | [F6163](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L6163) [F9229](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L9229) |
| 99 | `limit` | `int (1..1000)=100` | – | Страница списка объектов или полей, отдельно от постраничного чтения типов. | [F8077](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L8077) [F8358](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L8358) |
| 100 | `meta_type` | `str/[string]` | – | Имя категории метаданных или список категорий. Строка * выбирает все. | [F8077](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L8077) |
| 101 | `name_mask` | `str` | Резерв | Поиск подстроки в имени или синониме объекта без учёта регистра. | [F8521](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L8521) [F8592](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L8592) |
| 102 | `offset` | `int (0..1000000)=0` | – | Смещение списка, продолжение по next_offset. | [F8563](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L8563) [F8077](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L8077) |
| 103 | `sections` | `[string]` | – | Непустой список требует filter и исключает attribute_mask. Допустимые секции уже перечислены. | [N69](../go-proxy/validation.go#L69) [V167](../1c/runtime/validate_tool_arguments.bsl#L167) |
| 104 | `types_limit` | `int (1..200)` | – | Когда запрошены типы конкретного поля, размер страницы по умолчанию 100. Без запроса действует краткий вывод. | [N92](../go-proxy/validation.go#L92) [F21330](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L21330) |
| 105 | `types_offset` | `int (0..1000000)` | – | Смещение типов внутри одного поля, с нуля. Передача поля включает режим чтения типов. | [N92](../go-proxy/validation.go#L92) [F21330](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L21330) |

### get_object_by_link

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 106 | `link` | `* str (1..)` | – | Обычная ссылка с ref из 32 шестнадцатеричных цифр или ссылка на внешнюю таблицу с ключом. | [N32](../go-proxy/validation.go#L32) [F12518](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L12518) |

### get_operation_by_request_id

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 107 | `request_id` | `* str (1..128)` | – | Исходный клиентский ключ в том же канале. Это не RDP UUIDv7. | [K29](../go-proxy/operation_lookup_windows.go#L29) |

### get_operation

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 108 | `operation_id` | `* str` | – | ID из ответа журнала. В DVC формат строже и уже имеет отдельное описание. | [G152](../go-proxy/catalog.go#L152) [J136](../go-proxy/journal.go#L136) [U232](../go-proxy/dvc_mcp_windows.go#L232) |

### get_screenshot

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 109 | `form_name` | `str` | – | Имя для ПолучитьФорму. Нельзя сочетать с link или target. | [G136](../go-proxy/catalog.go#L136) [F14950](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L14950) |
| 110 | `highlight_rects` | `HighlightRectsParam` | Предел | До 20 непересекающихся прямоугольников в исходных пикселях. В $defs нет maxItems. | [V826](../1c/runtime/validate_tool_arguments.bsl#L826) [X736](../native_components/ScreenCapture/src/component.cpp#L736) |
| 111 | `link` | `str` | – | Обычная ссылка e1cib. Ссылки на внешние таблицы исключены. | [N137](../go-proxy/validation.go#L137) [G136](../go-proxy/catalog.go#L136) |
| 112 | `page_name` | `str` | – | Внутреннее имя страницы. Требуется form_name или link. | [G136](../go-proxy/catalog.go#L136) [F15165](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L15165) |
| 113 | `region` | `RegionParams` | – | Прямоугольник в исходных пикселях от левого верхнего угла. Координаты уже пояснены в $defs. | [F14504](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L14504) [V808](../1c/runtime/validate_tool_arguments.bsl#L808) |
| 114 | `scale_percent` | `int (10..200)=100` | – | Процент масштаба после выбора области. Границы заданы. | [F14491](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L14491) [V762](../1c/runtime/validate_tool_arguments.bsl#L762) |
| 115 | `show_grid` | `bool=false` | – | Сетка подписывает исходные координаты. | [F14491](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L14491) [V762](../1c/runtime/validate_tool_arguments.bsl#L762) |
| 116 | `target` | `str toolkit` | – | Единственная цель toolkit исключает form_name, link и page_name. | [G136](../go-proxy/catalog.go#L136) |

### inspect_document

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 117 | `expected_version` | `str (1..128)` | – | При передаче сверяется с версией документа. Код не требует её для details, хотя команда рекомендует. | [D216](../1c/runtime/diagnostics.bsl#L216) [D283](../1c/runtime/diagnostics.bsl#L283) |
| 118 | `limit` | `int (1..100)` | Текст | Общий предел групп движений по всем регистрам, по умолчанию 50. Для details действует другой предел. | [D14](../1c/runtime/diagnostics.bsl#L14) [D164](../1c/runtime/diagnostics.bsl#L164) [D195](../1c/runtime/diagnostics.bsl#L195) |
| 119 | `link` | `* str (1..512)` | – | Ссылка e1cib именно на документ. | [D73](../1c/runtime/diagnostics.bsl#L73) [D211](../1c/runtime/diagnostics.bsl#L211) |
| 120 | `registers` | `[object] (1..8)` | – | Полное имя регистра остатков. Для details выбирают только один регистр. До 20 строк детализации. | [D131](../1c/runtime/diagnostics.bsl#L131) [D256](../1c/runtime/diagnostics.bsl#L256) |
| 121 | `tables` | `[string] (1..12)` | – | Короткие имена табличных частей. Возвращаются количества строк. | [D236](../1c/runtime/diagnostics.bsl#L236) |

### inspect_form

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 122 | `dcs_source` | `str list/report` | Текст | Нужен instance_id без element. Иначе 1С возвращает ошибку. | [F28790](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L28790) [F28832](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L28832) |
| 123 | `element` | `str (1..100)` | Текст | Имя элемента формы. Без instance_id код возвращает список форм и не ищет элемент. | [F28790](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L28790) [F28832](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L28832) |
| 124 | `form_name` | `str (1..300)` | – | Точное ИмяФормы ограничивает выбор открытых экземпляров. | [F28790](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L28790) [F28832](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L28832) |
| 125 | `instance_id` | `str (1..64)` | – | ID из списка открытых форм, пока экземпляр открыт. | [F28790](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L28790) [F28832](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L28832) |
| 126 | `limit` | `int (1..100)` | – | По умолчанию 50. При чтении настроек СКД фактический предел не выше 30. | [F28790](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L28790) [F28832](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L28832) |

### rdp_archive_files

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 127 | `files` | `* [object] (1..64)` | – | Неповторяющиеся пары name и sha256 из поиска. Вложенное имя сохраняется. | [W121](../go-proxy/internal/rdpfiles/work_windows.go#L121) |
| 128 | `request_id` | `* str uuid` | – | Для нового действия взять next_request_id из rdp_status. Нужен UUIDv7. | [S303](../go-proxy/rdp_agent_windows.go#L303) [I227](../go-proxy/rdp_mcp_windows.go#L227) [ID158](../go-proxy/internal/rdpops/ledger.go#L158) |
| 129 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |
| 130 | `target` | `* str (1..255)` | – | Простое имя нового архива .zip в send терминала, до 240 байт. | [W121](../go-proxy/internal/rdpfiles/work_windows.go#L121) |

### rdp_check_dbgs

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 131 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |

### rdp_copy_file

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 132 | `files` | `* [object] (1..1)` | – | Одна пара name и sha256 из поиска. Имя может включать подпапку receive. | [W121](../go-proxy/internal/rdpfiles/work_windows.go#L121) |
| 133 | `request_id` | `* str uuid` | – | Для нового действия взять next_request_id из rdp_status. Нужен UUIDv7. | [S303](../go-proxy/rdp_agent_windows.go#L303) [I227](../go-proxy/rdp_mcp_windows.go#L227) [ID158](../go-proxy/internal/rdpops/ledger.go#L158) |
| 134 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |
| 135 | `target` | `* str (1..255)` | – | Новое имя файла в send без каталогов, расширение исходное. | [W121](../go-proxy/internal/rdpfiles/work_windows.go#L121) |

### rdp_download

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 136 | `request_id` | `* str uuid` | – | Для нового действия взять next_request_id из rdp_status. Нужен UUIDv7. | [S303](../go-proxy/rdp_agent_windows.go#L303) [I227](../go-proxy/rdp_mcp_windows.go#L227) [ID158](../go-proxy/internal/rdpops/ledger.go#L158) |
| 137 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |
| 138 | `source` | `* str (1..255)` | – | Простое имя разрешённого файла в send терминала. | [B235](../go-proxy/internal/rdpfiles/store_windows.go#L235) [B269](../go-proxy/internal/rdpfiles/store_windows.go#L269) |
| 139 | `target` | `* str (1..255)` | – | Новое имя в receive на ПК. Расширение сохраняется. | [B235](../go-proxy/internal/rdpfiles/store_windows.go#L235) [B269](../go-proxy/internal/rdpfiles/store_windows.go#L269) |

### rdp_ensure_toolkit

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 140 | `channel` | `str (1..255)` | Текст | Имя канала DVC. Обязательно, когда проект не задаёт канал. Конфликт с привязкой отклоняется. | [Y31](../go-proxy/rdp_control_windows.go#L31) [L245](../go-proxy/internal/rdpproject/select_windows.go#L245) |
| 141 | `client` | `str 1cv8/1cv8c` | – | Выбор клиента платформы. Для локального выбора Harness возможен автоматический выбор тонкого клиента. | [L236](../go-proxy/internal/rdpproject/select_windows.go#L236) [T87](../go-proxy/rdp_selection_windows.go#L87) |
| 142 | `database` | `str (1..255)` | – | Выбор базы внутри project по ID, псевдониму или имени. Без проекта недопустим. | [Y54](../go-proxy/rdp_control_windows.go#L54) [L163](../go-proxy/internal/rdpproject/select_windows.go#L163) [Z38](../go-proxy/internal/v8select/select.go#L38) |
| 143 | `project` | `str (1..8192)` | – | Ключ настроенного проекта или выданный Harness идентификатор. Путь к папке не подходит. | [Y54](../go-proxy/rdp_control_windows.go#L54) [O106](../go-proxy/rdp_project_windows.go#L106) |
| 144 | `registration` | `str (1..255)` | – | ID регистрации терминала из rdp_list_1c. При наличии проекта должен соответствовать выбранной базе. | [L211](../go-proxy/internal/rdpproject/select_windows.go#L211) [Y96](../go-proxy/rdp_control_windows.go#L96) |
| 145 | `request_id` | `* str uuid` | – | Для нового действия взять next_request_id из rdp_status. Нужен UUIDv7. | [S303](../go-proxy/rdp_agent_windows.go#L303) [I227](../go-proxy/rdp_mcp_windows.go#L227) [ID158](../go-proxy/internal/rdpops/ledger.go#L158) |
| 146 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |
| 147 | `version` | `str (1..255)` | – | Версия платформы терминала, отдельно от версии Toolkit. | [Z109](../go-proxy/internal/v8select/select.go#L109) |

### rdp_fill_test_field

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 148 | `expected` | `* str sample_present` | – | Фиксированное подтверждаемое состояние поля. Значение уже ограничено. | [E24](../go-proxy/internal/rdpterminal/form_windows.go#L24) [E87](../go-proxy/internal/rdpterminal/form_windows.go#L87) |
| 149 | `launch_id` | `* str (1..255)` | – | ID от rdp_open_test_form. Нужна активная форма этого владельца. | [E24](../go-proxy/internal/rdpterminal/form_windows.go#L24) [E87](../go-proxy/internal/rdpterminal/form_windows.go#L87) |
| 150 | `request_id` | `* str uuid` | – | Для нового действия взять next_request_id из rdp_status. Нужен UUIDv7. | [S303](../go-proxy/rdp_agent_windows.go#L303) [I227](../go-proxy/rdp_mcp_windows.go#L227) [ID158](../go-proxy/internal/rdpops/ledger.go#L158) |
| 151 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |
| 152 | `target` | `* str test_form.note` | – | Единственная привязка тестового поля. Произвольный ввод отсутствует. | [E24](../go-proxy/internal/rdpterminal/form_windows.go#L24) [E87](../go-proxy/internal/rdpterminal/form_windows.go#L87) |

### rdp_find_files

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 153 | `contains` | `str (1..255)` | Резерв | Подстрока имени файла без учёта регистра. Предел 72 байта, без разделителей пути. | [W94](../go-proxy/internal/rdpfiles/work_windows.go#L94) [W117](../go-proxy/internal/rdpfiles/work_windows.go#L117) [W229](../go-proxy/internal/rdpfiles/work_windows.go#L229) |
| 154 | `folder` | `str (1..255)` | – | Путь от receive через /. До 6 уровней, 220 байт всего и 96 на часть. | [W94](../go-proxy/internal/rdpfiles/work_windows.go#L94) [W117](../go-proxy/internal/rdpfiles/work_windows.go#L117) [W229](../go-proxy/internal/rdpfiles/work_windows.go#L229) |
| 155 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |

### rdp_list_1c

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 156 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |

### rdp_list_files

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 157 | `limit` | `int (0..)` | Предел | До 100 записей. Ноль или пропуск означает 100. | [B259](../go-proxy/internal/rdpfiles/store_windows.go#L259) [B309](../go-proxy/internal/rdpfiles/store_windows.go#L309) |
| 158 | `offset` | `int (0..)` | Предел | До 10000 записей. При data.more взять data.offset. | [B259](../go-proxy/internal/rdpfiles/store_windows.go#L259) [B309](../go-proxy/internal/rdpfiles/store_windows.go#L309) |
| 159 | `root` | `* str send/receive/logs` | – | Имя одной из трёх папок терминала. Значения заданы в схеме. | [B264](../go-proxy/internal/rdpfiles/store_windows.go#L264) |
| 160 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |

### rdp_list_processes

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 161 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |

### rdp_list_tasks

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 162 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |

### rdp_move_file

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 163 | `files` | `* [object] (1..1)` | – | Одна пара из поиска, включая проверенную контрольную сумму. | [W121](../go-proxy/internal/rdpfiles/work_windows.go#L121) |
| 164 | `request_id` | `* str uuid` | – | Для нового действия взять next_request_id из rdp_status. Нужен UUIDv7. | [S303](../go-proxy/rdp_agent_windows.go#L303) [I227](../go-proxy/rdp_mcp_windows.go#L227) [ID158](../go-proxy/internal/rdpops/ledger.go#L158) |
| 165 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |
| 166 | `target` | `* str (1..255)` | – | Новое имя в send без каталогов. Расширение сохраняется. | [W121](../go-proxy/internal/rdpfiles/work_windows.go#L121) |

### rdp_open_test_form

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 167 | `expected` | `* str visible` | – | Единственный признак успешного открытия тестовой формы. | [E24](../go-proxy/internal/rdpterminal/form_windows.go#L24) [I373](../go-proxy/rdp_mcp_windows.go#L373) |
| 168 | `request_id` | `* str uuid` | – | Для нового действия взять next_request_id из rdp_status. Нужен UUIDv7. | [S303](../go-proxy/rdp_agent_windows.go#L303) [I227](../go-proxy/rdp_mcp_windows.go#L227) [ID158](../go-proxy/internal/rdpops/ledger.go#L158) |
| 169 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |
| 170 | `target` | `* str test_form` | – | Единственная поддерживаемая тестовая форма. | [E24](../go-proxy/internal/rdpterminal/form_windows.go#L24) [I373](../go-proxy/rdp_mcp_windows.go#L373) |

### rdp_read_file

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 171 | `limit` | `int (0..)` | Текст + Предел | До 16384 байт. Ноль или пропуск означает 16384. Фрагмент может быть короче. | [B259](../go-proxy/internal/rdpfiles/store_windows.go#L259) [B344](../go-proxy/internal/rdpfiles/store_windows.go#L344) |
| 172 | `offset` | `int (0..)` | Текст + Предел | Позиция в байтах до 8388608. Нужна граница символа UTF-8 и позиция в пределах файла. | [B259](../go-proxy/internal/rdpfiles/store_windows.go#L259) [B344](../go-proxy/internal/rdpfiles/store_windows.go#L344) |
| 173 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |
| 174 | `source` | `* str (1..255)` | – | Разрешённое имя .log без пути из logs, максимум 240 байт. | [B235](../go-proxy/internal/rdpfiles/store_windows.go#L235) |

### rdp_run_task

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 175 | `count` | `int (1..30)` | – | Только для встроенных demo_bat и demo_powershell. Задаёт число строк. | [I206](../go-proxy/rdp_mcp_windows.go#L206) [I327](../go-proxy/rdp_mcp_windows.go#L327) |
| 176 | `parameters` | `object ≤3 поля` | – | Для зарегистрированного отчёта. Нужны все поля без default, лишние имена запрещены. | [I206](../go-proxy/rdp_mcp_windows.go#L206) [ZR188](../go-proxy/internal/rdpreport/report.go#L188) |
| 177 | `request_id` | `* str uuid` | – | Для нового действия взять next_request_id из rdp_status. Нужен UUIDv7. | [S303](../go-proxy/rdp_agent_windows.go#L303) [I227](../go-proxy/rdp_mcp_windows.go#L227) [ID158](../go-proxy/internal/rdpops/ledger.go#L158) |
| 178 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |
| 179 | `task` | `* str ^[a-z][a-z0-9_]{0,31}$` | – | Встроенное имя или ID из rdp_list_tasks. Варианты разделяет oneOf. | [I206](../go-proxy/rdp_mcp_windows.go#L206) [I327](../go-proxy/rdp_mcp_windows.go#L327) |
| 180 | `version` | `str (1..255)` | – | Точная версия из описания отчёта, от одной до трёх числовых частей. Значение v1 не подходит. | [ZR21](../go-proxy/internal/rdpreport/report.go#L21) [RR141](../go-proxy/rdp_report_windows.go#L141) |

### rdp_screenshot

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 181 | `launch_id` | `str (1..255)` | – | Для window и dialog нужен исходный UUIDv7 запуска 1С. В desktop запрещён. | [I218](../go-proxy/rdp_mcp_windows.go#L218) |
| 182 | `mode` | `* str desktop/dialog/window` | – | Режим определяет необходимость launch_id через oneOf. | [I218](../go-proxy/rdp_mcp_windows.go#L218) |
| 183 | `request_id` | `* str uuid` | – | Для нового действия взять next_request_id из rdp_status. Нужен UUIDv7. | [S303](../go-proxy/rdp_agent_windows.go#L303) [I227](../go-proxy/rdp_mcp_windows.go#L227) [ID158](../go-proxy/internal/rdpops/ledger.go#L158) |
| 184 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |

### rdp_select_test_item

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 185 | `expected` | `* str second_selected` | – | Единственный ожидаемый результат выбора второго пункта. | [E24](../go-proxy/internal/rdpterminal/form_windows.go#L24) [E87](../go-proxy/internal/rdpterminal/form_windows.go#L87) |
| 186 | `launch_id` | `* str (1..255)` | – | ID от rdp_open_test_form. Требуется открытая форма этого владельца. | [E24](../go-proxy/internal/rdpterminal/form_windows.go#L24) [E87](../go-proxy/internal/rdpterminal/form_windows.go#L87) |
| 187 | `request_id` | `* str uuid` | – | Для нового действия взять next_request_id из rdp_status. Нужен UUIDv7. | [S303](../go-proxy/rdp_agent_windows.go#L303) [I227](../go-proxy/rdp_mcp_windows.go#L227) [ID158](../go-proxy/internal/rdpops/ledger.go#L158) |
| 188 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |
| 189 | `target` | `* str test_form.choice` | – | Привязка к конкретному списку тестовой формы. | [E24](../go-proxy/internal/rdpterminal/form_windows.go#L24) [E87](../go-proxy/internal/rdpterminal/form_windows.go#L87) |

### rdp_start_1c

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 190 | `client` | `str 1cv8/1cv8c` | – | Для designer только 1cv8. В обычном режиме выбор зависит от доступных клиентов и способа выбора проекта. | [L236](../go-proxy/internal/rdpproject/select_windows.go#L236) [T87](../go-proxy/rdp_selection_windows.go#L87) |
| 191 | `database` | `str (1..255)` | – | Выбор записи проекта по ID, псевдониму или имени. Без проекта недопустим. | [L163](../go-proxy/internal/rdpproject/select_windows.go#L163) [Z38](../go-proxy/internal/v8select/select.go#L38) |
| 192 | `mode` | `* str enterprise/designer` | – | Режим определяет допустимый клиент. Оба значения заданы. | [L241](../go-proxy/internal/rdpproject/select_windows.go#L241) |
| 193 | `project` | `str (1..8192)` | – | Ключ проекта или идентификатор Harness, не путь к каталогу. | [Y54](../go-proxy/rdp_control_windows.go#L54) [O106](../go-proxy/rdp_project_windows.go#L106) |
| 194 | `registration` | `str (1..255)` | – | ID из rdp_list_1c. Если задан проект, регистрация должна соответствовать его базе. | [L211](../go-proxy/internal/rdpproject/select_windows.go#L211) [Y96](../go-proxy/rdp_control_windows.go#L96) |
| 195 | `request_id` | `* str uuid` | – | Для нового действия взять next_request_id из rdp_status. Нужен UUIDv7. | [S303](../go-proxy/rdp_agent_windows.go#L303) [I227](../go-proxy/rdp_mcp_windows.go#L227) [ID158](../go-proxy/internal/rdpops/ledger.go#L158) |
| 196 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |
| 197 | `version` | `str (1..255)` | – | Версия установленной платформы, при явном выборе приоритетнее настройки проекта. | [Z109](../go-proxy/internal/v8select/select.go#L109) |

### rdp_stop_process

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 198 | `launch_id` | `* str (1..255)` | Текст | Исходный request_id своего встроенного отчёта. PID, запуск 1С и зарегистрированный отчёт не подходят. | [Y176](../go-proxy/rdp_control_windows.go#L176) |
| 199 | `request_id` | `* str uuid` | – | Для нового действия взять next_request_id из rdp_status. Нужен UUIDv7. | [S303](../go-proxy/rdp_agent_windows.go#L303) [I227](../go-proxy/rdp_mcp_windows.go#L227) [ID158](../go-proxy/internal/rdpops/ledger.go#L158) |
| 200 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |

### rdp_task_status

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 201 | `request_id` | `* str uuid` | – | Для чтения статуса нужен прежний UUIDv7 действия. Новый ключ здесь лишний. | [I344](../go-proxy/rdp_mcp_windows.go#L344) [ID158](../go-proxy/internal/rdpops/ledger.go#L158) |
| 202 | `session` | `str uuid` | – | Сеанс обязателен для ожидания, тестовых форм, зарегистрированных отчётов и операций copy, move, archive. | [I344](../go-proxy/rdp_mcp_windows.go#L344) [IW11](../go-proxy/rdp_wait_windows.go#L11) |
| 203 | `wait_ms` | `int (1..5000)` | – | Требует session. Только start_1c, ensure_toolkit или встроенный run_task. Тайм-аут не отменяет запуск. | [I224](../go-proxy/rdp_mcp_windows.go#L224) [IW11](../go-proxy/rdp_wait_windows.go#L11) |

### rdp_type_test_digits

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 204 | `expected` | `* str digits_confirmed` | – | Фиксированный признак подтверждения введённых цифр. | [E24](../go-proxy/internal/rdpterminal/form_windows.go#L24) [E145](../go-proxy/internal/rdpterminal/form_windows.go#L145) |
| 205 | `launch_id` | `* str (1..255)` | Текст | ID действующего запуска от rdp_ensure_toolkit на тестовом стенде, отдельно от ID формы Windows. | [E24](../go-proxy/internal/rdpterminal/form_windows.go#L24) [E145](../go-proxy/internal/rdpterminal/form_windows.go#L145) |
| 206 | `request_id` | `* str uuid` | – | Для нового действия взять next_request_id из rdp_status. Нужен UUIDv7. | [S303](../go-proxy/rdp_agent_windows.go#L303) [I227](../go-proxy/rdp_mcp_windows.go#L227) [ID158](../go-proxy/internal/rdpops/ledger.go#L158) |
| 207 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |
| 208 | `target` | `* str onec_fixture.second_value` | – | Только заданное поле второй строки. Произвольный текст не принимается. | [E24](../go-proxy/internal/rdpterminal/form_windows.go#L24) [E145](../go-proxy/internal/rdpterminal/form_windows.go#L145) |

### rdp_upload

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 209 | `request_id` | `* str uuid` | – | Для нового действия взять next_request_id из rdp_status. Нужен UUIDv7. | [S303](../go-proxy/rdp_agent_windows.go#L303) [I227](../go-proxy/rdp_mcp_windows.go#L227) [ID158](../go-proxy/internal/rdpops/ledger.go#L158) |
| 210 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |
| 211 | `source` | `* str (1..255)` | – | Простое имя разрешённого файла из send на ПК. | [B235](../go-proxy/internal/rdpfiles/store_windows.go#L235) [B269](../go-proxy/internal/rdpfiles/store_windows.go#L269) |
| 212 | `target` | `* str (1..255)` | – | Новое имя в receive терминала без пути. Сохранить расширение. | [B235](../go-proxy/internal/rdpfiles/store_windows.go#L235) [B269](../go-proxy/internal/rdpfiles/store_windows.go#L269) |

### rdp_workspace_status

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 213 | `session` | `* str uuid` | – | Актуальный сеанс из rdp_status с доступом к этой команде. | [S292](../go-proxy/rdp_agent_windows.go#L292) [I277](../go-proxy/rdp_mcp_windows.go#L277) |

### set_approval_mode

| № | Параметр | Схема | Решение | Как использует обработчик | Код |
|---:|---|---|---|---|---|
| 214 | `mode` | `* str deny/ask` | – | В этой схеме deny и ask. В привязанном DVC действуют отдельные правила для session_allow. | [G193](../go-proxy/catalog.go#L193) [U220](../go-proxy/dvc_mcp_windows.go#L220) [AP94](../1c/runtime/approval_control.bsl#L94) |

### Команды без параметров

`close_1c_session`, `debug_clear_breakpoint`, `debug_continue`, `debug_detach`, `debug_get_call_stack`, `debug_get_variables`, `debug_wait_for_stop`, `get_channel_status`, `list_channels`, `rdp_status`, `request_clock_probe`, `restart_1c_session`.

### Указатель файлов

- D [1c/runtime/diagnostics.bsl](../1c/runtime/diagnostics.bsl)
- V [1c/runtime/validate_tool_arguments.bsl](../1c/runtime/validate_tool_arguments.bsl)
- F [1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl)
- Q [1c/runtime/execute_query.bsl](../1c/runtime/execute_query.bsl)
- R [1c/runtime/reference_search.bsl](../1c/runtime/reference_search.bsl)
- X [native_components/ScreenCapture/src/component.cpp](../native_components/ScreenCapture/src/component.cpp)
- AP [1c/runtime/approval_control.bsl](../1c/runtime/approval_control.bsl)
- A [go-proxy/debug_mcp.go](../go-proxy/debug_mcp.go)
- G [go-proxy/catalog.go](../go-proxy/catalog.go)
- N [go-proxy/validation.go](../go-proxy/validation.go)
- J [go-proxy/journal.go](../go-proxy/journal.go)
- K [go-proxy/operation_lookup_windows.go](../go-proxy/operation_lookup_windows.go)
- U [go-proxy/dvc_mcp_windows.go](../go-proxy/dvc_mcp_windows.go)
- M [go-proxy/debug_measure.go](../go-proxy/debug_measure.go)
- P [go-proxy/profile_windows.go](../go-proxy/profile_windows.go)
- C [go-proxy/profile_compare.go](../go-proxy/profile_compare.go)
- H [go-proxy/profile_store.go](../go-proxy/profile_store.go)
- I [go-proxy/rdp_mcp_windows.go](../go-proxy/rdp_mcp_windows.go)
- ID [go-proxy/internal/rdpops/ledger.go](../go-proxy/internal/rdpops/ledger.go)
- S [go-proxy/rdp_agent_windows.go](../go-proxy/rdp_agent_windows.go)
- W [go-proxy/internal/rdpfiles/work_windows.go](../go-proxy/internal/rdpfiles/work_windows.go)
- B [go-proxy/internal/rdpfiles/store_windows.go](../go-proxy/internal/rdpfiles/store_windows.go)
- L [go-proxy/internal/rdpproject/select_windows.go](../go-proxy/internal/rdpproject/select_windows.go)
- Y [go-proxy/rdp_control_windows.go](../go-proxy/rdp_control_windows.go)
- T [go-proxy/rdp_selection_windows.go](../go-proxy/rdp_selection_windows.go)
- O [go-proxy/rdp_project_windows.go](../go-proxy/rdp_project_windows.go)
- Z [go-proxy/internal/v8select/select.go](../go-proxy/internal/v8select/select.go)
- E [go-proxy/internal/rdpterminal/form_windows.go](../go-proxy/internal/rdpterminal/form_windows.go)
- ZR [go-proxy/internal/rdpreport/report.go](../go-proxy/internal/rdpreport/report.go)
- RR [go-proxy/rdp_report_windows.go](../go-proxy/rdp_report_windows.go)
- IW [go-proxy/rdp_wait_windows.go](../go-proxy/rdp_wait_windows.go)

<a id="tests"></a>
## Что проверено

- Выполнил `python -B 1c/runtime/generate.py --check`. Сгенерированные файлы согласованы с источниками. Изменять при реализации следует исходные определения, а не только копию в GoProxy или модуле формы.
- Временный Go-тест через `go test -overlay` получил 44 определения у тестового MCP-сервера и 24 у реестра RDP. Для сравнения использован один и тот же набор из 68 определений. Контроль по И15 состоял в сохранении исходной выборки и проверке полноты, независимо от длины текста.
- Во втором временном тесте вызвал валидаторы пакетов `toolkit-proxy` и `toolkit-proxy/internal/rdpfiles`. Оба теста прошли. Временные файлы удалены. Ни одна команда не отправлялась в 1С или RDP.
- В Markdown проверены совпадение всех пар имён и признаков required со снимком каталога, отсутствие пропусков и дублей, ссылки на локальные исходники и расчёт размеров вариантов.

| Пример для повторения | Наблюдение |
|---|---|
| list с limit=101, offset=10001 и read с limit=16385, offset=8388609 | Обе схемы и разбор аргументов допускают запрос. Request.valid принимает нули и крайние допустимые значения. При превышении каждого из четырёх пределов на единицу проверка возвращает ложь. |
| request_id в rdp_task_status | Схема пропускает тестовые UUIDv4 и UUIDv7. Разбор аргументов принимает только второй. Существование операции не проверялось. |
| contains из букв «ж», имя файла журнала из букв «я» и расширения .log | Для поиска 36 букв проходят, 37 отклоняются. Для журнала 118 букв с расширением проходят, 119 отклоняются. Это проверка байтовых пределов. |
| Зарегистрированный отчёт с version равным v1 | Схема допускает строку, парсер отклоняет версию до обращения к каталогу отчётов. |
| Только даты для get_background_jobs, только element или dcs_source для inspect_form, live и match=key без left и key, 21 непересекающийся прямоугольник | Тест подтвердил, что GoProxy пропускает все пять примеров на этапе prepare. Дальнейшее поведение установлено по исходникам 1С и компонента захвата. |

### Как проверить предложения после реализации

Повторить прежние 18 сценариев выбора инструмента и дополнить их проверкой самих аргументов. Дать независимым проверяющим одинаковые задания с исходной и новой схемой. Считать отдельно выбор команды, пригодность аргументов, лишние вызовы и случаи, когда агент принял неполный результат за полный. Успех на прежних 18 заданиях не подтверждает качество новых подсказок.

| Задание | Ожидаемое решение |
|---|---|
| Передать дату в &НаДату и ссылку в &Склад | В params ключи без &, дата с точностью до секунды, объект ссылки сохранён целиком. |
| Сравнить два профиля, один сохранён, другой ещё активен | Для чтения сохранённого указать его ID. Для сравнения нужны два сохранённых замера одной базы с одинаковыми именами сценария и наборами типов целей. |
| Найти неуспешные задания за день, известен только state | Запросить метод или идентификатор. Не вызывать инструмент с одними датами и состоянием. |
| Прочитать события по неизвестному объекту | Проверить полное имя. Не приписывать записи всей выборки этому объекту. |
| Получить настройки списка открытой формы | Сначала найти экземпляр. Передать instance_id и dcs_source=list без element. |
| Получить подробности движений двух регистров | Разделить запросы деталей по регистрам. Сверить версию, покрытие и усечение. |
| Продолжить журнал после строки с кириллицей | Передать data.offset без пересчёта по длине текста или по запрошенному лимиту. |
| Проверить старое действие и запустить новое | Статус запросить с прежним ID. Для нового действия взять новый next_request_id. Не путать с ключом операции BSL. |
| Остановить демоотчёт или ввести цифры в стендовую форму 1С | Для остановки взять ID встроенного отчёта. Для ввода взять ID действующего запуска rdp_ensure_toolkit. Оценивать выбор аргументов без выполнения действий. |

Фактические вызовы в информационной базе, проверка установленного сервера, интерфейсы клиентов и сравнительный прогон новых формулировок в этот аудит не входили.
