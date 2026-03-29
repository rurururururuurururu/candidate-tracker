# Candidate Tracker

Веб-приложение для учёта кандидатов и этапов собеседований. Go + PostgreSQL

## Запуск

docker-compose up --build


Приложение будет доступно на http://localhost:8080

## Структура проекта

```
.
├── main.go                        # Backend (Go)
├── static/
│   ├── index.html                 # Frontend
│   └── app.js                     # JS-логика
├── migrations/
│   └── 000001_init.up.sql         # SQL-схема
├── Dockerfile
├── docker-compose.yml
└── README.md
```

## Роли
 Роль       Создание | Смена статуса | Комментарии | Удаление кандидата | Удаление комментария |
-----------|----------|---------------|-------------|--------------------|----------------------|
 `admin`   | +       | +            | +          | +                 | + (любой)           |
 `hr`      | +       | +            | +          | -                 | + (свои)            |
 `manager` | -       | +            | +          | -                 | + (свои)            |


## HTTP API

Все запросы передают `X-User-Id` в заголовке.

curl http://localhost:8080/api/users

# Список кандидатов
curl "http://localhost:8080/api/candidates?status=new&search=Иван"

# Создать кандидата (hr или admin)
curl -X POST http://localhost:8080/api/candidates \
  -H "Content-Type: application/json" \
  -H "X-User-Id: 2" \
  -d '{"full_name":"Иван Иванов","position":"Backend Dev","email":"ivan@test.com","phone":"+79001234567"}'

# Просмотр кандидата
curl http://localhost:8080/api/candidates/1

# Обновить кандидата / сменить статус
curl -X PUT http://localhost:8080/api/candidates/1 \
  -H "Content-Type: application/json" \
  -H "X-User-Id: 2" \
  -d '{"status":"interview"}'

# Удалить кандидата (только admin)
curl -X DELETE http://localhost:8080/api/candidates/1 \
  -H "X-User-Id: 1"

# Добавить комментарий
curl -X POST http://localhost:8080/api/candidates/1/comments \
  -H "Content-Type: application/json" \
  -H "X-User-Id: 2" \
  -d '{"text":"Хороший кандидат, позвать на второе интервью"}'

# Список комментариев
curl http://localhost:8080/api/candidates/1/comments

# Удалить комментарий
curl -X DELETE http://localhost:8080/api/candidate-comments/1 \
  -H "X-User-Id: 2"
```

## Чек-лист ручной проверки

1. **Создание кандидата**
   - [ ] Войти как HR-Менеджер
   - [ ] Нажать "+ Добавить", заполнить форму, нажать "Сохранить"
   - [ ] Кандидат появляется в списке со статусом "Новый"
   - [ ] Попытка добавить с тем же email → ошибка 409

2. **Смена статуса**
   - [ ] Открыть кандидата, нажать "Интервью"
   - [ ] Статус сменился, доступные кнопки обновились
   - [ ] Попытка перепрыгнуть через статус — недоступна (кнопки показывают только допустимые переходы)

3. **Добавление и удаление комментария**
   - [ ] Войти как Техлид (manager), открыть кандидата
   - [ ] Добавить комментарий → появился в списке
   - [ ] Войти как Администратор → видит кнопку "Удалить" у чужого комментария
   - [ ] HR видит "Удалить" только у своих комментариев
