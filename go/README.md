# Learning Go

My Go learning journey — notes, exercises, and small projects.

## Running the tests

Run from the repository root (`E:\Golang`):

```powershell
go test -v -cover ./40_testing/mathx
```

Run the benchmark:

```powershell
go test -run "^$" -bench . ./40_testing/mathx
```

## GOLANG_AUTH

Run from the repository root (`E:\Golang`):

```powershell
go run ./GOLANG_AUTH/cmd/api
```

Check the health endpoint (server listens on port 5000):

```powershell
Invoke-RestMethod http://localhost:5000/health
```

Build and vet:

```powershell
go build ./GOLANG_AUTH/...
go vet ./GOLANG_AUTH/...
```
