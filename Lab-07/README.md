# Практична робота № 7

**Тема:** Реалізація міжсервісної взаємодії за протоколом gRPC
**Дисципліна:** Розробка застосувань клієнт-серверної архітектури
**Виконав:** Студент Перебзяк Артем Степанович, КН-41

---

## 1. Мета роботи

- Опанувати концепцію RPC та відмінності gRPC від REST.
- Засвоїти мову Protocol Buffers (proto3) для побудови контрактів.
- Опанувати кодогенерацію `protoc` із плагінами `protoc-gen-go` та `protoc-gen-go-grpc`.
- Реалізувати Unary RPC та Server Streaming RPC.
- Реалізувати Unary Interceptor для автентифікації через Metadata та хронометражу викликів.

## 2. Технічне забезпечення та структура проєкту

- ОС: Windows 10/11
- Visual Studio Code (розширення Go), Go 1.22+, Git, GitHub
- gRPC (`google.golang.org/grpc`), Protocol Buffers, `github.com/google/uuid`

```
Lab-07/
├── proto/
│   ├── media.proto            # контракт
│   ├── media.pb.go            # згенеровано protoc-gen-go
│   └── media_grpc.pb.go       # згенеровано protoc-gen-go-grpc
├── cmd/
│   ├── server/
│   │   ├── main.go            # сервер: SubmitJob, GetJobStatus, TrackProgress
│   │   ├── interceptor.go     # Unary/Stream інтерцептори (auth + логування)
│   │   └── main_test.go       # автотести
│   └── client/main.go         # консольний клієнт
├── go.mod
└── README.md
```

## 3. Хід виконання роботи

### Рівень 1. Базовий

Модуль ініціалізовано командою `go mod init media-service`. Контракт `proto/media.proto` містить `enum MediaFormat`, повідомлення `ProcessMediaRequest`, `JobResponse`, `GetJobStatusRequest`, `JobStatusResponse` та сервіс `MediaService` із методами `SubmitJob` і `GetJobStatus`.

Кодогенерація:

```bash
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       proto/media.proto
```

Сервер (`cmd/server/main.go`) слухає TCP `:50051` (`net.Listen`), структура `server` вбудовує `pb.UnimplementedMediaServiceServer`, завдання зберігаються в `map` під захистом `sync.RWMutex`. `SubmitJob` перевіряє вхідні дані (`InvalidArgument`), генерує UUID, зберігає завдання зі статусом `QUEUED`. `GetJobStatus` повертає `codes.NotFound` через `status.Errorf`, якщо завдання немає.

### Рівень 2. Середній

До контракту додано `ProgressUpdate` і потоковий метод `rpc TrackProgress(GetJobStatusRequest) returns (stream ProgressUpdate)`. Сервер імітує обробку чотирма етапами (25/50/75/100%), на кожному кроці викликає `stream.Send()` і оновлює стан завдання в пам'яті (на 100% статус `COMPLETED`). У циклі `select` відстежується `stream.Context().Done()`: при розриві з'єднання клієнтом обробка зупиняється з кодом `Canceled`.

```go
select {
case <-stream.Context().Done():
	return status.Error(codes.Canceled, "Client canceled tracking")
case <-time.After(stageDelay):
}
```

Клієнт (`cmd/client/main.go`) створює з'єднання через `grpc.NewClient` з `insecure.NewCredentials()`, викликає `SubmitJob`, читає потік у циклі `stream.Recv()` до `io.EOF`, а потім викликає `GetJobStatus`.

### Рівень 3. Поглиблений

Інтерцептор (`cmd/server/interceptor.go`) підключається через `grpc.NewServer(grpc.UnaryInterceptor(...))`:

- читає метадані `metadata.FromIncomingContext` і перевіряє заголовок `x-api-key` (порівняння за постійний час); при помилці повертає `status.Error(codes.Unauthenticated, "Invalid or missing API key")`;
- фіксує час початку (`time.Now()`), адресу клієнта (`peer.FromContext`), метод (`info.FullMethod`) та після виконання виводить структурований лог із тривалістю (`time.Since`).

Додатково (понад вимоги) реалізовано `StreamServerInterceptor` з тією самою перевіркою ключа, щоб потоковий метод `TrackProgress` також був захищений.

Клієнт передає ключ через `metadata.NewOutgoingContext(ctx, metadata.Pairs("x-api-key", ...))`, помилки розбирає через `status.FromError` та `status.Code`, а негативні сценарії (без ключа і з неправильним ключем) демонструють відмову `Unauthenticated`.

