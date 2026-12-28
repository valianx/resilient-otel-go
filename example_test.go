package resilientotel_test

import (
	"fmt"
	ro "github.com/valianx/resilient-otel-go"
)

func ExampleScrubber_Fields() {
	s := ro.Scrubber{Extra: []string{"customer"}}
	fields := s.Fields(map[string]any{"customer_id": "demo", "status": 200})
	fmt.Println(fields["customer_id"], fields["status"])
	// Output: [REDACTED] 200
}
