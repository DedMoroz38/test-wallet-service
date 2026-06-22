
## Запуск

```bash
docker compose up --build -d
```

Сервис поднимется на `:8080`, Postgres - на `:5432`. Миграции и сид игроков применяются при старте.

## API

Все эндпоинты требуют заголовок `Authorization: Bearer <API_TOKEN>` (`secret`), иначе `401`.

Засиженные игроки: `a0000000-0000-0000-0000-000000000001`, `a0000000-0000-0000-0000-000000000002`.

```bash
# баланс
curl -H "Authorization: Bearer secret" \
  localhost:8080/players/a0000000-0000-0000-0000-000000000001/balance

# транзакция
curl -X POST -H "Authorization: Bearer secret" localhost:8080/transactions -d '{
  "transactionId": "11111111-1111-1111-1111-111111111111",
  "playerId": "a0000000-0000-0000-0000-000000000001",
  "type": "withdraw", "amount": 10.50, "currency": "eur"
}'

# отмена
curl -X DELETE -H "Authorization: Bearer secret" \
  localhost:8080/transactions/11111111-1111-1111-1111-111111111111
```

## Почему PostgreSQL

Работа с деньгами требует атомарности. Postgres даёт ACID-транзакции и пессимистичные блокировки, то что важно при конкурентных запросах.

- **Идемпотентность**: Повтор с тем же id возвращает прежний результат, операция не применяется дважды.
- **Атомарность**: изменение баланса и запись транзакции выполняются в одной транзакции БД.
- **Защита от гонок**: `SELECT … FOR UPDATE` локает строку игрока на время транзакции, запрещая конкурентные изменения баланса..
- **Индексы**: PK-индекс на `transaction_id`, индекс на `transactions.player_id`.

## Тесты

```bash
# юнит-тесты 
go test ./...

# интеграционный тест под конкуренцией
TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/wallet?sslmode=disable" \
  go test ./internal/service/ -run TestConcurrentWithdraw -count=1
```

Без `TEST_DATABASE_URL` интеграционный тест пропускается.


## Моментик

Отмена несуществующего `transactionId` возвращает 0, а не текущий баланс. Запрос `DELETE /transactions/{transactionId}` не содержит `playerId`, поэтому при отсутствии транзакции некого идентифицировать. Можно было бы взять `playerId` из JWT и вернуть актуальный баланс, но тут авторизация упрощена а запрос `POST /transactions` принимает `playerId` в body.
