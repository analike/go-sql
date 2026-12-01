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
	values  []any
	numbers []int
	lastNo  int
}

func (s *Insert) WithValue(val any) *Insert {
	s.values = append(s.values, val)
	s.lastNo++
	s.numbers = append(s.numbers, s.lastNo)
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

func (s *Insert) AddValue(val any) string {
	s.lastNo++
	s.values = append(s.values, val)
	return fmt.Sprintf("$%d", s.lastNo)
}

func (s *Insert) GetValues() []any {
	return s.values
}

func (s *Insert) GetPlaceholders() string {
	var (
		bag []string
	)
	for _, no := range s.numbers {
		bag = append(bag, fmt.Sprintf("$%d", no))
	}
	return strings.Join(bag, ", ")
}
