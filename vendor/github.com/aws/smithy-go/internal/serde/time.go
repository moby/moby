package serde

import "time"

// These layouts match the output of FormatDateTime and FormatHTTPDate in the
// public time package.
const (
	dateTimeLayout = "2006-01-02T15:04:05.999Z"
	httpDateLayout = "Mon, 02 Jan 2006 15:04:05 GMT"
)

// AppendDateTime appends v in the date-time format without the intermediate
// string that time.FormatDateTime allocates.
//
// Years of four digits are written directly, which is several times faster than
// [time.Time.AppendFormat] interpreting the layout.
func AppendDateTime(dst []byte, v time.Time) []byte {
	v = v.UTC()
	year, month, day := v.Date()
	if year < 0 || year > 9999 {
		return v.AppendFormat(dst, dateTimeLayout)
	}
	hour, minute, second := v.Clock()

	dst = append2(append2(dst, year/100), year%100)
	dst = append2(append(dst, '-'), int(month))
	dst = append2(append(dst, '-'), day)
	dst = append2(append(dst, 'T'), hour)
	dst = append2(append(dst, ':'), minute)
	dst = append2(append(dst, ':'), second)

	// milliseconds, without trailing zeros
	if ms := v.Nanosecond() / 1e6; ms != 0 {
		dst = append(dst, '.', byte('0'+ms/100))
		if ms%100 != 0 {
			dst = append(dst, byte('0'+ms/10%10))
			if ms%10 != 0 {
				dst = append(dst, byte('0'+ms%10))
			}
		}
	}
	return append(dst, 'Z')
}

// AppendHTTPDate appends v in the http-date format without the intermediate
// string that time.FormatHTTPDate allocates.
func AppendHTTPDate(dst []byte, v time.Time) []byte {
	v = v.UTC()
	year, month, day := v.Date()
	if year < 0 || year > 9999 {
		return v.AppendFormat(dst, httpDateLayout)
	}
	hour, minute, second := v.Clock()

	dst = append(dst, v.Weekday().String()[:3]...)
	dst = append2(append(dst, ',', ' '), day)
	dst = append(append(dst, ' '), month.String()[:3]...)
	dst = append2(append2(append(dst, ' '), year/100), year%100)
	dst = append2(append(dst, ' '), hour)
	dst = append2(append(dst, ':'), minute)
	dst = append2(append(dst, ':'), second)
	return append(dst, " GMT"...)
}

// append2 appends the two digits of n, which is less than 100.
func append2(dst []byte, n int) []byte {
	return append(dst, byte('0'+n/10), byte('0'+n%10))
}