## 4. Результати роботи

### 4.1. Вивід клієнта

![Клієнт](screenshots/01-client.png)

### 4.2. Логи сервера (інтерцептор, стрім)

![Сервер](screenshots/02-server-log.png)

Автотести (`go test -race ./...`) перевіряють автентифікацію, `NotFound`, валідацію, завершення потоку та скасування потоку клієнтом; детектор гонитви помилок не виявив.

## 5. Відповіді на контрольні питання

1. **gRPC vs REST over HTTP/1.1.** gRPC працює поверх HTTP/2 (мультиплексування запитів в одному з'єднанні, стиснення заголовків) і використовує бінарний Protobuf; контракт `.proto` строго типізований, з кодогенерацією клієнтів і серверів, підтримує потоки. REST зазвичай використовує текстовий JSON, ресурсну модель (URL + HTTP-методи), контракт описується окремо (OpenAPI), а HTTP/1.1 має блокування черги запитів на з'єднання.

2. **Номери полів.** Номер поля ідентифікує поле в бінарному кодуванні, імена в передачі не беруть участі. Якщо змінити номер або перевикористати його для іншого поля, старі клієнти та збережені дані будуть інтерпретовані неправильно. Тому номери не змінюють, а видалені поля позначають `reserved`.

3. **Скалярні типи vs `enum`.** Скалярні (`string`, `int32`, `bool`...) зберігають довільні значення свого типу; `enum` обмежує значення набором іменованих констант (кодується як ціле). У proto3 перше значення має бути `0`, бо це значення за замовчуванням для відсутнього поля (воно не передається в бінарному вигляді), тому його зазвичай називають `..._UNSPECIFIED`.

4. **Чотири типи RPC.** Unary (запит-відповідь), Server Streaming (один запит, потік відповідей), Client Streaming (потік запитів, одна відповідь), Bidirectional Streaming (потоки в обидва боки). Server Streaming застосовують для прогресу тривалих операцій, підписок на події, вивантаження великих вибірок, трансляції телеметрії.

5. **Помилки в gRPC.** Помилка повертається як `status` з кодом (`NotFound`, `InvalidArgument`, `Unauthenticated`...), повідомленням і за потреби деталями (`errdetails`); код передається в трейлерах HTTP/2 (`grpc-status`, `grpc-message`). Рядки в тілі відповіді не стандартизовані: клієнт не відрізнить помилку від даних, не може уніфіковано обробляти повтори, а інфраструктура (балансувальники, метрики) не бачить статусу.

6. **Metadata.** Це пари ключ-значення з контекстною інформацією про виклик (токени, trace-id), що не належать до тіла повідомлення. Транспортуються як HTTP/2-заголовки (початкові та кінцеві); ключі в нижньому регістрі, службові мають префікс `grpc-`, бінарні значення мають суфікс `-bin`.

7. **Unary Interceptor.** Це функція-обгортка `func(ctx, req, info, handler) (resp, err)`, яка виконується перед обробником. Вона може перевірити контекст (автентифікація), виміряти час, залогувати, змінити контекст і викликати `handler(ctx, req)` або перервати виклик, повернувши помилку. Один раз підключений до `grpc.NewServer`, він діє на всі методи без зміни їхнього коду; кілька можна об'єднати ланцюжком.

8. **`stream.Context().Done()`.** Канал закривається, коли клієнт скасував виклик, закінчився дедлайн або обірвалося з'єднання. Без перевірки сервер продовжував би «обробку» для відсутнього клієнта: горутина та ресурси не звільнялися б (витік), а марна робота навантажувала б сервер.

## 6. Інструкція із запуску та перевірки

```powershell
cd Lab-07
go mod tidy
```

Термінал 1 (сервер):

```powershell
go run ./cmd/server
```

Термінал 2 (клієнт):

```powershell
go run ./cmd/client
```

Тести: `go test -race ./...`

Перегенерація коду з контракту (необов'язково, потрібні `protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`):

```powershell
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/media.proto
```

Ключ автентифікації за замовчуванням `secret-media-token`, змінюється змінною середовища `API_KEY` для сервера.

## 7. Висновок

У роботі реалізовано Media Processing Service на gRPC: контракт Protobuf із кодогенерацією, Unary методи `SubmitJob` і `GetJobStatus`, потоковий `TrackProgress` зі скасуванням за контекстом, перехоплювачі з автентифікацією за `x-api-key` та хронометражем, консольний клієнт із коректною обробкою gRPC-кодів помилок. Автотести з детектором гонитви проходять успішно.
