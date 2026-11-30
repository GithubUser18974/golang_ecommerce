# golang_ecommerce

## Run with Docker

Docker Compose starts PostgreSQL and the Go API. It applies `schema.sql` when
the database volume is first created.

From the repository root, create a local password file and start the services:

```powershell
if (-not (Test-Path .env)) {
    $bytes = New-Object byte[] 32
    $rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
    $rng.GetBytes($bytes)
    $password = ([BitConverter]::ToString($bytes)).Replace("-", "").ToLowerInvariant()
    Set-Content -Path .env -Value "POSTGRES_PASSWORD=$password" -NoNewline
    $rng.Dispose()
}
docker compose up --build -d
```

The API is available at `http://localhost:8080`; use `GET /health` to check it
and `GET /products` to list products. PostgreSQL is exposed on `localhost:5433`
to avoid conflicting with a local PostgreSQL server on the default port. The
`.env` file is git-ignored.

Stop the services with `docker compose down`. The named PostgreSQL volume
persists between runs.