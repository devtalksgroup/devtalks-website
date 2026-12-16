package farsi

import (
	"slices"
	"testing"
	"time"
)

func TestDigits(t *testing.T) {
	if got := Digits("از 2013 تا 2026"); got != "از ۲۰۱۳ تا ۲۰۲۶" {
		t.Errorf("Digits = %q", got)
	}
	if got := Number(120); got != "۱۲۰" {
		t.Errorf("Number = %q", got)
	}
}

func TestNormalize(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"هم\u200cبنیان\u200cگذار", "همبنیانگذار"},
		{"هم\u200cبنيان\u200cگذار", "همبنیانگذار"},
		{"كرمان", "کرمان"},
		{"  Go   Developer ", "go developer"},
		{"۲۰۱۵ و ٢٠١٦", "2015 و 2016"},
		{"آماده", "اماده"},
	} {
		if got := Normalize(tc.in); got != tc.want {
			t.Errorf("Normalize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestCompare(t *testing.T) {
	names := []string{"محمد لشکری", "سید محمد", "پویا", "بهار", "سلمان", "گلناز", "کاوه", "Zed", "محمد حسین"}
	slices.SortFunc(names, Compare)
	want := []string{"بهار", "پویا", "سلمان", "سید محمد", "کاوه", "گلناز", "محمد حسین", "محمد لشکری", "Zed"}
	if !slices.Equal(names, want) {
		t.Errorf("sorted = %v, want %v", names, want)
	}
	if Compare("علی", "علي") != 0 {
		t.Error("Arabic yeh should compare equal to Persian yeh")
	}
}

func TestJalaliDate(t *testing.T) {
	for _, tc := range []struct{ date, want string }{
		{"2024-03-20", "۱ فروردین ۱۴۰۳"},
		{"2025-12-21", "۳۰ آذر ۱۴۰۴"},
		{"2026-12-09", "۱۸ آذر ۱۴۰۵"},
		{"2027-03-21", "۱ فروردین ۱۴۰۶"},
	} {
		d, _ := time.Parse(time.DateOnly, tc.date)
		if got, err := JalaliDate(d); err != nil || got != tc.want {
			t.Errorf("JalaliDate(%s) = %q, %v; want %q", tc.date, got, err, tc.want)
		}
	}
}
