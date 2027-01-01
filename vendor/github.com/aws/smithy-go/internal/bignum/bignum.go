// Package bignum converts between [smithy.BigDecimal] / *big.Int and the
// various wire representations Smithy protocols use for the bigInteger and
// bigDecimal shapes.
//
// bigInteger maps directly to *big.Int. Its text conversions (SetString /
// Append) have no size limit and don't understand exponent notation, so this
// package wraps them in ParseInteger and FormatInteger, the single call sites
// the codecs use.
//
// bigDecimal maps to [smithy.BigDecimal], which already holds a mantissa and
// exponent, so there's no decomposition step. This package's job for decimals
// is formatting/parsing the plain decimal text that JSON, XML, query, and
// httpbinding all carry it as.
package bignum

import (
	"bytes"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"sync"

	"github.com/aws/smithy-go"
)

// MaxConversionDigits is the largest number of decimal digits a bigInteger or
// a bigDecimal coefficient may have when it is converted from decimal text.
//
// Converting between decimal digits and a binary integer takes more time per
// digit as the number grows, so an unbounded limit would let a small response
// cost an arbitrary amount of CPU. The limit counts digits from the first
// nonzero digit and includes trailing zeros. Zero counts as one digit.
const MaxConversionDigits = 4300

func errTooManyDigits(text []byte) error {
	return fmt.Errorf("number exceeds %d digits: %.32q", MaxConversionDigits, text)
}

func errNotWholeNumber(text []byte) error {
	return fmt.Errorf("decimal number is not a whole number: %.32q", text)
}

// ParseInteger parses decimal text for a whole number into a big.Int.
//
// Exponent notation and a fractional part are accepted when the text still
// denotes a whole number, so "12E2" is 1200 and "120E-1" is 12, but "12E-1" is
// an error. The digit count of the result is checked against
// [MaxConversionDigits] before it is expanded, so "1E5000" is rejected without
// building 5,000 digits.
func ParseInteger(text []byte) (*big.Int, error) {
	if !hasPointOrExponent(text) {
		return parseIntegerDigits(text)
	}

	n, err := scanDecimal(text)
	if err != nil {
		return nil, err
	}

	sig := trimLeadingZeros(n.digits)
	if len(sig) == 0 {
		return new(big.Int), nil
	}

	// The value is sig * 10**shift. An exponent this negative drops more
	// digits than the text can have, and would overflow the subtraction.
	if n.exp < math.MinInt64+int64(n.frac) {
		return nil, errNotWholeNumber(text)
	}
	shift := n.exp - int64(n.frac)
	if shift >= 0 {
		if shift > MaxConversionDigits-int64(len(sig)) {
			return nil, errTooManyDigits(text)
		}
		sig = append(sig, bytes.Repeat([]byte{'0'}, int(shift))...)
	} else {
		if shift < -int64(len(sig)) {
			return nil, errNotWholeNumber(text)
		}
		drop := -shift
		if !allZeros(sig[int64(len(sig))-drop:]) {
			return nil, errNotWholeNumber(text)
		}
		sig = sig[:int64(len(sig))-drop]
	}

	v, err := parseIntegerDigits(sig)
	if err != nil {
		return nil, err
	}
	if n.neg {
		v.Neg(v)
	}
	return v, nil
}

func parseIntegerDigits(text []byte) (*big.Int, error) {
	digits := text
	if len(digits) > 0 && (digits[0] == '-' || digits[0] == '+') {
		digits = digits[1:]
	}
	if len(trimLeadingZeros(digits)) > MaxConversionDigits {
		return nil, errTooManyDigits(text)
	}

	v := new(big.Int)
	if !setDecimal(v, text) {
		return nil, fmt.Errorf("malformed decimal integer %.32q", text)
	}
	return v, nil
}

// setDecimal sets v to the value of the base 10 text. A value that fits an int64
// skips [big.Int.SetString], which allocates a reader as it scans.
func setDecimal(v *big.Int, text []byte) bool {
	// every value of 18 digits fits
	if len(text) > 0 && len(text) <= 18 {
		if n, err := strconv.ParseInt(string(text), 10, 64); err == nil {
			v.SetInt64(n)
			return true
		}
	}
	_, ok := v.SetString(string(text), 10)
	return ok
}

// ParseIntegerStrict is like [ParseInteger] but accepts only the bigInteger
// string grammar of rpcv2Json: an optional minus sign, then either a single
// zero or a nonzero digit followed by any digits. Plus signs, leading zeros,
// decimal points and exponents are errors.
func ParseIntegerStrict(text []byte) (*big.Int, error) {
	if !isStrictInteger(text) {
		return nil, fmt.Errorf("malformed bigInteger %.32q", text)
	}
	return parseIntegerDigits(text)
}

