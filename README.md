# bookstore-api

A bookstore REST API built with [Gin](https://github.com/gin-gonic/gin). Books are kept in memory for now.

## Setup

```bash
git clone git@github.com:namansahu2606/bookstore-api.git
cd bookstore-api
go run ./cmd/api
```

The server listens on port 8080.

## Endpoints

| Method | Path | Success | Errors |
|---|---|---|---|
| GET | `/ping` | 200 `{"message":"pong"}` | |
| GET | `/api/v1/books` | 200 list (filter with `?author=`) | |
| GET | `/api/v1/books/:id` | 200 book | 400 bad id, 404 not found |
| POST | `/api/v1/books` | 201 created book | 400 invalid body |
| PUT | `/api/v1/books/:id` | 200 updated book | 400 bad id or body, 404 not found |
| DELETE | `/api/v1/books/:id` | 204 no content | 400 bad id, 404 not found |

A book looks like this; `title` and `author` are required:

```json
{"id": 1, "title": "Learning Go", "author": "Jon Bodner", "year": 2021}
```

Every response under `/api/v1` carries an `X-Response-Time` header. `/ping` does not.

## Example session

```bash
curl -X POST -H 'Content-Type: application/json' \
  -d '{"title":"Learning Go","author":"Jon Bodner","year":2021}' \
  localhost:8080/api/v1/books                                   # 201
curl localhost:8080/api/v1/books/1                              # 200
curl -X PUT -H 'Content-Type: application/json' \
  -d '{"title":"Learning Go (2nd ed.)","author":"Jon Bodner","year":2024}' \
  localhost:8080/api/v1/books/1                                 # 200
curl 'localhost:8080/api/v1/books?author=jon%20bodner'          # 200
curl -X DELETE localhost:8080/api/v1/books/1                    # 204
curl localhost:8080/api/v1/books/1                              # 404
```

## Layout

```
bookstore-api/
├── cmd/api/main.go          wires repository → service → handler and starts Gin
└── internal/
    ├── model/               Book struct and ErrNotFound
    ├── repository/          MemoryBookRepository: map store guarded by sync.RWMutex
    ├── service/             BookService, the BookRepository interface and validation rules
    └── handler/             thin Gin handlers and the RequestTimer middleware
```

## Check

```bash
go build ./...
go vet ./...
go run -race ./cmd/api
```
