package pgxredis

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/pgx-contrib/pgxcache"
	"github.com/redis/go-redis/v9"
)

var (
	_ pgxcache.QueryCacher = (*QueryCacher)(nil)

	errNilClient = errors.New("pgxredis: nil redis client")
)

var globEscaper = strings.NewReplacer(
	`\`, `\\`,
	`*`, `\*`,
	`?`, `\?`,
	`[`, `\[`,
	`]`, `\]`,
)

// QueryCacher implements the pgxcache.QueryCacher interface using Redis
// via go-redis as the backend store.
type QueryCacher struct {
	// Client is the redis client.
	Client redis.UniversalClient
	// Prefix is the prefix for the cache key.
	Prefix string
}

// Get gets a cache item from Redis. Returns (nil, nil) on a cache miss.
func (r *QueryCacher) Get(ctx context.Context, key *pgxcache.QueryKey) (*pgxcache.QueryItem, error) {
	if r == nil || r.Client == nil {
		return nil, errNilClient
	}
	if key == nil {
		return nil, nil
	}

	data, err := r.Client.Get(ctx, r.prefix(key)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}

	item := &pgxcache.QueryItem{}
	// unmarshal the result
	if err := item.UnmarshalText(data); err != nil {
		return nil, err
	}
	return item, nil
}

// Set sets the given item into Redis with the provided TTL duration.
func (r *QueryCacher) Set(ctx context.Context, key *pgxcache.QueryKey, item *pgxcache.QueryItem, lifetime time.Duration) error {
	if r == nil || r.Client == nil {
		return errNilClient
	}
	if key == nil || item == nil {
		return nil
	}

	data, err := item.MarshalText()
	if err != nil {
		return err
	}

	return r.Client.Set(ctx, r.prefix(key), data, lifetime).Err()
}

// Reset resets the cache by unlinking all keys matching the configured prefix.
func (r *QueryCacher) Reset(ctx context.Context) error {
	if r == nil || r.Client == nil {
		return errNilClient
	}

	pattern := globEscaper.Replace(r.Prefix) + "*"

	if cluster, ok := r.Client.(*redis.ClusterClient); ok {
		return cluster.ForEachMaster(ctx, func(ctx context.Context, client *redis.Client) error {
			return unlinkByPattern(ctx, client, pattern)
		})
	}

	return unlinkByPattern(ctx, r.Client, pattern)
}

func unlinkByPattern(ctx context.Context, client redis.Cmdable, pattern string) error {
	var cursor uint64
	for {
		keys, next, err := client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := client.Unlink(ctx, keys...).Err(); err != nil {
				return err
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return nil
}

// Close closes the redis client.
func (r *QueryCacher) Close() error {
	if r == nil || r.Client == nil {
		return nil
	}
	return r.Client.Close()
}

func (r *QueryCacher) prefix(key *pgxcache.QueryKey) string {
	return r.Prefix + key.String()
}
