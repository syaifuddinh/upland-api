# Notes API
## Tech stack
* Golang Fiber v2
* Database: Built-in golang slice

## API Documentation
### Get all notes
```
GET /notes
```
Request parameters:
* `sort`: "asc" or "desc". Default: "desc".

### Get note detail
```
GET /notes/:id
```

### Create a note
```
POST /notes
```
Request body:
```json
{
  "content": "string"
}
```

### Update a note
```
PUT /notes/:id
```
Request body:
```json
{
  "content": "string"
}
```

### Delete a note
```
DELETE /notes/:id
```

## How to run
1. Clone this repository
2. Run `go mod download`
3. Run `go run cmd/server.go`

When the service starts, the built-in database will be seeded with one note.

## Design decision
This API is built using the Repository Pattern to separate the interface and data layers. The interface layer is located in `internal/controller`, and the data layer is located in `internal/repository`.