package engine

import "net/url"

// TestMode is for trying any level without earning it first: every level,
// world and station is open, and nothing is saved, so the child's progress
// on the device cannot change. On the web, add ?test=1 to the address;
// natively, set TSANTA_TEST=1. It is no security feature: it only opens
// levels, and the address is described in the README.
var TestMode = testRequested()

// testInQuery reports whether a URL query ("?test=1") asks for test mode.
func testInQuery(query string) bool {
	if len(query) > 0 && query[0] == '?' {
		query = query[1:]
	}
	v, err := url.ParseQuery(query)
	return err == nil && v.Get("test") == "1"
}
