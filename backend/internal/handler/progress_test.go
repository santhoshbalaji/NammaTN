package handler

import "testing"

func TestValidDeliveryEvidenceURL(t *testing.T) {
	for _, invalid := range []string{"", "Budget speech", "https://tvkvijay.com/en/manifesto"} {
		if validDeliveryEvidenceURL(invalid) {
			t.Fatalf("accepted invalid delivery evidence URL %q", invalid)
		}
	}
	for _, valid := range []string{"https://example.gov.in/order/123", "http://example.test/evidence"} {
		if !validDeliveryEvidenceURL(valid) {
			t.Fatalf("rejected delivery evidence URL %q", valid)
		}
	}
}
