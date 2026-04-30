# go-basics

Messing around with Go for the first time. Wiring up Echo as the web framework, GORM for the ORM, and PostgreSQL as the database. Wanted to see how they all fit together before building anything serious.

## Stack

- **Go** — language
- **Echo v4** — HTTP router and middleware
- **GORM** — ORM, handles migrations and queries
- **PostgreSQL** — database
- **pgAdmin 4** — GUI to inspect the database

## What it does

Books CRUD API — create, list, fetch by ID, update, and delete books. Nothing fancy, just enough to exercise the full request → handler → database → response cycle.

## Endpoints

| Method | Route | What it does |
|---|---|---|
| POST | /books | add a book |
| GET | /books | list all books |
| GET | /books/:id | get one book |
| PUT | /books/:id | update a book |
| DELETE | /books/:id | delete a book |

## Running it

Make sure PostgreSQL is running, then:

```bash
go run main.go
```

Server starts on `http://localhost:8080`.

## Environment

Copy `.env.example` to `.env`. Defaults already point to the local DB:

```env
APP_PORT=8080
DB_HOST=127.0.0.1
DB_PORT=5432
DB_USER=hello_echo_user
DB_PASSWORD=EchoGorm_2026!Hello
DB_NAME=hello_echo_db
```

## Testing

Import `books-api.postman_collection.json` into Postman — all 5 requests are pre-filled and ready to fire.

## Database setup

The app auto-migrates on startup so no manual SQL needed. If you want to inspect the data visually, connect pgAdmin 4 to:

- Host: `127.0.0.1`
- Port: `5432`
- Database: `hello_echo_db`
- Username: `hello_echo_user`