// FormatInteger renders a big.Int as decimal integer text. A value with more
// than [MaxConversionDigits] digits is an error.
func FormatInteger(v *big.Int) ([]byte, error) {
	return AppendInteger(nil, v)
}

// AppendInteger is [FormatInteger], appending to dst. On error dst is not
// returned.
func AppendInteger(dst []byte, v *big.Int) ([]byte, error) {
	// a value that fits an int64 is far within the limit, and formats without
	// the allocations of [big.Int.Append]
	if v.IsInt64() {
		return strconv.AppendInt(dst, v.Int64(), 10), nil
	}
	if err := checkMagnitude(v); err != nil {
		return nil, err
	}
	return v.Append(dst, 10), nil
}

var maxMagnitude = sync.OnceValue(func() *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(MaxConversionDigits), nil)
})

// checkMagnitude fails for values with more than [MaxConversionDigits] digits.
// 10**MaxConversionDigits is the smallest magnitude that has too many.
func checkMagnitude(v *big.Int) error {
	if v.CmpAbs(maxMagnitude()) >= 0 {
		return fmt.Errorf("number exceeds %d digits", MaxConversionDigits)
	}
	return nil
}

// ParseDecimal parses decimal text (with optional exponent notation) into a
// [smithy.BigDecimal].
//
// The parse preserves scale: "1.50" yields Mantissa 150, Exp -2, not Mantissa
// 15, Exp -1. Exponent notation is folded into the returned exponent, so
// "1.5e-3" yields Mantissa 15, Exp -4. The exponent is not expanded, so a
// large one costs nothing beyond the digits of the mantissa. An exponent that
// does not fit an int64 is an error, as is a coefficient with more than
// [MaxConversionDigits] digits.
func ParseDecimal(text []byte) (smithy.BigDecimal, error) {
	n, err := scanDecimal(text)
	if err != nil {
		return smithy.BigDecimal{}, err
	}

	if n.exp < math.MinInt64+int64(n.frac) {
		return smithy.BigDecimal{}, fmt.Errorf("malformed decimal number %.32q: exponent out of range", text)
	}

	sig := trimLeadingZeros(n.digits)
	if len(sig) > MaxConversionDigits {
		return smithy.BigDecimal{}, errTooManyDigits(text)
	}

	m := new(big.Int)
	if len(sig) > 0 {
		setDecimal(m, sig)
	}
	if n.neg {
		m.Neg(m)
	}
	return smithy.BigDecimal{Mantissa: m, Exp: n.exp - int64(n.frac)}, nil
}

// ParseDecimalStrict is like [ParseDecimal] but accepts only the bigDecimal
// string grammar of rpcv2Json: a strict bigInteger, then an optional fraction
// of one or more digits, then an optional exponent.
func ParseDecimalStrict(text []byte) (smithy.BigDecimal, error) {
	if !isStrictDecimal(text) {
		return smithy.BigDecimal{}, fmt.Errorf("malformed bigDecimal %.32q", text)
	}
	return ParseDecimal(text)
}

// decimalText is the parsed form of decimal text, before any limits apply.
type decimalText struct {
	neg    bool
	digits []byte // whole and fraction digits, with the point removed
	frac   int    // number of fraction digits
	exp    int64  // exponent after e or E, zero if absent
}

func scanDecimal(text []byte) (decimalText, error) {
	s := string(text)
	var n decimalText
	if len(s) == 0 {
		return n, fmt.Errorf("empty decimal number")
	}

	i := 0
	if s[i] == '+' || s[i] == '-' {
		n.neg = s[i] == '-'
		i++
	}

	n.digits = make([]byte, 0, len(s)-i)

	var sawDigit, sawDot bool
	for ; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			sawDigit = true
			n.digits = append(n.digits, c)
			if sawDot {
				n.frac++
			}
		case c == '.':
			if sawDot {
				return n, fmt.Errorf("malformed decimal number %.32q", s)
			}
			sawDot = true
		case c == 'e' || c == 'E':
			if !sawDigit {
				return n, fmt.Errorf("malformed decimal number %.32q", s)
			}
			exp, err := parseExponent(s[i+1:])
			if err != nil {
				return n, fmt.Errorf("malformed decimal number %.32q: %w", s, err)
			}
			n.exp = exp
			return n, nil
		default:
			return n, fmt.Errorf("malformed decimal number %.32q", s)
		}
	}

	if !sawDigit {
		return n, fmt.Errorf("malformed decimal number %.32q", s)
	}
	return n, nil
}

func hasPointOrExponent(text []byte) bool {
	for _, c := range text {
		if c == '.' || c == 'e' || c == 'E' {
			return true
		}
	}
	return false
}

func trimLeadingZeros(digits []byte) []byte {
	for len(digits) > 0 && digits[0] == '0' {
		digits = digits[1:]
	}
	return digits
}

