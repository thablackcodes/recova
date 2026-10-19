package money

import "testing"

func TestFromMajor(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"0", 0},
		{"1", 100},
		{"1.5", 150},
		{"1500.25", 150025},
		{"0.09", 9},
		{"-2.10", -210},
	}
	for _, c := range cases {
		m, err := FromMajor(c.in, NGN)
		if err != nil {
			t.Fatalf("FromMajor(%q): %v", c.in, err)
		}
		if m.AmountMinor() != c.want {
			t.Errorf("FromMajor(%q) = %d, want %d", c.in, m.AmountMinor(), c.want)
		}
	}
}

func TestAddRejectsCurrencyMismatch(t *testing.T) {
	_, err := New(100, NGN).Add(New(100, Currency("USD")))
	if err != ErrCurrencyMismatch {
		t.Fatalf("want ErrCurrencyMismatch, got %v", err)
	}
}

func TestString(t *testing.T) {
	if got := New(150025, NGN).String(); got != "1500.25 NGN" {
		t.Fatalf("String = %q", got)
	}
}
