# Практична робота № 5

**Тема:** Розробка REST-сервісу на базі фреймворку Gin та СУБД PostgreSQL
**Дисципліна:** Розробка застосувань клієнт-серверної архітектури
**Виконав:** Студент Перебзяк Артем Степанович, КН-41

---

## 1. Мета роботи

- Опанувати розробку вебсервісів на Gin та роботу з `gin.Context`.
- Застосувати декларативну валідацію DTO через теги `binding`.
- Підключити PostgreSQL та виконувати операції через ORM GORM.
- Реалізувати хешування паролів `bcrypt` і випуск JWT (`golang-jwt/jwt/v5`).
- Захистити маршрути JWT Middleware та згенерувати Swagger UI (`swaggo/swag`).

## 2. Технічне забезпечення та структура проєкту

- ОС: Windows 10/11
- Середовище: Visual Studio Code (розширення Go, REST Client)
- Go 1.22+, Git, GitHub
- База даних: PostgreSQL (Docker-контейнер `postgres:alpine` або локальне встановлення)

```
Lab-05/
├── main.go                 # маршрути, запуск, Swagger-анотації
├── config/config.go        # читання змінних середовища
├── database/database.go    # підключення GORM + AutoMigrate
├── models/models.go        # Incident, User
├── dto/dto.go              # DTO з тегами binding
├── auth/jwt.go             # генерація та перевірка JWT
├── middleware/auth.go      # AuthMiddleware
├── handlers/               # RegisterHandler, LoginHandler, CRUD інцидентів
├── docs/                   # специфікація Swagger (генерується swag init)
├── requests.http           # колекція запитів для REST Client
├── docker-compose.yml      # PostgreSQL
└── README.md
```

## 3. Хід виконання роботи

### Рівень 1. Базовий

Ініціалізація проєкту та залежностей:

```bash
go mod init incident-tracker
go get github.com/gin-gonic/gin gorm.io/gorm gorm.io/driver/postgres
```

Підключення до БД з перевіркою з'єднання (`Ping`) та авто-міграцією (`database/database.go`):

```go
db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
sqlDB, _ := db.DB()
if err := sqlDB.Ping(); err != nil { /* помилка підключення */ }
db.AutoMigrate(&models.User{}, &models.Incident{})
```

Модель `Incident` містить поля `ID`, `Title`, `Description`, `Priority`, `Status` (за замовчуванням `open`), `CreatedAt`, а також `UserID` (використовується на Рівні 3).

DTO з декларативною валідацією (`dto/dto.go`):

```go
type CreateIncidentDTO struct {
	Title       string `json:"title" binding:"required,min=3,max=100"`
	Description string `json:"description" binding:"required"`
	Priority    string `json:"priority" binding:"required,oneof=low medium high critical"`
}
```

Обробники використовують `c.ShouldBindJSON`. При помилці валідації сервер повертає `400 Bad Request` з переліком некоректних полів:

```json
{"error":"Validation failed","details":[{"field":"priority","message":"допустимі значення: low medium high critical"}]}
```

`GET /api/v1/incidents` читає всі записи через `db.Find(&incidents)`.

### Рівень 2. Ключовий

- `GET /incidents/:id` — `db.First(&incident, id)`; `404 Not Found`, якщо запису немає.
- `PATCH /incidents/:id/status` — валідація `oneof=open in_progress resolved closed`, оновлення через `Update("status", ...)`, відповідь `200 OK`.
- `DELETE /incidents/:id` — `204 No Content`; якщо `RowsAffected == 0`, повертається `404`.
- Модель `User`: унікальний індекс на `Email`, `PasswordHash` приховано від JSON (`json:"-"`).
- `POST /auth/register`: валідація (`email`, пароль від 6 символів), геш `bcrypt.GenerateFromPassword`, `201 Created`; дублікат email дає `409 Conflict`.
- `POST /auth/login`: пошук за email, `bcrypt.CompareHashAndPassword`; при помилці `401`, інакше JWT (HS256, строк дії 24 години) у відповіді `{"token": "..."}`.

### Рівень 3. Просунутий

JWT Middleware (`middleware/auth.go`): перевіряє префікс `Bearer `, перевіряє підпис і строк дії токена; при невдачі викликає `c.AbortWithStatusJSON(401, {"error": "Unauthorized access"})`, при успіху зберігає `userID` через `c.Set`.

Групи маршрутів (`main.go`):

```go
api.POST("/auth/register", h.RegisterHandler)   // публічні
api.POST("/auth/login", h.LoginHandler)
api.GET("/incidents", h.ListIncidentsHandler)
api.GET("/incidents/:id", h.GetIncidentHandler)

protected := api.Group("/incidents")
protected.Use(middleware.AuthMiddleware(secret))
protected.POST("", h.CreateIncidentHandler)     // захищені
protected.PATCH("/:id/status", h.UpdateStatusHandler)
protected.DELETE("/:id", h.DeleteIncidentHandler)
```