func allZeros(digits []byte) bool {
	for _, c := range digits {
		if c != '0' {
			return false
		}
	}
	return true
}

// isStrictInteger reports whether text matches ["-"] ("0" / %x31-39 *DIGIT).
func isStrictInteger(text []byte) bool {
	n, ok := strictIntegerLen(text)
	return ok && n == len(text)
}

// strictIntegerLen returns the length of the strict integer prefix of text.
func strictIntegerLen(text []byte) (int, bool) {
	i := 0
	if i < len(text) && text[i] == '-' {
		i++
	}
	if i >= len(text) || text[i] < '0' || text[i] > '9' {
		return 0, false
	}
	if text[i] == '0' {
		return i + 1, true
	}
	for i < len(text) && text[i] >= '0' && text[i] <= '9' {
		i++
	}
	return i, true
}

// isStrictDecimal reports whether text matches
// big-integer ["." 1*DIGIT] [("e" / "E") ["+" / "-"] 1*DIGIT].
func isStrictDecimal(text []byte) bool {
	i, ok := strictIntegerLen(text)
	if !ok {
		return false
	}

	if i < len(text) && text[i] == '.' {
		i++
		start := i
		for i < len(text) && text[i] >= '0' && text[i] <= '9' {
			i++
		}
		if i == start {
			return false
		}
	}

	if i < len(text) && (text[i] == 'e' || text[i] == 'E') {
		i++
		if i < len(text) && (text[i] == '+' || text[i] == '-') {
			i++
		}
		start := i
		for i < len(text) && text[i] >= '0' && text[i] <= '9' {
			i++
		}
		if i == start {
			return false
		}
	}

	return i == len(text)
}

func parseExponent(s string) (int64, error) {
	if len(s) == 0 {
		return 0, fmt.Errorf("missing exponent")
	}
	i := 0
	neg := false
	if s[i] == '+' || s[i] == '-' {
		neg = s[i] == '-'
		i++
	}
	if i == len(s) {
		return 0, fmt.Errorf("missing exponent")
	}

	var n uint64
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("malformed exponent")
		}
		d := uint64(c - '0')
		if n > (math.MaxInt64+1-d)/10 {
			return 0, fmt.Errorf("exponent out of range")
		}
		n = n*10 + d
	}

	if neg {
		return -int64(n), nil
	}
	if n > math.MaxInt64 {
		return 0, fmt.Errorf("exponent out of range")
	}
	return int64(n), nil
}

// FormatDecimal renders a [smithy.BigDecimal] as decimal text that preserves
// both its mantissa and its scale.
//
// The text matches Java's BigDecimal.toString. A value with a non-positive
// Exp whose adjusted exponent is at least -6 is written in plain notation, so
// Mantissa 150 with Exp -2 renders as "1.50". Any other value is written in
// scientific notation, so Mantissa 1 with Exp 12 renders as "1E+12" and
// reading that back yields the same Exp. Output size is proportional to the
// mantissa, never to the exponent. A mantissa with more than
// [MaxConversionDigits] digits is an error.
func FormatDecimal(v smithy.BigDecimal) ([]byte, error) {
	if v.Mantissa == nil {
		return nil, fmt.Errorf("bigDecimal has nil Mantissa")
	}
	if err := checkMagnitude(v.Mantissa); err != nil {
		return nil, err
	}

	var digits []byte
	if v.Mantissa.IsInt64() {
		digits = strconv.AppendInt(make([]byte, 0, 24), v.Mantissa.Int64(), 10)
	} else {
		digits = v.Mantissa.Append(make([]byte, 0, 24), 10)
	}
	neg := v.Mantissa.Sign() < 0
	if neg {
		digits = digits[1:]
	}

	out := make([]byte, 0, len(digits)+8)
	if neg {
		out = append(out, '-')
	}

	if v.Exp == 0 {
		return append(out, digits...), nil
	}

	// adjusted is the exponent of the most significant digit.
	if v.Exp < 0 && v.Exp >= -int64(len(digits))-5 {
		frac := int(-v.Exp)
		if frac < len(digits) {
			out = append(out, digits[:len(digits)-frac]...)
			out = append(out, '.')
			return append(out, digits[len(digits)-frac:]...), nil
		}

		out = append(out, '0', '.')
		for i := 0; i < frac-len(digits); i++ {
			out = append(out, '0')
		}
		return append(out, digits...), nil
	}

	out = append(out, digits[0])
	if len(digits) > 1 {
		out = append(out, '.')
		out = append(out, digits[1:]...)
	}

	adjusted := new(big.Int).Add(big.NewInt(v.Exp), big.NewInt(int64(len(digits)-1)))
	out = append(out, 'E')
	if adjusted.Sign() >= 0 {
		out = append(out, '+')
	}
	return adjusted.Append(out, 10), nil
}
