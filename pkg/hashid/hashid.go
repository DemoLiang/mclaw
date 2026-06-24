package hashid

import (
	"encoding/base64"
	"fmt"
	"hash/fnv"
)

// Encode returns a short, deterministic, URL-safe string for an int64 ID.
func Encode(id int64) string {
	h := fnv.New64a()
	fmt.Fprintf(h, "%d", id)
	return base64.URLEncoding.EncodeToString(h.Sum(nil))[:12]
}
