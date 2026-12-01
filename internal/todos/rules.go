package todos

import (
	"errors"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // the binary must not depend on system zoneinfo
	"unicode"
)

// ErrInvalid is wrapped by every error that a bad action or target causes.
var ErrInvalid = errors.New("invalid")

var ist = func() *time.Location {
	l, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		panic(err)
	}
	return l
}()

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalid}, args...)...)
}

// Today is the date of now in Asia/Kolkata, as "YYYY-MM-DD".
func Today(now time.Time) string { return now.In(ist).Format(time.DateOnly) }

func cleanTitle(s string) (string, error) {
	// Same set as the TypeScript twin: Unicode white space (incl. U+0085) and U+FEFF.
	s = strings.TrimFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == '\uFEFF' })
	if s == "" {
		return "", invalid("title is empty")
	}
	return s, nil
}

func dateArg(d *string) (string, error) {
	if d == nil {
		return "", invalid("date is missing")
	}
	if _, err := time.Parse(time.DateOnly, *d); err != nil {
		return "", invalid("date %q is not YYYY-MM-DD", *d)
	}
	return *d, nil
}
