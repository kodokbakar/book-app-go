# Book App — GraphQL with Go, PostgreSQL, and Docker

A minimal CRUD GraphQL API for managing books, built in Go with GORM and PostgreSQL, and containerized with Docker. This repository follows the learning path from the Medium guide: https://medium.com/@ferdousazad12/building-a-graphql-application-with-go-postgresql-and-docker-836db34f245c

Key components
- **STILL MAINTENANCE**
- [main.go](main.go) — boots the HTTP server, loads configuration via [config.LoadConfig()](config/config.go:17), opens the database with [utils.ConnectDB()](utils/db.go:12), runs auto-migrations with [models.Migrate()](models/book.go:17), and exposes the GraphQL endpoint at /graphql.
- [schema/schema.go](schema/schema.go) — defines the GraphQL types, queries, and mutations.
- [handlers/book_handlers.go](handlers/book_handlers.go) — resolver functions: [handlers.GetBooks()](handlers/book_handlers.go:10), [handlers.GetBook()](handlers/book_handlers.go:19), [handlers.CreateBook()](handlers/book_handlers.go:32), [handlers.UpdateBook()](handlers/book_handlers.go:57), [handlers.DeleteBook()](handlers/book_handlers.go:86).
- [models/book.go](models/book.go) — GORM model and migration helper [models.Migrate()](models/book.go:17).
- [utils/db.go](utils/db.go) — Postgres connection helper [utils.ConnectDB()](utils/db.go:12).
- [config/config.go](config/config.go) — environment-based configuration loader.
- [docker-compose.yml](docker-compose.yml) and [Dockerfile](Dockerfile) — containerized development and production build.
- [.env](.env) — runtime configuration for database connectivity.

Tech stack
- Go (module: github.com/kodokbakar/book-app, go 1.25.3)
- GraphQL (github.com/graphql-go/graphql)
- GORM v1 (github.com/jinzhu/gorm) + lib/pq driver
- PostgreSQL 14
- Docker and Docker Compose
- godotenv for local configuration

Getting started

Prerequisites
- Docker Desktop (recommended) or Docker Engine + docker compose plugin
- Go toolchain matching go.mod (1.25.x) if running locally without Docker
- PostgreSQL (optional if not using Docker)

1) Configure environment variables
Copy or edit [.env](.env). The project expects:

```
DB_HOST=postgres
DB_PORT=5432
DB_USER=your_user
DB_PASSWORD=your_password
DB_NAME=book_app
```

2) Run with Docker Compose (recommended)
- Build and start containers:

```
docker compose up --build
```

- The API will be available at http://localhost:8080/graphql

3) Run locally (without Docker)
- Ensure a PostgreSQL database exists and the credentials in [.env](.env) are valid.
- Install dependencies and start the server:

```
go mod tidy
go run ./main.go
```

- The API will be available at http://localhost:8080/graphql

Database model and migrations
- The GORM model is defined in [models/book.go](models/book.go).
- On startup, [models.Migrate()](models/book.go:17) automatically creates/updates the books table.

GraphQL
- Endpoint: POST http://localhost:8080/graphql
- Root query fields: books, book(id: Int!)
- Root mutations: createBook(title: String!, author: String!, publishedYear: Int!), updateBook(id: Int!, title: String, author: String, publishedYear: Int), deleteBook(id: Int!)

Example queries

Query: list all books

```
query {
  books {
    id
    title
    author
    publishedYear
  }
}
```

Query: get a single book by ID

```
query {
  book(id: 1) {
    id
    title
    author
    publishedYear
  }
}
```

Mutations

Create a book

```
mutation {
  createBook(title: "Dune", author: "Frank Herbert", publishedYear: 1965) {
    id
    title
    author
    publishedYear
  }
}
```

Update a book

```
mutation {
  updateBook(id: 1, title: "Dune (Updated)") {
    id
    title
    author
    publishedYear
  }
}
```

Delete a book

```
mutation {
  deleteBook(id: 1) {
    id
    title
  }
}
```

Notes and troubleshooting
- If you run locally and encounter module or version issues, run:

```
go mod tidy
```

License
MIT

Reference
- Original tutorial: https://medium.com/@ferdousazad12/building-a-graphql-application-with-go-postgresql-and-docker-836db34f245c