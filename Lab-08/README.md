# Практична робота № 8

**Тема:** Асинхронна обробка черг та роздача потокового медіа HLS
**Дисципліна:** Розробка застосувань клієнт-серверної архітектури
**Виконав:** Студент Перебзяк Артем Степанович, КН-41

## 1. Мета роботи

- Опанувати асинхронну взаємодію через брокер повідомлень за протоколом AMQP 0-9-1.
- Розгорнути RabbitMQ у Docker Compose.
- Реалізувати Producer та Worker на Go з ручним підтвердженням доставки (Ack/Nack).
- Побудувати пул горутин із обмеженням QoS Prefetch та коректним Graceful Shutdown.
- Налаштувати Dead Letter Exchange для некоректних повідомлень.
- Роздати HLS-потік (`.m3u8` + `.ts`) через HTTP-сервер на Go та відтворити його в браузері.

## 2. Технічне забезпечення та структура проєкту

- ОС: Windows 10/11
- Середовище: Visual Studio Code (розширення Go)
- Go 1.22+, Git, GitHub
- Docker Desktop (RabbitMQ `rabbitmq:3-management`), FFmpeg, браузер, VLC

```text
Lab-08/
├── cmd/
│   ├── producer/main.go    # публікація завдань у чергу
│   ├── worker/main.go      # пул горутин, Ack/Nack, Graceful Shutdown
│   └── server/main.go      # HTTP-сервер: HLS + статика
├── internal/mq/mq.go       # топологія RabbitMQ (черга, DLX, DLQ)
├── model/model.go          # VideoTask
├── static/index.html       # вебплеєр на hls.js
├── hls/                    # playlist.m3u8 та segment_*.ts
├── gen_hls.ps1             # генерація тестового HLS через FFmpeg
├── docker-compose.yml      # RabbitMQ
├── screenshots/            # скриншоти для звіту
└── README.md
```

## 3. Хід виконання роботи

### Рівень 1. Базовий

Ініціалізація проєкту та залежностей:

```bash
go mod init media-pipeline
go get github.com/rabbitmq/amqp091-go github.com/google/uuid
```

Брокер запускається командою `docker compose up -d`; вебпанель доступна на `http://localhost:15672` (guest / guest).

Модель завдання (`model/model.go`):

```go
type VideoTask struct {
	ID         string    `json:"id"`
	Filename   string    `json:"filename"`
	Resolution string    `json:"resolution"`
	CreatedAt  time.Time `json:"created_at"`
}
```

**Producer** підключається через `amqp.Dial`, оголошує стійку чергу `video_tasks`, серіалізує `VideoTask` у JSON і публікує його з `DeliveryMode: amqp.Persistent`. Параметри: `-file`, `-res`, `-count`, `-bad`.

**Worker** оголошує ту саму чергу, відкриває `ch.Consume(..., autoAck=false, ...)`, десеріалізує JSON, логує початок і завершення обробки та надсилає `msg.Ack(false)`.

Оголошення топології винесено в `internal/mq`, щоб Producer і Worker використовували однакові параметри черги (інакше RabbitMQ повертає `PRECONDITION_FAILED`).

### Рівень 2. Ключовий

**Пул обробників.** `ch.Qos(3, 0, false)` обмежує кількість непідтверджених повідомлень; запускаються 3 горутини, що читають із спільного каналу доставки `msgs`, імітують обробку через `time.Sleep(1 * time.Second)` і підтверджують `Ack`.

**Graceful Shutdown.** `signal.NotifyContext(os.Interrupt, syscall.SIGTERM)`; при сигналі викликається `ch.Cancel(...)` (нові повідомлення не надходять), а `sync.WaitGroup` дочікується завершення активних горутин. Необроблені, але не підтверджені повідомлення повертаються в чергу.

**HLS-контент.** Тестовий потік генерується скриптом `gen_hls.ps1` (або командою `ffmpeg -i test.mp4 ... hls/playlist.m3u8`): 20 секунд відео, сегменти по 3 секунди.

**HTTP-сервер** (`cmd/server/main.go`) містить middleware `hlsHeaders`:

| Розширення | Заголовки |
|---|---|
| `.m3u8` | `Content-Type: application/vnd.apple.mpegurl`, `Cache-Control: no-cache` |
| `.ts` | `Content-Type: video/MP2T`, `Cache-Control: max-age=3600` |
| усі | `Access-Control-Allow-Origin: *` |

Додатковий middleware `logging` виводить метод, шлях, статус, Content-Type і кількість байтів. Перевірка: `curl -I http://localhost:8080/hls/playlist.m3u8`.

### Рівень 3. Просунутий

**Dead Letter Exchange.** `internal/mq.Setup` оголошує обмінник `tasks_dlx` (direct), чергу `video_tasks_dlq` із зв'язкою `dead_letter` та основну чергу `video_tasks` з аргументами `x-dead-letter-exchange` і `x-dead-letter-routing-key`.

Worker виконує `msg.Nack(false, false)`, якщо JSON пошкоджений, або поле порожнє, або роздільна здатність не входить до `360p / 480p / 720p / 1080p`. Такі повідомлення потрапляють у `video_tasks_dlq` і не втрачаються.

