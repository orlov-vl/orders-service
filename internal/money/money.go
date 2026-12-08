package money

import (
	"fmt"
	"strconv"
	"strings"
)

func ParsePrice(s string) (int64, error) {
	if strings.Contains(s, "-") || strings.Contains(s, "+") {
		return 0, fmt.Errorf("неккоректный формат цены, цена не может быть отрицательной: %s", s)
	}
	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return 0, fmt.Errorf("неккоректный формат цены: %s", s)
	}

	partInt, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("неккоректный формат цены: %s", err)
	}

	if len(parts) == 2 {
		partFloat, err := strconv.Atoi(parts[1])
		if err != nil {
			return 0, fmt.Errorf("неккоректный формат цены: %s", err)
		}
		if len((parts[1])) > 2 {
			return 0, fmt.Errorf("после точки должно быть две цифры, а не %d", len((parts[1])))
		}
		if len((parts[1])) == 1 {
			partFloat = partFloat * 10
		}
		return int64(partInt*100 + partFloat), nil
	}

	return int64(partInt * 100), nil
}
