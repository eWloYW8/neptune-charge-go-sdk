package main

import "time"

// timeNow is a seam for tests and for consistent year-month terms.
func timeNow() time.Time { return time.Now() }
