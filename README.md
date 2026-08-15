# go-ttl-cache

TTL 过期竞态

internal/ttlcache/cache.go 过期判断用错 deadline 比较方向

```bash
go test ./... -count=1
```
