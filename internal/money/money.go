package money

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func ParsePrice(s string) (int64, error) {
	if strings.Contains(s, "-") || strings.Contains(s, "+") {
		return 0, fmt.Errorf("некорректный формат цены, цена не может быть отрицательной: %s", s)
	}
	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return 0, fmt.Errorf("некорректный формат цены: %s", s)
	}

	partDollar, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("некорректный формат цены: %s", err)
	}
	if partDollar > math.MaxInt64/100 {
		return 0, fmt.Errorf("слишком большое число: %s", s)
	}

	if len(parts) == 2 {
		l := len((parts[1]))
		partCent, err := strconv.Atoi(parts[1])
		if err != nil {
			return 0, fmt.Errorf("некорректный формат цены: %s", err)
		}
		if l > 2 {
			return 0, fmt.Errorf("после точки должно быть две цифры, а не %d", l)
		}
		if l == 1 {
			partCent = partCent * 10
		}
		if partDollar*100 > math.MaxInt64-partCent {
			return 0, fmt.Errorf("слишком большое число: %s", s)
		}
		return int64(partDollar*100 + partCent), nil
	}

	return int64(partDollar * 100), nil
}
