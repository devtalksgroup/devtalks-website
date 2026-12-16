// Package farsi holds Persian (Farsi) text helpers: Persian digits, search
// normalization, alphabetical ordering and Solar Hijri (Jalali) dates.
package farsi

import (
	"cmp"
	"strconv"
	"strings"
	"time"

	"github.com/jalaali/go-jalaali"
)

// Digits replaces ASCII digits with Persian digits: "2024" -> "۲۰۲۴".
func Digits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '۰' + r - '0'
		}
		return r
	}, s)
}

// Number formats n with Persian digits.
func Number(n int) string { return Digits(strconv.Itoa(n)) }

// normalizer folds Arabic letter variants into Persian ones, drops ZWNJ and
// direction marks, and turns Persian/Arabic digits into ASCII.
var normalizer = strings.NewReplacer(
	"ي", "ی", "ى", "ی", "ئ", "ی", "ك", "ک", "ۀ", "ه", "ة", "ه",
	"أ", "ا", "إ", "ا", "آ", "ا", "ؤ", "و",
	"\u200c", "", "\u200e", "", "\u200f", "",
	"۰", "0", "۱", "1", "۲", "2", "۳", "3", "۴", "4", "۵", "5", "۶", "6", "۷", "7", "۸", "8", "۹", "9",
	"٠", "0", "١", "1", "٢", "2", "٣", "3", "٤", "4", "٥", "5", "٦", "6", "٧", "7", "٨", "8", "٩", "9",
)

// Normalize prepares text for matching: lower case, Persian letter and digit
// variants folded, ZWNJ removed and whitespace collapsed, so "هم‌بنیان‌گذار",
// "همبنیانگذار" and "هم‌بنيان‌گذار" compare equal.
func Normalize(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(normalizer.Replace(s))), " ")
}

// Unicode order puts پ چ ژ گ after the Arabic block, so Compare ranks
// letters by their position in the Persian alphabet instead.
var rank = func() map[rune]int {
	m := map[rune]int{}
	for i, r := range []rune("ابپتثجچحخدذرزژسشصضطظعغفقکگلمنوهی") {
		m[r] = i + 1
	}
	return m
}()

// Compare orders strings by the Persian alphabet (after Normalize). Spaces
// sort first and non-Persian characters after Persian letters. It returns
// -1, 0 or +1 like strings.Compare, so it can be passed to slices.SortFunc.
func Compare(a, b string) int {
	ar, br := []rune(Normalize(a)), []rune(Normalize(b))
	for i := range min(len(ar), len(br)) {
		if c := cmp.Compare(runeRank(ar[i]), runeRank(br[i])); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(ar), len(br))
}

func runeRank(r rune) int {
	if r == ' ' {
		return 0
	}
	if v, ok := rank[r]; ok {
		return v
	}
	return 100 + int(r)
}

// JalaliDate formats t as a Solar Hijri date, e.g. "۱۸ آذر ۱۴۰۵".
func JalaliDate(t time.Time) (string, error) {
	y, m, d, err := jalaali.ToJalaali(t.Year(), t.Month(), t.Day())
	if err != nil {
		return "", err
	}
	return Number(d) + " " + m.String() + " " + Number(y), nil
}
