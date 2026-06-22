package money

import (
	"fmt"
	"strconv"
	"strings"
)

type Money int64

func (m *Money) UnmarshalJSON(data []byte) error {
	s := string(data)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}
	v, err := parseDecimal(s)
	if err != nil {
		return err
	}
	*m = Money(v)
	return nil
}

func parseDecimal(s string) (int64, error) {
	if strings.HasPrefix(s, "-") {
		return 0, fmt.Errorf("money: negative amount %q", s)
	}
	parts := strings.SplitN(s, ".", 2)
	major, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("money: invalid amount %q", s)
	}
	var minor int64
	if len(parts) == 2 {
		frac := parts[1]
		switch len(frac) {
		case 1:
			frac += "0"
		case 2:
		default:
			return 0, fmt.Errorf("money: amount %q has more than 2 decimal places", s)
		}
		minor, err = strconv.ParseInt(frac, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("money: invalid amount %q", s)
		}
	}
	return major*100 + minor, nil
}
