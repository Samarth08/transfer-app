
### 1. Start PostgreSQL

```bash
make db-up
```

This will:

- Start a Postgres container named `db`
- Create a database called `transfers`
- Initialize schema from `schema.sql`

To stop the DB:

```bash
make db-down
```

To see DB logs:

```bash
make db-logs
```

---

### 2. Set Environment Variables

In a new terminal:

```bash
export DATABASE_URL="postgres://appuser:apppass@localhost:5432/transfers?sslmode=disable"
export HTTP_ADDR=":8080"
```

---

### 3. Run the Go Service

```bash
make run
```

The server will start on:

```text
http://localhost:8080
```

---

## API Endpoints

### 1. Create Account

**POST** `/accounts`

Request body:

```json
{
  "account_id": 123,
  "initial_balance": "100.23344"
}
```

### 2. Get Account

**GET** `/accounts/{account_id}`

Example:

```bash
curl http://localhost:8080/accounts/123
```

### 3. Submit Transaction

**POST** `/transactions`

Request body:

```json
{
  "source_account_id": 123,
  "destination_account_id": 456,
  "amount": "100.12345"
}
```

### Create accounts

```bash
curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{"account_id":123,"initial_balance":"500.00"}'

curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{"account_id":456,"initial_balance":"0"}'
```

### Perform a transfer

```bash
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{"source_account_id":123,"destination_account_id":456,"amount":"50.12345"}'
```

### Query balances

```bash
curl http://localhost:8080/accounts/123
curl http://localhost:8080/accounts/456
```


## Assumptions

- All accounts use the same currency (no FX conversion)
- No authentication/authorization (internal-only service)
- Money is stored in PostgreSQL as `NUMERIC(20,8)` and handled in Go using `decimal.Decimal` to avoid floating point issues
- Only the three endpoints described above are required