**Вебсторінка** `static/index.html` підключає `hls.js` з CDN (з нативним fallback для Safari) і відтворює `/hls/playlist.m3u8`. Сервер віддає її за адресою `http://localhost:8080/`.

## 4. Результати роботи

### 4.1. Worker: Ack та перенаправлення в DLX

![Логи Worker](screenshots/worker.png)

### 4.2. RabbitMQ: повідомлення в `video_tasks_dlq`

![DLQ у RabbitMQ](screenshots/dlq.png)

### 4.3. Відтворення HLS у браузері (Network: `.ts` сегменти)

![HLS плеєр](screenshots/player.png)

## 5. Відповіді на контрольні питання

**Брокер vs прямий RPC/HTTP.** У RPC клієнт чекає відповіді й залежить від доступності сервера в цей момент (часовий і адресний зв'язок). Брокер розділяє учасників у часі та просторі: виробник лише кладе повідомлення в чергу, а споживач забирає його, коли готовий. Це згладжує піки навантаження, дає буферизацію, повторну доставку та горизонтальне масштабування споживачів.

**Типи Exchange в AMQP 0-9-1.** `direct` — маршрутизація за точним збігом routing key; `fanout` — копія в усі прив'язані черги (broadcast); `topic` — за шаблоном ключа (`*` — одне слово, `#` — кілька); `headers` — за заголовками повідомлення. Також існує безіменний default exchange, що спрямовує повідомлення в чергу з ім'ям, рівним routing key.

**Аварійне завершення Worker до `Ack`.** При `autoAck = false` повідомлення лишається в стані unacked. Коли з'єднання розривається, брокер повертає його в чергу (з прапорцем `redelivered`) і передає іншому споживачу. Це дає at-least-once доставку, тому обробник має бути ідемпотентним.

**`prefetch count`.** Обмежує кількість непідтверджених повідомлень, які брокер видає споживачу. Занадто велике значення: один воркер накопичує багато завдань, інші простоюють, зростає пам'ять, при збої багато повідомлень переобробляється. Занадто мале (наприклад, 1): воркер простоює між round-trip до брокера, падає пропускна здатність. Значення `0` означає відсутність ліміту.

**Dead Letter Exchange.** Це звичайний обмінник, у який RabbitMQ перенаправляє повідомлення, що були відхилені (`Nack/Reject` з `requeue=false`), прострочені за TTL або витіснені через ліміт довжини черги. Черга вказує DLX і routing key через `x-dead-letter-exchange` та `x-dead-letter-routing-key`; далі повідомлення потрапляє у прив'язану чергу помилок (DLQ), де його можна проаналізувати або повторно обробити.

**Компоненти HLS.** Медіасегменти (`.ts` або `.m4s`, 2–6 с) і маніфест (`.m3u8`), що є текстовим індексом: містить тривалість сегментів, їх URI, послідовність, а для адаптивного потоку (master playlist) — перелік варіантів якості. Плеєр спочатку завантажує маніфест, а потім послідовно довантажує сегменти за HTTP.

**Кешування `.ts` та `.m3u8`.** Сегмент після створення не змінюється, тож його безпечно кешувати (`max-age=3600`). Плейлист під час трансляції наживо постійно оновлюється новими сегментами; закешована версія не показала б нових фрагментів, тому потрібен `no-cache`.

**Worker Pool vs горутина на завдання.** Пул має фіксований, передбачуваний ліміт конкурентності: не вичерпується пам'ять і CPU при сплеску повідомлень, немає накладних витрат на створення горутин, просто реалізується backpressure (разом із prefetch) та Graceful Shutdown через `WaitGroup`.

## 6. Інструкція із запуску та перевірки

```powershell
cd Lab-08

# 1. RabbitMQ
docker compose up -d

# 2. Залежності
go mod tidy

# 3. Тестовий HLS (потрібен ffmpeg у PATH)
.\gen_hls.ps1

# 4. Запуск (у різних терміналах)
go run ./cmd/server
go run ./cmd/worker
go run ./cmd/producer -count 5 -res 720p -bad
```

Налаштування: змінна середовища `AMQP_URL` (за замовчуванням `amqp://guest:guest@localhost:5672/`).

Перевірка:

- RabbitMQ: `http://localhost:15672` (вкладка Queues: `video_tasks`, `video_tasks_dlq`).
- Заголовки HLS: `curl -I http://localhost:8080/hls/playlist.m3u8`.
- Плеєр: `http://localhost:8080/`; VLC: Media → Open Network Stream → `http://localhost:8080/hls/playlist.m3u8`.
- Непідтримувана роздільна здатність: `go run ./cmd/producer -res 4k` (потрапить у DLQ).

## 7. Висновок

У роботі реалізовано конвеєр відеообробки: Producer публікує стійкі повідомлення в RabbitMQ, Worker із пулом із 3 горутин та QoS Prefetch обробляє їх із ручним Ack і коректно завершується за сигналом ОС. Некоректні завдання через `Nack(false, false)` потрапляють у DLQ через Dead Letter Exchange без втрат. HTTP-сервер на Go роздає HLS-потік із правильними MIME-типами, політикою кешування та CORS, а потік відтворюється у браузері через `hls.js` і у VLC.
