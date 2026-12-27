# Book API

A simple CRUD API built with Go and Gin. Data is kept in memory and is lost on restart.

## Run

With [Air](https://github.com/air-verse/air), which rebuilds and restarts on every save:

```bash
air
```

Or without it:

```bash
go run main.go
```

The server starts at `http://localhost:8080`.

## Endpoints

| Method | Path         | Action        |
| ------ | ------------ | ------------- |
| GET    | `/books`     | List books    |
| GET    | `/books/:id` | Get one book  |
| POST   | `/books`     | Add a book    |
| PUT    | `/books/:id` | Update a book |
| DELETE | `/books/:id` | Delete a book |

## Example body (POST, PUT)

```json
{ "title": "story of me vs me", "author": "i me myself", "available": true }
```
