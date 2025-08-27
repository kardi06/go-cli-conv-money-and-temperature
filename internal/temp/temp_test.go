package temp

import "testing"

func TestConvert_CF(t *testing.T) {
	got, err := Convert(C, F, 100)
	if err != nil {
		t.Fatal(err)
	}

	if int(got+0.5) != 212 {
		t.Fatalf("want ~212F, got %v", got)
	}
}

func TestConvert_KC(t *testing.T) {
	got, err := Convert(K, C, 273.15)
	if err != nil {
		t.Fatal(err)
	}

	if got < -1e-9 || got > 1e-9 {
		t.Fatalf("want ~0C, got %v", got)
	}
}

func TestBelowAbsoluteZero(t *testing.T) {
	if _, err := Convert(C, K, -300); err == nil {
		t.Fatal("expected error for below absolute zero")
	}
}
