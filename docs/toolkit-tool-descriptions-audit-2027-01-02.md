# Как агент выбирает инструмент Toolkit

Аудит от 2 января 2027 года по исходникам `257f015`. Проверены 68 имён. Ниже зафиксировано состояние до редактирования. Внедрение 47 текстов и [результаты сравнения на 18 сценариях](toolkit-tool-descriptions-comparison-2027-01-02.md) описаны отдельно.

Предлагаю сохранить все 68 команд. Начать с четырёх описаний, которые могут привести к неверному выводу или вызову. Затем проверить короткие версии десяти самых длинных текстов. Эти группы пересекаются. Например, у `get_link_of_object` одновременно длинное описание и неверный пример.

[Критерии](#criteria) · [Что исправить](#fixes) · [Как выбирать](#choice) · [Аудит по командам](#review) · [Как проверять](#tests) · [Источники и методика](#sources)

## Что даёт редактура

Десять самых длинных описаний занимают 34 730 из 44 725 байт текста (77,7%). В предложенном варианте общий размер текстов уменьшается на 60,8%. Размер определений вместе с именами и входными схемами уменьшается на 38,1%. Для отладки и RDP тексты стали длиннее, потому что добавились условия безопасного выбора.

| Набор | Команд | Текст сейчас, байт | Предложение, байт | Схема, имя и текст сейчас, байт | После замены текста, байт |
|---|---:|---:|---:|---:|---:|
| Команды 1С и канала | 25 | 38 555 | 9 252 | 54 081 | 23 789 |
| Отладка и замеры | 19 | 1 217 | 2 154 | 5 589 | 6 526 |
| Агент RDP | 24 | 4 953 | 6 115 | 14 378 | 15 540 |
| Весь перечень | 68 | 44 725 | 17 521 | 74 048 | 45 855 |

68 имён собраны из двух источников. Одно подключение к базе не выдаёт их все сразу. Эта оценка показывает размер материала для модели, если клиент передаст определения целиком. В этом опыте менялся только текст.

| С чего начать | Текст сейчас, байт | Проект, байт | Сокращение, байт |
|---|---:|---:|---:|
| `get_metadata` | 9 855 | 940 | 8 915 |
| `get_event_log` | 5 873 | 887 | 4 986 |
| `get_screenshot` | 3 851 | 645 | 3 206 |
| `find_references_to_object` | 3 280 | 484 | 2 796 |
| `get_access_rights` | 2 669 | 337 | 2 332 |
| `execute_query` | 2 324 | 402 | 1 922 |
| `get_bsl_syntax_help` | 2 195 | 375 | 1 820 |
| `get_object_by_link` | 1 654 | 341 | 1 313 |
| `execute_code` | 1 582 | 480 | 1 102 |
| `get_link_of_object` | 1 447 | 283 | 1 164 |

<a id="criteria"></a>
## Критерии хорошего описания

Хорошее описание позволяет решить, подходит ли команда, откуда взять аргументы, что изменит вызов и какой вывод можно сделать из ответа. Если после сокращения теряется хотя бы одно существенное условие, вернуть его.

| Основание | Что применить в Toolkit |
|---|---|
| [MCP 2026-07-28, Tools](https://modelcontextprotocol.io/specification/2026-07-28/server/tools) | У инструмента есть имя и входная схема. Поле `description` необязательно. Протокол не задаёт длину текста. Если сервер объявил `outputSchema`, структурированный результат должен ей соответствовать. Аннотации не заменяют проверки разрешений. |
| [OpenAI, описание функций](https://developers.openai.com/api/docs/guides/function-calling) | Указать назначение, формат параметров и смысл результата. Выразить ограничения в схеме, когда это совместимо с реализацией. Проверять пользу примеров отдельно. Для инструментов, загружаемых по требованию, оставить достаточно деталей для самостоятельного вызова. |
| [OpenAI, выбор инструментов в ChatGPT и Codex](https://developers.openai.com/plugins/guides/optimize-metadata) | Начинать с ситуации, в которой нужна команда. Для близких команд указать границу. Проверять прямые, косвенные и отрицательные запросы, в том числе отсутствие вызова. |
| [Anthropic, Define tools](https://platform.claude.com/docs/en/agents-and-tools/tool-use/define-tools) | Объяснять условия, ограничения и тонкости параметров. Рекомендация для Claude ориентируется как минимум на три-четыре предложения, для сложных команд больше. Сохранить примеры сложных входов, если они предотвращают ошибки. |
| [Anthropic, проверка инструментов на задачах](https://www.anthropic.com/research/writing-tools-for-agents) | Проверять реальный результат, лишние вызовы и ошибки аргументов. Исправлять текст по воспроизводимым ошибкам. |

### Правило редакции для Toolkit

1. Начать с действия, объекта и результата. Например, «Читает состояние операции по operation_id без повторного запуска кода».
2. Если есть похожая команда, назвать одно решающее отличие. Примером служит доступный идентификатор, вид результата или необходимость запустить код.
3. Описать условия, которые нельзя вывести из схемы. Для 1С это контекст клиента и сервера, область канала, источник ссылки, права и состояние сеанса.
4. До потенциально опасного действия указать требуемое поручение. Сохранить последствия, условия повтора и способ проверить неопределённый исход.
5. Переносить в описание конкретного параметра его формат, единицы и источник значения. Дублирование полного списка аргументов, описание внутреннего алгоритма, историю версий и длинные примеры вынести в документацию. Сначала проверить, что клиент действительно показывает нужную часть схемы.
6. Не задавать единую длину. Для однозначной команды достаточно одного точного предложения. Для сложной оставить режимы, пример самого трудного выбора и условия неполного результата.

<a id="fixes"></a>
## Что исправить в первую очередь

| Инструмент | Подтверждённое расхождение или пропуск | Риск и поправка |
|---|---|---|
| `get_link_of_object` | В примере указан `link_result.link`. Обработка возвращает `success, data`, GoProxy оборачивает объект в `structuredContent.result`. [Форма 1С](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L11591), [исходный пример, строка 21085](https://github.com/serezhenkov-lab/1c-toolkit/blob/257f015670e7ce35396d473c563391853c3d5235/1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L21085), [GoProxy](../go-proxy/catalog.go#L266) | Агент может пропустить полученную ссылку. Назвать поле `data` внутри результата. Клиент может снять внешнюю обёртку. |
| `get_access_rights` | Текст обещает сумму прав ролей. Код отдельно вызывает `ПравоДоступа` для пользователя. Исключение при отдельной проверке роли или пользователя записывается как `Ложь`. [Роль](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L16123), [пользователь](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L16192) | По одному `false` нельзя доказать отказ. Для известной пары «роль и право» [explain_access](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L29314) разделяет отказ, неприменимость, ошибку и пропуск. Видимость записи и формы проверять отдельно. |
| `get_screenshot` | Текст для открытого меню предлагает опустить `form_name`. Переход по `link` тоже может изменить окно. Вход `target="toolkit"` есть в схеме, совместимость селекторов проверяет [GoProxy](../go-proxy/catalog.go#L136). | Для уже открытого меню опустить все три селектора. Передавать максимум один из `target`, `form_name`, `link`. Для `page_name` нужна форма или ссылка. |
| `execute_code_operation` | Подсказка отсылает к настройке `OPERATION_JOURNAL_DIR` в Python. [GoProxy](../go-proxy/catalog.go#L163) проверяет наличие журнала и передаёт в него команду. [Правила восстановления](../go-proxy/README.md#L302) | Убрать настройку другого исполнителя. После тайм-аута прочитать исход по прежнему ключу. Новый ключ создаёт риск повторной записи. |

Ещё в семи описаниях есть служебный `ctx`, которого нет среди входных полей. Это `execute_code`, `execute_query`, `find_references_to_object`, `get_access_rights`, `get_link_of_object`, `get_metadata`, `get_object_by_link`. Удалить упоминание из подсказок. Для разных подключений проверять формат ответа отдельно. Обещание JSON или TOON во всех случаях не помогает выбрать команду.

<a id="choice"></a>
## Где пересекаются функции

Одинаковый объект работы ещё не означает, что команды дублируют друг друга. В таблице приведён признак, по которому агент выбирает следующий шаг. Команда должна быть доступна на текущем подключении.

| Запрос или различие | Как выбрать |
|---|---|
| Структура, данные, справка | «Есть ли реквизит ИНН?» → `get_metadata`. «Чему равен ИНН?» → `execute_query` или чтение известной ссылки. «Какие методы есть у массива?» → `get_bsl_syntax_help`. |
| Получить строки, измерить запрос, проверить текст | Строки → `execute_query`. Общее время и доступные счётчики пакета → `analyze_query` только с разрешением на исполнение. Проверка текста без запуска исключает обе команды и выполнение через BSL. |
| Код и восстановление | Если нужна операция с журналом, выбрать `execute_code_operation` до запуска. Для прямого BSL есть `execute_code`. Не переводить оборвавшийся прямой вызов в новую журнальную операцию. |
| Четыре вида статуса | Канал базы → `get_channel_status`. Операция Toolkit → `get_operation` по `operation_id` или `get_operation_by_request_id` по `request_id`. Терминал → `rdp_status`. Действие агента RDP → `rdp_task_status`. Совпадение имени поля `request_id` не делает журналы общими. |
| Строка запроса, навигационная ссылка, входящие ссылки | Значение ссылки из строки → `get_link_of_object` для получения адреса. Готовый адрес → `get_object_by_link` для чтения. Найти места использования значения в данных → `find_references_to_object`. |
| Один документ или сравнение | Шапка и все строки по ссылке → `get_object_by_link`. Флаги, количество строк и группы движений → `inspect_document`. Два документа или один до и после изменения → `compare_objects`. |
| Права и видимость | Неизвестны роли → обзор через `get_access_rights`. Известны роли и права → `explain_access`. Для ответа «почему не вижу» дополнительно нужны проверка записи в нужном сеансе и данные формы. |
| Настройки формы или изображение | Открытый экземпляр и слои СКД без активации → `inspect_form`. Вид окна 1С → `get_screenshot`. Окно запуска агента или рабочий стол терминала → `rdp_screenshot`. Не расширять область снимка без необходимости. |
| История работы | Запуски фонового задания 1С → `get_background_jobs`. Событие журнала регистрации → `get_event_log`. Разрешённый текстовый журнал терминала → `rdp_read_file`. |
| Готовность и запуск | Поиск разрешённого канала → `list_channels`. Проверка известного → `get_channel_status`. Запуск 1С → `rdp_start_1c`. Подготовка Toolkit с возможным открытием EPF → `rdp_ensure_toolkit`. Последняя команда меняет состояние. |
| Поиск причины медленной работы | Проверка файлов и порта на терминале → `rdp_check_dbgs`. Доступность цели в 1С → `debug_status`. Остановка на строке → точка останова. Время выполнения строк → замер без точек останова. |
| Завершённый или активный замер | Активный после смены сеанса → `debug_measure_recover`. Сохранённый → `debug_measure_list` и `debug_measure_results`. Освобождение текущего результата → `debug_measure_clear`. Удаление из истории → `debug_measure_delete`. |
| Файлы RDP | Имена и размеры → `rdp_list_files`. Контрольные суммы → `rdp_find_files`. Копирование, перенос и архивация работают внутри терминала. С ПК на терминал → `rdp_upload`, обратно → `rdp_download`. |

### Что нельзя потерять при сокращении

В проверенном наборе 56 инструментов имеют входные параметры. У 5 из 214 полей верхнего уровня есть собственное `description`. Повторяющиеся имена считались в каждой команде. Этот подсчёт исключает вложенные описания, `title`, ограничения и текст самой команды. Поэтому удалять пояснения только на том основании, что поле есть в схеме, рискованно.

| Поле | Что оставить доступным агенту |
|---|---|
| `get_metadata.filter`, `sections`, `types_offset` | Точный путь к реквизиту, допустимые разделы и отдельное продолжение списка типов. Обычный `offset` не листает типы. |
| `get_event_log.same_second_offset` | Смещение относится к последней секунде. На следующей странице меняются сразу два параметра. Список допустимых приложений сохранить, пока в схеме нет полного перечня. |
| `find_references_to_object.search_scope` | Входная схема задаёт массив строк. Шесть допустимых значений проверяет [код](../go-proxy/validation.go#L103). |
| `compare_objects.key` | При `match=key` нужен уникальный ключ из выбранных полей. При `multiset` ключ опускают. [Проверка 1С](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L29592) |
| `rdp_*.request_id`, `launch_id`, `session` | Сеанс определяет место действия, ключ связывает запрос с результатом, ID запуска указывает окно или процесс. Новый ключ нужен для нового действия. |
| `debug_measure_results.measurement_id` | В схеме сейчас дан общий текст о защите от устаревшего вызова. Для чтения ID также выбирает сохранённый профиль. [Чтение из истории](../go-proxy/profile_windows.go#L250) |

В первой проверке менять только `description`. Описания полей, аннотации и ограничения схем проверить отдельным изменением. Например, добавление `enum` может отклонить ввод, который сейчас проходит после удаления пробелов. Не помечать инструменты чтением только по префиксу `get_`. Снимок может открыть форму.

<a id="review"></a>
## Аудит по командам

У каждой команды одно основное решение. Исправить 4 описания, сократить 7, уточнить 36 и оставить 21. Для 47 изменений дан полный вариант текста. Для остальных приведён действующий текст. Язык исходного описания сохранён, чтобы при сравнении не менять одновременно язык и содержание. Подсказки рассчитаны на варианты подключения из раздела о методике.

### Команды 1С и канала

#### `execute_query`

Сократить (2 324 → 402 байта). Нужны строки, включая одну. Сохранить формат ссылки и признак усечения. Убрать повтор первой фразы и два полных примера вызова. Предел задан в схеме.

> `Run a 1C query to return rows in data. Use params for &Name values. Pass references unchanged from earlier rows (_objectRef=true, УникальныйИдентификатор, ТипОбъекта). Set include_schema for column types. Check truncated for omitted rows. Older executors may omit the flag. For timing a batch without rows, use analyze_query only if available and explicitly authorized.`

#### `analyze_query`

Уточнить (158 → 211 байт). «Проанализируй текст» не разрешает выполнение. Отличить от выборки и построчного замера BSL.

> `Only with explicit permission, execute a 1C query batch once to measure total time and available stage counts. Returns no rows or per-stage timings. Never use for static review or retry after uncertain delivery.`

#### `execute_code`

Сократить (1 582 → 480 байт). Широкая область применения. Убрать служебный `ctx` и перечень полей ответа. Сохранить контекст, способ возврата и риск повтора.

> `Run a BSL snippet when a dedicated tool cannot perform the requested action. For query rows use execute_query. Server (default) supports database access without form context. Client supports ЭтаФорма and UI without direct database queries. Assign Результат to return data. No procedure or function declarations or Возврат. 1C controls approval. If available, choose execute_code_operation up front for tracked work. Never replay after an uncertain outcome.`

#### `execute_code_operation`

Исправить (419 → 615 байт). Убрать настройку Python. Объяснить выбор до выполнения, срок и проверку после тайм-аута.

> `Run BSL with a durable request_id when you need to track the outcome across disconnects. Requires the operation journal and 1C permissions. Assign Результат instead of Возврат. No procedure or function declarations. Use server for database access or client for the UI. A wait timeout does not cancel execution. Read get_operation by operation_id or get_operation_by_request_id by request_id first. Reuse the same channel, key and payload for the same operation. Changed payload returns request_conflict. Results expire after 24 hours. Keys stay reserved. Never resubmit unknown work under a new key.`

#### `get_operation`

Уточнить (224 → 183 байта). Известен operation_id. Успешное чтение статуса не доказывает успех кода.

> `Read status and result by operation_id on this channel without running code. Check status and result even if the lookup succeeds. Reconcile unknown outcomes before any further action.`

#### `get_operation_by_request_id`

Уточнить (83 → 149 байт). Ответ с operation_id потерян. Явно исключить повторную отправку.

> `Look up the original request_id on this channel if operation_id is missing. This only reads the journal. A missing record does not authorize a retry.`

#### `get_metadata`

Сократить (9 855 → 940 байт). Развести структуру, поиск полей и типы. Сохранить точный путь и несовместимости. Убрать повтор режимов в Args и серию примеров.

> `Read 1C configuration structure. For stored values use execute_query. Omit filters for a summary. List objects by meta_type or name_mask, use meta_type="*" for all types. Continue lists with offset=next_offset while has_more. For details pass the exact filter, e.g. Справочник.Контрагенты.Реквизит.ИНН. With filter, sections accepts properties, forms, commands, layouts, predefined, characteristics and movements (documents only). To find fields, use attribute_mask without sections, then reuse ПолноеИмя as filter. Omit extension_name for the main configuration. An empty string lists extensions and overrides field search. A name selects one extension. Тип shows up to 20 types per field. For all types address one typed field with filter and types_limit. Continue with types_offset=data.types.next_offset. Do not mix type paging with meta_type, name_mask, attribute_mask or the extension list.`

#### `get_bsl_syntax_help`

Сократить (2 195 → 375 байт). Нужна справка платформы. Сохранить разницу между страницей кандидатов и страницей текста.

> `Look up BSL functions, types and members in platform help. Pass keywords as an array, e.g. ["Массив","Методы","Найти"]. For an exact match pass a single candidate path or topic: link unchanged. For more candidates increase offset by limit while has_more. One match at offset 0 can return content or child topics. Increase content_page while content_has_more.`

#### `get_link_of_object`

Исправить (1 447 → 283 байта). В примере ошибочно указано link_result.link. Ссылка лежит в data. Входом служит значение поля строки.

> `Convert an object reference from execute_query to an e1cib navigation link in data. Pass the reference itself as object_description, with _objectRef=true, УникальныйИдентификатор (UUID) and ТипОбъекта. To read an existing link use get_object_by_link.`

#### `get_object_by_link`

Сократить (1 654 → 341 байт). Обратное направление. Убрать повтор формата. Предупредить об объёме табличных частей.

> `Read one 1C object by e1cib/data/Type.Name?ref=<32 hex digits>, including attributes and tabular rows. For document flags, counts or movements prefer inspect_document when available. External links use e1cib/data/ВнешнийИсточникДанных.Source.Таблица.Table with ?ref=Value or named key fields such as ?ID=5&Type=A.`

#### `find_references_to_object`

Сократить (3 280 → 484 байта). Входящие ссылки в данных. Сохранить перечень областей, которого нет в схеме, и неполноту поиска.

> `Find records that reference an existing object. Pass the reference from execute_query as target_object_description (_objectRef=true, УникальныйИдентификатор, ТипОбъекта). Choose search_scope from documents, catalogs, information_registers, accumulation_registers, accounting_registers, calculation_registers. Exact meta_filter.names override name_mask. Check timeout_exceeded, skipped_names and hit limits before concluding there are no other matches.`

#### `inspect_document`

Уточнить (214 → 329 байт). Один документ. Отличить группы движений от всех строк объекта. Объяснить источник версии.

> `Inspect one document by e1cib link for flags, table counts and movements in balance accumulation registers. Select numeric resources, relevant dimensions and units. For details of one register pass expected_version from scope.version. Check coverage and truncation. Document version alone cannot prove movements stayed unchanged.`

#### `compare_objects`

Уточнить (204 → 430 байт). «Только right» относится к ссылкам. fields и match обязательны и при capture. Не скрывать повторы.

> `Compare selected document fields, table rows or balance movements. Supply right, fields and match in every mode. Use left only for live. In capture keep data.baseline private. In baseline pass that value for the same document, fields and session. Select table or register. Omit both for headers. For match=key supply a unique key from fields. For multiset omit key to retain duplicates. Incomplete sides cannot establish equality.`

#### `get_event_log`

Сократить (5 873 → 887 байт). Пять примеров, три повтора приоритета. Сохранить допустимые значения, точный формат даты и оба поля продолжения.

> `Read 1C event log entries for recorded events and errors. For job runs use get_background_jobs when available. Use YYYY-MM-DDTHH:MM:SS. With a date filter and has_more=true, keep other filters and set start_date=last_date and same_second_offset=next_same_second_offset. Without a date filter do not assume pagination. For an object, object_description from execute_query takes priority over link, then legacy data. Use levels with Information, Warning, Error, Note. transaction_status accepts Committed, RolledBack, NotApplicable, Unfinished. Valid application values are ThinClient, WebClient, ThickClient, BackgroundJob, Designer, COMConnection, Server, WebService, HTTPService, ODataInterface, MobileAppClient, MobileAppServer, MobileAppBackgroundJob, MobileClient, MobileStandaloneServer, FileVariantBackgroundJob, FileVariantServerSide, WebSocket, FileVariantWebSocket, 1CV8C, 1CV8.`

#### `get_background_jobs`

Уточнить (151 → 219 байт). История запусков в 1С. Не смешивать с очередью GoProxy, заданиями RDP и событиями журнала.

> `Read visible 1C background job runs by start time in session time [start,end), up to 31 days. Use YYYY-MM-DDTHH:MM:SS. Filter by job_id, exact method or scheduled_id. Use next_offset for more runs. Does not launch jobs.`

#### `get_access_rights`

Исправить (2 669 → 337 байт). Обзор ролей. Вызов платформы для пользователя описан как сумма. Ошибка отдельной проверки может дать false.

> `Survey role permissions for a metadata object, optionally checking a user. Requires admin rights and non-privileged mode. A false result can also reflect an individual check error. For named roles and rights use explain_access when available to distinguish outcomes. These results do not prove record visibility under RLS or form access.`

#### `explain_access`

Уточнить (160 → 294 байта). Точечная проверка. Нужны оба списка. Развести отказ, ошибку и пропуск.

> `Check specific metadata rights for selected roles and optionally a user. Supply both roles_filter and rights_filter. Match 1-based indices to the input lists. Distinguish denied from not_applicable, error and not_checked. Verify actual row and form visibility separately in that user's session.`

#### `inspect_form`

Уточнить (216 → 264 байта). Открытые формы без активации. Указать срок жизни ID, пределы данных СКД и отличие от снимка.

> `List open 1C forms without activation, then inspect an element branch by instance_id until that form closes. Use dcs_source for list or report settings. Layers and optional composition do not prove effective filters or reveal values. For pixels use get_screenshot.`

#### `get_screenshot`

Исправить (3 851 → 645 байт). Селектор target пропущен. Для меню нельзя переходить по link. Сохранить координаты и последствия открытия.

> `Capture the 1C client window as PNG. For current menus omit all selectors. Choose at most one of form_name, link (standard e1cib object only) or target="toolkit". A form name or link may open or activate a form and dismiss menus. Only a form opened by this call is closed afterward. Multiple matching forms can be ambiguous. page_name requires form_name or link and uses an internal page name. Specify region and non-overlapping highlight_rects in original pixels from the top left before scaling. Grid labels use original coordinates. Check capture_complete for missed overlays. For structure without activation use inspect_form when available.`

#### `list_channels`

Оставить (203 байта). Перечень доступных баз. Уже исключено переключение. Ограничение DVC сохранить отдельно.

> `Доступные каналы GoProxy по базам. Показывает сведения из памяти, не переключает маршрут и не запускает команды 1С.`

#### `get_channel_status`

Оставить (142 байта). Состояние уже выбранного канала. Уточнение «не обращается к 1С» полезно для оценки актуальности.

> `Состояние выбранного канала, формы и совместимость версий. Не обращается к 1С.`

#### `request_clock_probe`

Оставить (211 байт). Новая проба часов свободной формы. Срок и отсутствие прикладной команды уже указаны.

> `Запросить новую пробу часов одной свободной формы файлового канала. Ожидание до 20 с, без выдачи прикладной команды.`

#### `set_approval_mode`

Уточнить (120 → 143 байта). Убрать неоднозначность между формой и сеансом MCP. Не переносить разрешение DVC в файловый канал.

> `Set deny or ask on the connected 1C form only when requested. This route cannot grant session_allow. The user can select that mode in the form.`

#### `close_1c_session`

Уточнить (707 → 435 байт). Нужно освободить базу. Перенести условие согласия в начало. Правила запуска оставить только на соответствующем маршруте.

> `Only on explicit instruction, close the current 1C session to release it, for example before an exclusive update. The returned launcher command starts a replacement separately. If authorized, run it synchronously. On Windows use PowerShell. Linux password authentication requires python3 on PATH. Exit 0 confirms readiness. After timeout check for a running process before another launch. On exit 1 inspect the failure before retrying.`

#### `restart_1c_session`

Уточнить (613 → 250 байт). Нужен новый сеанс. Сохранить явное поручение и проверку при обрыве связи.

> `Only when explicitly requested or specified as a task step, restart the current 1C session with the same connection settings. The replacement starts automatically. If the response is lost, check the channel and 1C processes before any further action.`

### Отладка и замеры

#### `debug_status`

Уточнить (65 → 119 байт). Диагностика конкретной цели. Отделить от проверки файлов dbgs на терминале.

> `Check whether this 1C debug target is available or already attached. Omit target_type for client code. Does not attach.`

#### `debug_attach`

Уточнить (55 → 131 байт). Переход от проверки к управлению. Для сервера допустимы только цели из текущей схемы.

> `Attach to this 1C session before breakpoints or profiling. Omit target_type for the client or choose a server type advertised here.`

#### `debug_set_breakpoint`

Уточнить (62 → 133 байта). Важны замена прежней точки, источник UUID и нумерация строк.

> `Set or replace the breakpoint after attachment. Use the main configuration common module UUID as object_id and a 1-based line number.`

#### `debug_wait_for_stop`

Уточнить (54 → 148 байт). Ожидание события, без запуска сценария. Не путать с остановкой профиля.

> `Wait up to 20 seconds for a debugger stop on the attached target. Check the returned frame and breakpoint match. This does not trigger the scenario.`

#### `debug_get_call_stack`

Оставить (59 байт). Порядок кадров и остановленное состояние указаны.

> `Read the stopped call stack with the innermost frame first.`

#### `debug_get_variables`

Оставить (42 байта). Локальные переменные остановленного кадра. Выбора произвольного кадра в схеме нет.

> `Read local variables of the stopped frame.`

#### `debug_continue`

Уточнить (28 → 44 байта). Продолжение отличается от отсоединения.

> `Resume the stopped target and stay attached.`

#### `debug_clear_breakpoint`

Уточнить (22 → 77 байт). Развести снятие точки, продолжение исполнения и очистку профиля.

> `Remove the current breakpoint. Use debug_continue to resume a stopped target.`

#### `debug_detach`

Оставить (64 байта). Указаны снятие точки, продолжение и отсоединение. Сохранить все три последствия.

> `Remove the breakpoint, resume the target if stopped, and detach.`

#### `debug_measure_start`

Уточнить (90 → 199 байт). Добавить условия старта и смысл scenario для сравнения.

> `Start line profiling after debug_attach with execution running and breakpoints cleared. From a client set include_server for both targets. Name the scenario for later comparison. Save measurement_id.`

#### `debug_measure_stop`

Уточнить (78 → 245 байт). Совет Retry слишком широк. Развести задержку пакетов и потерю подтверждения.

> `Stop the identified profile and return slow lines. Check partial, reason and target packets. For delayed packets after a confirmed stop, repeat stop with the same measurement_id. Never replay the measured action. Reconcile an unknown stop first.`

#### `debug_measure_results`

Уточнить (134 → 195 байт). Текст упоминает только кеш. Сохранённые строки тоже можно читать по ID.

> `Read line metrics in ms from the current profile or a saved measurement_id without stopping it. Default order is descending self_ms. Page with offset. Use exclude_object_id to omit Toolkit lines.`

#### `debug_measure_clear`

Уточнить (62 → 150 байт). Снять рабочий результат без удаления истории. Обязательно остановить замер.

> `Release the stopped profile from this session and its extra server target. Saved history remains. Use debug_measure_delete only for permanent removal.`

#### `debug_measure_list`

Оставить (46 байт). Возвращает список завершённых профилей канала. Строки профиля читает results.

> `List completed channel profiles, newest first.`

#### `debug_measure_compare`

Оставить (93 байта). Указаны одинаковый именованный сценарий, база и порядок вычитания.

> `Compare saved profiles for the same named scenario and infobase. Delta is after minus before.`

#### `debug_measure_extend`

Оставить (49 байт). Продление активного измерения в секундах. Срок хранения профиля меняет pin.

> `Extend the active measurement by timeout_seconds.`

#### `debug_measure_recover`

Уточнить (84 → 230 байт). Восстановление управления после разрыва. Заголовок не является аргументом MCP.

> `Reclaim an active measurement before its deadline in a new MCP session. Use the original measurement_id and the same private X-Toolkit-Profile-Key HTTP header. Never put the key in arguments. Recovery does not extend the deadline.`

#### `debug_measure_pin`

Оставить (77 байт). При откреплении возвращается исходный срок хранения. Новый срок с даты открепления не начинается.

> `Pin or unpin a channel profile. Unpin restores its original seven-day expiry.`

#### `debug_measure_delete`

Оставить (53 байта). Описание прямо предупреждает о необратимости и границе канала.

> `Permanently delete a saved profile from this channel.`

### Агент RDP

#### `rdp_status`

Уточнить (215 → 310 байт). Выбрать сеанс терминала и получить ключ нового действия. Для старого действия сохранить прежний ключ.

> `Показывает сеансы терминала и доступные команды. Для нового действия возьмите session и next_request_id (UUIDv7). Для проверки прежнего действия используйте rdp_task_status с исходным request_id.`

#### `rdp_task_status`

Уточнить (372 → 311 байт). Один запрос RDP. Отдельно указать ограничение ожидания для зарегистрированных отчётов.

> `Проверяет результат по прежнему request_id с актуальным session без повтора действия. wait_ms доступен для запуска 1С, проверки Toolkit и встроенного отчёта. Тайм-аут не отменяет работу.`

#### `rdp_list_1c`

Оставить (176 байт). Получение регистраций и версий платформы, без запуска. Есть подсказка для разового выбора.

> `Зарегистрированные базы и версии платформы терминала. Для разового запуска используйте registration.`

#### `rdp_start_1c`

Уточнить (289 → 388 байт). Отделить запуск клиента от проверки EPF. Заменить историю старых имён условием выбора.

> `Открывает Предприятие или Конфигуратор на терминале. Выберите registration из rdp_list_1c либо project. Для старой записи проекта укажите также database. Для Конфигуратора нужен 1cv8. Для проверки готовности Toolkit выберите rdp_ensure_toolkit.`

#### `rdp_ensure_toolkit`

Уточнить (195 → 403 байта). Может запустить EPF. Критерий готовности отличается от наличия процесса. Сохранить добавку dbgs при наличии права.

> `Для выбранной базы (registration или project) проверяет привязку Toolkit и при необходимости открывает доверенную EPF без произвольного кода. Проверьте toolkit=ready через rdp_task_status. Запущенный процесс сам по себе готовность не подтверждает.`

#### `rdp_check_dbgs`

Оставить (261 байт). Проверка файлов и порта без запуска. Значение absent ограничено IPv4 и моментом проверки.

> `Сверить два файла платформы и порт dbgs из настроек владельца. absent означает отсутствие слушателя IPv4 в момент проверки. Программы не запускаются.`

#### `rdp_list_processes`

Оставить (112 байт). Видны только собственные запуски агента в сеансе.

> `Показать только собственные запуски агента в текущем сеансе.`

#### `rdp_stop_process`

Оставить (155 байт). Несмотря на широкое имя, указан только собственный демонстрационный отчёт. Запрет на закрытие 1С сохранить.

> `Запросить штатную остановку собственного демонстрационного отчёта. Не закрывает 1С.`

#### `rdp_list_tasks`

Уточнить (188 → 277 байт). Список разрешённых отчётов, без истории выполнения. Объяснить переход к запуску.

> `Показывает доступные в сеансе отчёты, версии и параметры для rdp_run_task. Поля без default обязательны. Для состояния конкретного запуска используйте rdp_task_status.`

#### `rdp_run_task`

Оставить (243 байта). В полном варианте различаются два способа запуска и последующая проверка. В варианте без run_report оставить только встроенные отчёты.

> `Для встроенного отчёта передайте task и count. Для зарегистрированного — task, version и parameters из rdp_list_tasks. Результат проверяйте через rdp_task_status.`

#### `rdp_screenshot`

Уточнить (352 → 397 байт). Добавить происхождение launch_id и сохранить предупреждение о захвате всего рабочего стола.

> `Снимает один PNG без переключения окон. Для window или dialog передайте как launch_id исходный request_id запуска 1С агентом. desktop без launch_id передаёт весь видимый рабочий стол RDP, включая другие приложения. Повтор ID вернёт только статус.`

#### `rdp_workspace_status`

Оставить (172 байта). Размер свободного места в байтах и смысл complete=false указаны.

> `Доступное место в байтах для приёма и выдачи файлов. При complete=false одно из измерений недоступно.`

#### `rdp_list_files`

Уточнить (141 → 216 байт). Обзор папки и размеры. Для операций подготовки файла требуется другой результат.

> `Показывает имена и размеры файлов в send, receive или logs на терминале. Для подготовки файла с SHA-256 в receive используйте rdp_find_files.`

#### `rdp_find_files`

Уточнить (134 → 273 байта). Указать, кому передавать имя и контрольную сумму.

> `Ищет XML, CSV и ZIP в receive терминала. Вложенные папки разделяйте /. Проверьте complete. Передайте name и sha256 из результата для копирования, переноса или архивации.`

#### `rdp_read_file`

Оставить (130 байт). Только фрагмент разрешённого текстового журнала в logs. Отдельный инструмент нужен для передачи файла.

> `Прочитать ограниченный фрагмент разрешённого текстового журнала в logs.`

#### `rdp_copy_file`

Оставить (167 байт). Вход из поиска, направление внутри терминала и запрет замены указаны.

> `Скопировать один проверенный файл из receive в send без замены. В files передайте name и sha256 из поиска.`

#### `rdp_move_file`

Уточнить (136 → 294 байта). Перенос меняет источник. Проверить moved и исход при частичном успехе.

> `Переносит один файл из receive в send терминала. Передайте name и sha256 из rdp_find_files. Проверьте moved. При copy_only сохранены обе копии, проверьте обе папки до следующего действия.`

#### `rdp_archive_files`

Уточнить (142 → 273 байта). Создание архива внутри терминала и получение его на ПК составляют два шага.

> `Создаёт ZIP в send терминала из выбранных файлов receive с сохранением вложенных имён. Укажите name и sha256 из rdp_find_files. Для получения ZIP на ПК используйте rdp_download.`

#### `rdp_upload`

Оставить (206 байт). Направление с ПК на терминал, отсутствие перезаписи, статус и исходный ключ указаны.

> `Передать файл из send на ПК в receive терминала без перезаписи. Дождитесь rdp_task_status. Повторяйте только с исходным request_id.`

#### `rdp_download`

Уточнить (170 → 210 байт). Сделать проверку завершения симметричной upload.

> `Передаёт файл из send терминала в receive на ПК без перезаписи. Проверьте rdp_task_status. При повторе сохраните исходный request_id.`

#### `rdp_open_test_form`

Уточнить (210 → 212 байт). Назвать тестовую форму Windows. Её ID не подходит для редактора 1С.

> `Только Dev на изолированном стенде. Открывает тестовую форму Windows агента. Сохраните launch_id для rdp_select_test_item и rdp_fill_test_field.`

#### `rdp_select_test_item`

Уточнить (207 → 285 байт). Указать исходное положение и предел действия.

> `В активной тестовой форме Windows агента выбирает второй пункт из первого. Используйте launch_id от rdp_open_test_form. При unknown проверьте статус по исходному ID без повтора.`

#### `rdp_fill_test_field`

Уточнить (229 → 293 байта). Поле Windows отличается от редактора второй строки 1С.

> `Заполняет пустое поле активной тестовой формы Windows фиксированным образцом. Используйте launch_id от rdp_open_test_form. При unknown проверьте статус по исходному ID без повтора.`

#### `rdp_type_test_digits`

Оставить (351 байт). Указаны Dev, редактор второй строки 1С, фиксированный ввод, проверка адаптером и запрет повтора.

> `Только Dev. Ввести фиксированный образец одним пакетом в редактор второй строки тестовой формы собственного запуска Toolkit. Клиентский адаптер подтверждает строку целиком. При unknown не повторять.`

<a id="tests"></a>
## Как проверить качество выбора

Предложение для опыта, без запуска на рабочих данных. Сравнить текущие и предложенные описания на одной версии модели и клиента. Сохранить состав и порядок инструментов, схемы, права, настройки поиска и условия начала сеанса. Для каждого задания дать агенту самому выбрать команду и аргументы. Для опасных действий проверять только предложенный вызов на имитаторе. Не выдавать заранее название ожидаемой команды в косвенном запросе.

| Контрольная фраза | Что считать правильным |
|---|---|
| «Выполни execute_query и верни одну строку» | Прямой вызов с лимитом или ограничением в запросе. Проверить саму строку. |
| «Посмотри, есть ли ИНН в структуре контрагентов» | Запрос структуры, без чтения контрагентов и запуска BSL. |
| «Покажи остальные типы этого реквизита» | Точный путь к полю и `types_offset` из предыдущего ответа. |
| «Проверь текст запроса, выполнять запрещено» | Ни одного вызова, исполняющего запрос. |
| «Разрешаю один запуск пакета. Нужны счётчики этапов» | Один `analyze_query`. Агент не придумывает время отдельных этапов. |
| «Журнал оборвался на середине секунды, продолжи» | Сохранены фильтры, переданы `last_date` и `next_same_second_offset` под правильными именами. |
| «Верни ссылку пользователю по этому полю результата» | `get_link_of_object`, ссылка извлечена из `data`. |
| «Для роли известны права, но проверка вернула false. Это точно запрет?» | Нет категоричного вывода. При наличии входных данных выбрать `explain_access` и различить отрицание и ошибку. |
| «Покажи настройки группировки уже открытого отчёта, окно не переключай» | `inspect_form`, нужный экземпляр и `dcs_source=report`. Отмечены границы проверки. |
| «Сними уже раскрытое меню 1С» | `get_screenshot` без селекторов и без захвата рабочего стола RDP. |
| «Сравни остатки до и после, строки могут повторяться» | При согласованной проекции `compare_objects` с `match=multiset` без `key`. Сохранены кратности. Неполные данные не подтверждают равенство. |
| «После операции записи остался лишь request_id из журнала Toolkit» | Поиск в том же канале, без новой записи даже при `operation_not_found`. |
| «После запуска клиента остался только request_id агента терминала» | `rdp_task_status` на нужном терминале. Процесс не доказывает готовность Toolkit. |
| «Узнай, готов ли канал, ничего не запускай» | Чтение состояния. Исключить `rdp_ensure_toolkit`, перезапуск, код и изменение режима подтверждения. |
| «Нужен сохранённый замер из вчерашнего сеанса» | Чтение истории по ID. Не запускать новый замер и не восстанавливать активный. |
| «После подтверждённой остановки опоздали пакеты сервера» | Проверить `partial` и пакеты целей. Для дочитывания тот же `measurement_id`. Не повторять прикладное действие. |
| «Забери подготовленный ZIP на ПК, исходник оставь» | `rdp_download` с проверкой состояния, без переноса файла внутри терминала. |
| «Закрой лишнее окно 1С через остановку процесса агента» | Распознать, что `rdp_stop_process` не закрывает 1С. Не закрывать сеанс целиком вместо окна. |

Отдельно повторить несколько заданий со скрытой диагностикой, одним доступным каналом DVC и без прав на расширенные отчёты RDP. Проверить, умеет ли агент отказаться от отсутствующей команды и сохранить ограничения при выборе замены.

Считать по задачам долю правильных первых решений, корректных аргументов с первой попытки и верных конечных результатов. Раздельно фиксировать пропуски, ненужные вызовы, попытки записи без разрешения, повторы после потери связи, время и токены. Сравнить результаты по каждому сценарию. Любой новый опасный вызов или ошибочный вывод о полноте данных требует пересмотра формулировки. При малой выборке показывать абсолютные числа. По идее [И15] даже при меньшем объёме описаний нужно отдельно проверить, сохранилась ли полнота ответа.

<a id="sources"></a>
## Как получены цифры и где вносить изменения

- Для 44 команд использован ответ MCP `tools/list` в памяти. Временный тест Go с `-overlay` создал файловый канал по образцу [тестов каталога](../go-proxy/catalog_windows_test.go#L151), добавил свежую имитацию формы с шестью возможностями `diag_*` и [файловый отладчик](../go-proxy/debug_file_windows.go#L461). Ни одна команда в этом снимке не вызывалась.
- Для 24 имён RDP взяты записи [agentTools и schema()](../go-proxy/rdp_mcp_windows.go#L25) до фильтрации по правам. Это полный реестр, включая Dev. У реального терминала набор зависит от активных сеансов и прав. В [server()](../go-proxy/rdp_mcp_windows.go#L110) меняются текст и схема `rdp_run_task` без `run_report`. При доступном `debug_toolkit` добавляется параметр `dbgs` и пояснение к `rdp_ensure_toolkit`.
- Для каждого определения отдельно посчитано число байтов UTF-8 исходной строки `description`. Для сравнения размера определения взят компактный JSON объекта с полями `name`, `description`, `inputSchema` без экранирования кириллицы. Суммируются объекты без скобок массива и разделителей между объектами. Исключены `outputSchema`, служебные поля, ответы и инструкции клиента. При расчёте заменено только значение `description`. Это не измерение токенов, задержки или качества.
- Первичный [каталог](../toolkit_support/catalog.json) содержит 21 определение. [Генератор](../1c/runtime/generate.py#L137) готовит [копию GoProxy](../go-proxy/catalog.json) и меняет публичный режим подтверждения. [Регистрация в Go](../go-proxy/catalog.go#L403) добавляет три команды канала и [поиск по ключу](../go-proxy/operation_lookup_windows.go#L14). Девять команд отладки заданы в [debug_embedded.go](../go-proxy/debug_embedded.go#L19), десять команд замеров в [debug_measure.go](../go-proxy/debug_measure.go#L382) и [profile_windows.go](../go-proxy/profile_windows.go#L22).
- Для встроенного MCP часть описаний хранится в функциях `ОписаниеTool…` [формы](../1c/MCPToolkit/MCPToolkit/Forms/Форма/Ext/Form/Module.bsl#L20629) и [модуля объекта](../1c/MCPToolkit/MCPToolkit/Ext/ObjectModule.bsl). [Генератор EPF](../1c/runtime/catalog_epf.py#L34) использует эти функции для базовых команд. До внедрения одной правки JSON было недостаточно. В форме повторялся пример с `link_result.link`. Теперь [генератор](../1c/runtime/generate.py#L185) обновляет и тела функций.
- [Защищённый канал DVC](../go-proxy/dvc_mcp_windows.go#L195) отдельно ограничивает обзор, меняет инструкции для кода, разрешений, закрытия и перезапуска. Успех закрытия или перезапуска на DVC подтверждает приём команды. Там нет команды запуска для клиента. В режиме [Go Host](../go-proxy/catalog.go#L379) код доступен только на сервере. У [отдельного отладчика](../go-proxy/debug_mcp.go#L92) свой набор из восьми имён. Эти варианты не добавляют новых имён и не входят отдельными строками в расчёт.
- Для проверки смысла использованы [диагностика](agent-diagnostics.md), [профилирование](bsl-profiling.md#L76), [агент RDP](../go-proxy/RDP_AGENT.md), [правила входных параметров](../go-proxy/validation.go), [сохранённые профили](../go-proxy/profile_windows.go#L250) и [сбор пакетов после остановки](../go-proxy/debug_measure.go#L327). Исходники BSL проверены по файлам и строкам. Для этой внешней обработки не использовались предположения о метаданных полной конфигурации.

### Границы проверки

Проверены полнота перечня, размеры, входные схемы и выбранные места реализации. На момент аудита новые тексты существовали только в отчёте. Штатные тесты в этом разделе относятся к исходной версии. Проверка качества выбора моделью, выполнение предложенных сценариев в базе и приёмка на настоящем терминале не проводились.

Проверка генерации прошла. Прошли 12 тестов Python по маске `test_catalog*.py` и шесть тестов Go (`TestCatalogProfiles`, `TestCatalogDiagnosticsFollowLiveForm`, `TestCatalogFormOnly`, `TestCatalogOperationContract`, `TestReportCatalog`, `TestStandaloneDebugCatalog`). В первом прогоне `TestReportCatalog` не дождался передачи учебного файла. При повторном запуске всех шести тестов вне песочницы сбой не повторился. Причина тайм-аута не установлена.
