package money

import "testing"

func TestParseToCents(t *testing.T) {
	c, err := ParseToCents("1,500.25")
	if err != nil || c != 150025 {
		t.Fatalf("want 150025, got %v, err=%v", c, err)
	}
	c, err = ParseToCents("100")
	if err != nil || c != 10000 {
		t.Fatalf("want 10000, got %v, err=%v", c, err)
	}
}

func TestConvertCents(t *testing.T) {
	r := ExampleRates()
	usd10, _ := ParseToCents("10")
	idr := Key("USD", "IDR")
	if r[idr] == nil {
		t.Fatal("missing rate USD->IDR")
	}
	got, err := ConvertCents("USD", "IDR", usd10, r)
	if err != nil {
		t.Fatal(err)
	}
	// 10 USD * 15000 = 150000 IDR → in cents = *100 = 15,000,000
	if got != 15000000 {
		t.Fatalf("want 15000000 cents, got %v", got)
	}
}
