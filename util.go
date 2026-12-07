package neptune

import (
	"strconv"
	"time"
)

// timestampToken mirrors the cache-busting token used by the web client.
func timestampToken() string {
	return strconv.FormatInt(time.Now().UnixNano(), 36)
}
