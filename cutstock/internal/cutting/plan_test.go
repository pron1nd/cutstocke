package cutting
 
import (
	"errors"
	"math"
	"reflect"
	"testing"
)
 
// Самый большой лист: ширина бухты 1250 мм, длина не больше 2500 мм.
var maxSheet = Size{Width: 1250, Length: 2500}
 
func TestPlanErrors(t *testing.T) {
	ok := Size{Width: 100, Length: 100}
 
	tests := []struct {
		name  string
		sheet Size
		gap   int
		parts []Size
		want  error
	}{
		{"нулевая ширина листа", Size{0, 2500}, 5, []Size{ok}, ErrInvalidInput},
		{"отрицательная длина листа", Size{1250, -1}, 5, []Size{ok}, ErrInvalidInput},
		{"отрицательный зазор", maxSheet, -1, []Size{ok}, ErrInvalidInput},
		{"нулевая ширина детали", maxSheet, 5, []Size{ok, {0, 100}}, ErrInvalidInput},
		{"нулевая длина детали", maxSheet, 5, []Size{ok, {100, 0}}, ErrInvalidInput},
		{"деталь шире листа", maxSheet, 5, []Size{ok, {1251, 100}}, ErrPartTooBig},
		{"деталь длиннее листа", maxSheet, 5, []Size{ok, {100, 2501}}, ErrPartTooBig},
	}
 
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Plan(tt.sheet, tt.gap, tt.parts)
			if !errors.Is(err, tt.want) {
				t.Errorf("ошибка = %v, ожидалась %v", err, tt.want)
			}
		})
	}
}
 
func TestFill(t *testing.T) {
	tests := []struct {
		name  string
		sheet Size
		parts []Size
		want  float64
	}{
		{"пустой лист", maxSheet, nil, 0},
		{"одна деталь", maxSheet, []Size{{600, 1000}}, 19.2},
		{"лист занят целиком", maxSheet, []Size{{1250, 2500}}, 100},
		{"четыре детали на листе 1250 × 2305", Size{1250, 2305}, []Size{{600, 1500}, {600, 1500}, {600, 800}, {600, 800}}, 95.7918},
	}
 
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Fill(tt.sheet, tt.parts)
			if math.Abs(got-tt.want) > 0.001 {
				t.Errorf("Fill() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}
 
func TestPlan(t *testing.T) {
	tests := []struct {
		name  string
		gap   int
		parts []Size
		want  []Sheet
	}{
		{
			name: "нет деталей",
			gap:  5,
		},
		{
			name:  "одна деталь",
			gap:   5,
			parts: []Size{{600, 1000}},
			want: []Sheet{
				{Length: 1000, Rows: []Row{{Length: 1000, Parts: []Size{{600, 1000}}}}},
			},
		},
		{
			name:  "без зазора две половины входят в один лист",
			gap:   0,
			parts: []Size{{625, 2500}, {625, 2500}},
			want: []Sheet{
				{Length: 2500, Rows: []Row{{Length: 2500, Parts: []Size{{625, 2500}, {625, 2500}}}}},
			},
		},
		{
			name:  "из-за зазора две половины не входят",
			gap:   5,
			parts: []Size{{625, 2500}, {625, 2500}},
			want: []Sheet{
				{Length: 2500, Rows: []Row{{Length: 2500, Parts: []Size{{625, 2500}}}}},
				{Length: 2500, Rows: []Row{{Length: 2500, Parts: []Size{{625, 2500}}}}},
			},
		},
		{
			name:  "короткая деталь встаёт в ряд к длинной",
			gap:   5,
			parts: []Size{{400, 500}, {800, 2000}},
			want: []Sheet{
				{Length: 2000, Rows: []Row{{Length: 2000, Parts: []Size{{800, 2000}, {400, 500}}}}},
			},
		},
		{
			name:  "два ряда на одном листе",
			gap:   5,
			parts: []Size{{600, 800}, {600, 1500}, {600, 1500}, {600, 800}},
			want: []Sheet{
				{Length: 2305, Rows: []Row{
					{Length: 1500, Parts: []Size{{600, 1500}, {600, 1500}}},
					{Length: 800, Parts: []Size{{600, 800}, {600, 800}}},
				}},
			},
		},
		{
			name:  "последняя деталь возвращается на первый лист",
			gap:   5,
			parts: []Size{{1000, 900}, {1200, 1500}, {1200, 1200}},
			want: []Sheet{
				{Length: 2405, Rows: []Row{
					{Length: 1500, Parts: []Size{{1200, 1500}}},
					{Length: 900, Parts: []Size{{1000, 900}}},
				}},
				{Length: 1200, Rows: []Row{
					{Length: 1200, Parts: []Size{{1200, 1200}}},
				}},
			},
		},
	}
 
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Plan(maxSheet, tt.gap, tt.parts)
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Plan() = %+v\nожидалось %+v", got, tt.want)
			}
		})
	}
}
 
// Функция не должна менять срез, который ей передали.
func TestPlanKeepsInput(t *testing.T) {
	parts := []Size{{400, 500}, {800, 2000}}
	if _, err := Plan(maxSheet, 5, parts); err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if want := []Size{{400, 500}, {800, 2000}}; !reflect.DeepEqual(parts, want) {
		t.Errorf("входной срез изменился: %v, было %v", parts, want)
	}
}
 