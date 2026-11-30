# bookstore-api

A bookstore REST API built with [Gin](https://github.com/gin-gonic/gin) and [GORM](https://gorm.io), storing data in PostgreSQL.

## Setup

Start PostgreSQL in Docker:

```bash
docker run --name bookstore-db \
  -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=bookstore \
  -p 5432:5432 -d postgres:16
```

Run the API:

```bash
git clone git@github.com:namansahu2606/bookstore-api.git
cd bookstore-api
go run ./cmd/api
```

On start it connects to the database, creates the `authors` and `books` tables if needed, and listens on port 8080.

### Database settings

| Variable | Default |
|---|---|
| `DB_HOST` | `localhost` |
| `DB_PORT` | `5432` |
| `DB_USER` | `postgres` |
| `DB_PASSWORD` | `postgres` |
| `DB_NAME` | `bookstore` |
| `DB_SSLMODE` | `disable` |

Inspect the tables:

```bash
docker exec -it bookstore-db psql -U postgres -d bookstore -c '\dt' -c '\d books'
```

## Endpoints

| Method | Path | Success | Errors |
|---|---|---|---|
| GET | `/ping` | 200 `{"message":"pong"}` | |
| POST | `/api/v1/authors` | 201 created author | 400 invalid body |
| GET | `/api/v1/authors/:id` | 200 author with their books | 400 bad id, 404 not found |
| GET | `/api/v1/books` | 200 list with authors (filter with `?author=<name>`) | |
| GET | `/api/v1/books/:id` | 200 book with its author | 400 bad id, 404 not found |
| POST | `/api/v1/books` | 201 created book | 400 invalid body or unknown author |
| PUT | `/api/v1/books/:id` | 200 updated book | 400 bad id or body, 404 not found |
| DELETE | `/api/v1/books/:id` | 204 no content | 400 bad id, 404 not found |

An author needs a `name`. A book needs a `title` and the `author_id` of an existing author:

```json
{"title": "Learning Go", "year": 2021, "author_id": 1}
```

Every response under `/api/v1` carries an `X-Response-Time` header. `/ping` does not.

## Example session

```bash
curl -X POST -H 'Content-Type: application/json' \
  -d '{"name":"Jon Bodner"}' localhost:8080/api/v1/authors        # 201
curl -X POST -H 'Content-Type: application/json' \
  -d '{"title":"Learning Go","year":2021,"author_id":1}' \
  localhost:8080/api/v1/books                                   # 201
curl localhost:8080/api/v1/books/1                              # 200, includes the author
curl localhost:8080/api/v1/authors/1                            # 200, includes the books
curl -X PUT -H 'Content-Type: application/json' \
  -d '{"title":"Learning Go (2nd ed.)","year":2024,"author_id":1}' \
  localhost:8080/api/v1/books/1                                 # 200
curl 'localhost:8080/api/v1/books?author=jon%20bodner'          # 200
curl -X DELETE localhost:8080/api/v1/books/1                    # 204
curl localhost:8080/api/v1/books/1                              # 404
```

## Layout

```
bookstore-api/
├── cmd/api/main.go          connects, migrates, wires repository → service → handler, starts Gin
└── internal/
    ├── database/            builds the DSN and connects with GORM
    ├── model/               Author and Book (gorm.Model) and ErrNotFound
    ├── repository/          GormBookRepository and GormAuthorRepository
    ├── service/             BookService, AuthorService, repository interfaces and validation rules
    └── handler/             thin Gin handlers and the RequestTimer middleware
```

## Check

```bash
go build ./...
go vet ./...
go run -race ./cmd/api
```
