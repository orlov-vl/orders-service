package money

import (
	"testing"
)

func TestParsePrice(t *testing.T) {

	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		{name: "целое число", input: "12", want: 1200, wantErr: false},
		{name: "один знак после точки", input: "12.5", want: 1250, wantErr: false},
		{name: "два знака после точки", input: "12.55", want: 1255, wantErr: false},
		{name: "ведущий ноль в копейках", input: "12.05", want: 1205, wantErr: false},
		{name: "ноль рублей и копейки", input: "0.99", want: 99, wantErr: false},
		{name: "ноль", input: "0", want: 0, wantErr: false},
		{name: "ноль вначале", input: "07", want: 700, wantErr: false},
		{name: "максимально возможная цена (граница int64)", input: "92233720368547758.07", want: 9223372036854775807, wantErr: false},
		
		{name: "переполнение на 1 копейку при сложении", input: "92233720368547758.08", want: 0, wantErr: true},
		{name: "переполнение рублей при умножении на 100", input: "92233720368547759", want: 0, wantErr: true},
		{name: "огромное число (переполнение самого Atoi)", input: "99999999999999999999999", want: 0, wantErr: true},
		{name: "отрицательная цена", input: "-12.5", want: 0, wantErr: true},
		{name: "пустая строка", input: "", want: 0, wantErr: true},
		{name: "буквы вместо цифр", input: "abc", want: 0, wantErr: true},
		{name: "две точки", input: "12.5.0", want: 0, wantErr: true},
		{name: "слишком много знаков после точки", input: "12.555", want: 0, wantErr: true},
		{name: "ничего после точки", input: "12.", want: 0, wantErr: true},
		{name: "ничего до точки", input: ".50", want: 0, wantErr: true},
		{name: "плюс в дробной части", input: "12.+5", want: 0, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePrice(tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParsePrice(%q) ошибка = %v, ожидалась ошибка = %v", tt.input, err, tt.wantErr)
				return
			}

			if !tt.wantErr && got != tt.want {
				t.Errorf("ParsePrice(%q) = %d, ожидалось %d", tt.input, got, tt.want)
			}
		})
	}
}
