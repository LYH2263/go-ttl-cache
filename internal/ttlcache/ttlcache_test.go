
package ttlcache

import (
	"testing"
	"time"
)

func TestGetBeforeExpire(t *testing.T) {
	c := New()
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return base }
	c.Set("k", "v", time.Second)
	c.now = func() time.Time { return base.Add(500 * time.Millisecond) }
	if v, ok := c.Get("k"); !ok || v != "v" {
		t.Fatalf("want hit before expire, got %q ok=%v", v, ok)
	}
	c.now = func() time.Time { return base.Add(2 * time.Second) }
	if _, ok := c.Get("k"); ok {
		t.Fatal("want miss after expire")
	}
}
