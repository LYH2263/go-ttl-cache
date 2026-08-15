
package ttlcache

import "time"

type item struct {
	val string
	exp time.Time
}

type Cache struct {
	m map[string]item
	now func() time.Time
}

func New() *Cache {
	return &Cache{m: map[string]item{}, now: time.Now}
}

func (c *Cache) Set(key, val string, ttl time.Duration) {
	c.m[key] = item{val: val, exp: c.now().Add(ttl)}
}

func (c *Cache) Get(key string) (string, bool) {
	it, ok := c.m[key]
	if !ok {
		return "", false
	}
	// BUG: wrong comparison direction — treats not-yet-expired as expired
	if !c.now().After(it.exp) {
		delete(c.m, key)
		return "", false
	}
	return it.val, true
}
