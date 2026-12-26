# pgxredis

[![CI](https://github.com/pgx-contrib/pgxredis/actions/workflows/ci.yml/badge.svg)](https://github.com/pgx-contrib/pgxredis/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/pgx-contrib/pgxredis)](https://github.com/pgx-contrib/pgxredis/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/pgx-contrib/pgxredis.svg)](https://pkg.go.dev/github.com/pgx-contrib/pgxredis)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![pgx](https://img.shields.io/badge/pgx-v5-blue)](https://github.com/jackc/pgx)
[![Redis](https://img.shields.io/badge/redis-go--redis%2Fv9-red)](https://github.com/redis/go-redis)

Redis cache backend for [pgxcache](https://github.com/pgx-contrib/pgxcache) — cache PostgreSQL query results in Redis using [go-redis](https://github.com/redis/go-redis).

## Features

- Implements the `pgxcache.QueryCacher` interface backed by Redis
- Key namespacing via a configurable `Prefix` field
- `Reset()` efficiently removes all cache keys matching the prefix using `SCAN` + `DEL`
- Works with any `redis.UniversalClient` (single node, sentinel, cluster)

## Installation

```sh
go get github.com/pgx-contrib/pgxredis
```

## Usage

### Basic

```go
client := redis.NewUniversalClient(&redis.UniversalOptions{
    Addrs: []string{"localhost:6379"},
})
defer client.Close()

cacher := pgxredis.New(client,
    pgxredis.WithPrefix("pgxcache:"),
    pgxredis.WithScanCount(200),
)

querier := pgxcache.New(pool,
    pgxcache.WithCacher(cacher),
    pgxcache.WithMaxLifetime(30*time.Second),
    pgxcache.WithMaxRows(100),
)
```

### With a URL

```go
opts, err := redis.ParseURL(os.Getenv("REDIS_URL"))
if err != nil {
    panic(err)
}

cacher := pgxredis.New(redis.NewClient(opts),
    pgxredis.WithPrefix("pgxcache:"),
    pgxredis.WithCloseClient(true),
)
defer cacher.Close()
```

### With an existing client

By default, `Close()` does not close the caller-provided client:

```go
cacher := pgxredis.New(existingRedisClient,
    pgxredis.WithPrefix("myapp:pgxcache:"),
)
```

## Development

### DevContainer

Open in VS Code with the Dev Containers extension. The environment provides Go,
Redis, and Nix automatically.

```
REDIS_URL=redis://redis:6379/0
```

### Nix

```bash
nix develop          # enter shell with Go
go tool ginkgo run -r
```

### Run tests

```bash
# Unit tests only (no Redis required)
go tool ginkgo run -r

# With integration tests
export REDIS_URL="redis://localhost:6379/0"
go tool ginkgo run -r
```

## License

[MIT](LICENSE)