Інцидент при створенні прив'язується до `userID` з токена. Документація Swagger: анотації над `main()` (інформація про API, схема `BearerAuth`) та над кожним обробником (`@Summary`, `@Tags`, `@Param`, `@Success`, `@Failure`, `@Security`), генерація командою `swag init`, роут `r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))`.

## 4. Результати роботи

### 4.1. Запуск сервера

![Запуск сервера](screenshots/01-server-start.png)

### 4.2. Валідація: невалідний пріоритет (400)

![400 Bad Request](screenshots/02-validation-400.png)

### 4.3. Створення інциденту із JWT-токеном (201)

![Створення інциденту](screenshots/03-create-201.png)

### 4.4. Swagger UI

![Swagger UI](screenshots/04-swagger-ui.png)

## 5. Відповіді на контрольні питання

1. **Gin vs Chi.** Gin — повноцінний фреймворк: власний `*gin.Context`, вбудована прив'язка та валідація (`ShouldBindJSON`), рендеринг JSON, групи маршрутів, Logger/Recovery; маршрути зберігаються в radix-дереві. Chi — легкий роутер, повністю сумісний зі стандартним `net/http` (`http.Handler`, `context.Context`); валідацію, рендеринг тощо підключають окремими бібліотеками. Gin дає більше «з коробки», Chi — більше сумісності зі стандартною бібліотекою.

2. **`gin.Context` і GC.** Gin тримає пул контекстів (`sync.Pool`): на кожен запит контекст береться з пулу, скидається (`reset`) і після обробки повертається назад. Нові об'єкти не виділяються щоразу, тому менше алокацій у купі та менше роботи для збирача сміття.

3. **`ShouldBindJSON` vs `BindJSON`.** Обидва десеріалізують тіло й запускають валідацію. `ShouldBindJSON` лише повертає помилку, а рішення про відповідь приймає розробник (власний JSON з переліком полів, свій статус). `BindJSON` при помилці сам викликає `c.AbortWithError(400, err)`, виставляє статус 400 і перериває ланцюжок, тому гнучкості менше.

4. **GORM vs `database/sql`.** GORM автоматично відображає рядки в структури, формує параметризований SQL (захист від SQL-ін'єкцій), має `AutoMigrate`, зв'язки, хуки, транзакції, що зменшує обсяг шаблонного коду. Плата за це: менший контроль над SQL і деякі накладні витрати на продуктивність.

5. **Чому не MD5/SHA-256 для паролів.** Це швидкі функції: зловмисник перебирає мільярди варіантів на секунду, а без солі однакові паролі дають однакові геші (райдужні таблиці). `bcrypt` навмисно повільний, має налаштовуваний параметр cost, який можна збільшувати з ростом потужностей, генерує унікальну сіль для кожного гешу і зберігає її всередині результату.

6. **Структура JWT.** Header (алгоритм, тип), Payload (claims: `userID`, `exp` тощо), Signature (HMAC-SHA256 від `header.payload` із секретним ключем). Сервер перераховує підпис своїм секретом і порівнює з отриманим, а також перевіряє `exp`. Звертатися до БД не потрібно: будь-яка зміна payload зламає підпис.

7. **Переривання ланцюжка.** `c.AbortWithStatusJSON(401, ...)` встановлює статус, записує JSON-відповідь і викликає `c.Abort()`, після чого наступні обробники ланцюжка не виконуються. Після виклику в middleware слід зробити `return`.

8. **Принцип роботи `swag`.** Утиліта парсить Go-код і спеціальні коментарі-анотації (`@Summary`, `@Param`, `@Success`, `@Router` тощо), аналізує типи DTO та моделей і генерує специфікацію OpenAPI/Swagger (`docs.go`, `swagger.json`, `swagger.yaml`). `gin-swagger` віддає цю специфікацію через Swagger UI.

## 6. Інструкція із запуску та перевірки

```powershell
cd Lab-05

# 1. База даних (Docker)
docker compose up -d
# або локально встановлений PostgreSQL: користувач postgres, пароль postgres, порт 5432

# 2. Залежності
go mod tidy
go install github.com/swaggo/swag/cmd/swag@latest

# 3. Генерація Swagger-документації
& "$(go env GOPATH)\bin\swag.exe" init
go mod tidy

# 4. Запуск
go run .
```

Налаштування (змінні середовища, значення за замовчуванням у дужках): `DB_HOST` (localhost), `DB_PORT` (5432), `DB_USER` (postgres), `DB_PASSWORD` (postgres), `DB_NAME` (postgres), `JWT_SECRET`, `PORT` (8080).

Тестування: відкрийте `requests.http` у VS Code (REST Client) і натискайте «Send Request» по черзі; Swagger UI: http://localhost:8080/swagger/index.html (для авторизації натисніть «Authorize» і введіть `Bearer <token>`).

## 7. Висновок

У роботі реалізовано Incident Tracker API на Gin з PostgreSQL через GORM: повний CRUD над інцидентами, декларативну валідацію DTO, реєстрацію та вхід користувачів із хешуванням bcrypt та JWT, захист приватних маршрутів власним middleware, а також інтерактивну документацію Swagger UI.
