/**
 * @package elr-crawler (2026)
 * @author Emmanuel Analike <emmanuel@analike.dev>
 * @created Sept 07, 2026; 1:33 PM
 */

package sql

import (
	"fmt"
	"strings"
)

type Insert struct {
	values []any
	parts  []string // placeholder ($n) or a Raw SQL fragment
	lastNo int
}

func (s *Insert) format(num int) string {
	return fmt.Sprintf("$%d", num)
}

func (s *Insert) WithValue(val any) *Insert {
	s.values = append(s.values, val)
	s.lastNo++
	s.parts = append(s.parts, s.format(s.lastNo))
	return s
}

func (s *Insert) WithValues(vals ...any) *Insert {
	if len(vals) > 0 {
		for _, val := range vals {
			s.WithValue(val)
		}
	}
	return s
}

func (s *Insert) WithRawValue(raw string) *Insert {
	s.parts = append(s.parts, raw)
	return s
}

// AddValue add an entry to the list of `values` without changing `parts`.
// Useful for cases where a value has to be added to list of parameters but
// not listed in GetPlaceholders.
func (s *Insert) AddValue(val any) string {
	s.lastNo++
	s.values = append(s.values, val)
	return s.format(s.lastNo)
}

func (s *Insert) GetValues() []any {
	return s.values
}

func (s *Insert) GetPlaceholders() string {
	return strings.Join(s.parts, ", ")
}
