package want_spec

// tell_if.go — the condition of a tell (CapabilityTell.If): what must hold of
// the want's state, or of an item of its answer, for it to be told.
//
//	weekly_pct >= 80                     a number compared (>=, <=, >, <)
//	status == Approved / status != done  a value, as words
//	subject ~ チェックイン|搭乗            a regular expression found in it
//	authorized / !done                   a field that holds, or does not
//	!done && text ~ レビュー               all of them
//
// A field read is told as it is: a number for a number, else its words; one
// not there holds nothing (and holds "!field").

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type tellCond struct {
	field, op, value string
	not              bool
	re               *regexp.Regexp
	num              float64
	isNum            bool
}

var tellOps = []string{">=", "<=", "!=", "==", "~", ">", "<"}

// parseTellIf reads an If; an error says what is wrong in it.
func parseTellIf(expr string) ([]tellCond, error) {
	var out []tellCond
	for _, part := range strings.Split(expr, "&&") {
		p := strings.TrimSpace(part)
		if p == "" {
			return nil, fmt.Errorf("if %q: an empty condition", expr)
		}
		c := tellCond{}
		for _, op := range tellOps {
			if i := strings.Index(p, op); i > 0 {
				c.field, c.op, c.value = strings.TrimSpace(p[:i]), op, strings.TrimSpace(p[i+len(op):])
				break
			}
		}
		if c.op == "" {
			c.field = p
			if strings.HasPrefix(p, "!") {
				c.not, c.field = true, strings.TrimSpace(p[1:])
			}
		}
		if c.field == "" || strings.ContainsAny(c.field, " \t") {
			return nil, fmt.Errorf("if %q: %q names no field", expr, p)
		}
		c.value = strings.Trim(c.value, `"'`)
		switch c.op {
		case "~":
			re, err := regexp.Compile(c.value)
			if err != nil {
				return nil, fmt.Errorf("if %q: %v", expr, err)
			}
			c.re = re
		case ">=", "<=", ">", "<":
			n, err := strconv.ParseFloat(c.value, 64)
			if err != nil {
				return nil, fmt.Errorf("if %q: %q is not a number", expr, c.value)
			}
			c.num, c.isNum = n, true
		}
		out = append(out, c)
	}
	return out, nil
}

// TellIfHolds says whether expr holds of the fields field reads. An If
// that cannot be read holds nothing.
func TellIfHolds(expr string, field func(string) any) bool {
	conds, err := parseTellIf(expr)
	if err != nil {
		return false
	}
	for _, c := range conds {
		if !c.holds(field(c.field)) {
			return false
		}
	}
	return true
}

func (c tellCond) holds(v any) bool {
	switch c.op {
	case "":
		return Truthy(v) != c.not
	case "~":
		return v != nil && c.re.MatchString(tellWords(v))
	case "==":
		return v != nil && tellWords(v) == c.value
	case "!=":
		return v == nil || tellWords(v) != c.value
	}
	n, ok := tellNumber(v)
	if !ok {
		return false
	}
	switch c.op {
	case ">=":
		return n >= c.num
	case "<=":
		return n <= c.num
	case ">":
		return n > c.num
	case "<":
		return n < c.num
	}
	return false
}

// Truthy is whether a field's value holds: not false, zero, empty or none.
func Truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case float64:
		return x != 0
	case int:
		return x != 0
	case int64:
		return x != 0
	case string:
		s := strings.TrimSpace(strings.ToLower(x))
		return s != "" && s != "false" && s != "0"
	case []any:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	}
	return true
}

func tellWords(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}

func tellNumber(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case string:
		n, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(x), "%"), 64)
		return n, err == nil
	}
	return 0, false
}

var errNoOnce = errors.New("once: needed when at is left out (else it is told again and again)")
