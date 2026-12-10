package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Field is one position of a five-field cron expression. Set holds every
// value the field can take, already expanded from lists, ranges and steps.
type Field struct {
	Name string
	Min  int
	Max  int
	Any  bool
	Set  map[int]bool
}

// Schedule is a parsed cron expression.
type Schedule struct {
	Expr   string
	Minute Field
	Hour   Field
	Dom    Field
	Month  Field
	Dow    Field
}

var fieldSpecs = []struct {
	name string
	min  int
	max  int
}{
	{"minute", 0, 59},
	{"hour", 0, 23},
	{"day of month", 1, 31},
	{"month", 1, 12},
	{"day of week", 0, 7},
}

// Parse turns a five-field expression into a Schedule.
func Parse(expr string) (*Schedule, error) {
	parts := strings.Fields(expr)
	if len(parts) != 5 {
		return nil, fmt.Errorf("expected 5 fields, got %d", len(parts))
	}
	parsed := make([]Field, len(fieldSpecs))
	for i, spec := range fieldSpecs {
		f, err := parseField(parts[i], spec.name, spec.min, spec.max)
		if err != nil {
			return nil, err
		}
		parsed[i] = f
	}
	s := &Schedule{
		Expr:   strings.Join(parts, " "),
		Minute: parsed[0],
		Hour:   parsed[1],
		Dom:    parsed[2],
		Month:  parsed[3],
		Dow:    parsed[4],
	}
	// Sunday is accepted as either 0 or 7 and stored once as 0.
	if s.Dow.Set[7] {
		delete(s.Dow.Set, 7)
		s.Dow.Set[0] = true
	}
	return s, nil
}

// parseField expands one comma-separated field into its value set.
func parseField(text, name string, min, max int) (Field, error) {
	f := Field{Name: name, Min: min, Max: max, Any: text == "*", Set: map[int]bool{}}
	for _, part := range strings.Split(text, ",") {
		if part == "" {
			return f, fmt.Errorf("%s: empty list item", name)
		}
		step := 1
		body := part
		if i := strings.Index(part, "/"); i >= 0 {
			body = part[:i]
			n, err := strconv.Atoi(part[i+1:])
			if err != nil || n <= 0 {
				return f, fmt.Errorf("%s: bad step in %q", name, part)
			}
			step = n
		}
		lo, hi := min, max
		switch {
		case body == "*":
		case strings.Contains(body, "-"):
			bounds := strings.SplitN(body, "-", 2)
			a, errA := strconv.Atoi(bounds[0])
			b, errB := strconv.Atoi(bounds[1])
			if errA != nil || errB != nil || a > b {
				return f, fmt.Errorf("%s: bad range %q", name, body)
			}
			lo, hi = a, b
		default:
			v, err := strconv.Atoi(body)
			if err != nil {
				return f, fmt.Errorf("%s: bad value %q", name, body)
			}
			lo, hi = v, v
		}
		if lo < min || hi > max {
			return f, fmt.Errorf("%s: %d-%d outside %d-%d", name, lo, hi, min, max)
		}
		for v := lo; v <= hi; v += step {
			f.Set[v] = true
		}
	}
	if len(f.Set) == 0 {
		return f, fmt.Errorf("%s: no values selected", name)
	}
	return f, nil
}
