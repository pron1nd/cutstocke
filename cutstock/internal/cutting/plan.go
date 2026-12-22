package cutting

import "errors"

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrPartTooBig   = errors.New("part does not fit the sheet")
)

// Size — габариты листа или детали в миллиметрах.
type Size struct {
	Width  int // поперёк бухты
	Length int // вдоль бухты
}

// Row — ряд деталей поперёк листа. Length равна длине самой длинной детали.
type Row struct {
	Length int
	Parts  []Size
}

// Sheet — один лист, отрезанный от бухты. Length — длина отреза.
type Sheet struct {
	Length int
	Rows   []Row
}

// Fill считает, сколько процентов площади листа занимают детали.
func Fill(sheet Size, parts []Size) float64 {
	return 0 // твой код
}

// Plan раскладывает детали по листам. maxSheet — самый большой лист,
// gap — зазор между деталями.
func Plan(maxSheet Size, gap int, parts []Size) ([]Sheet, error) {
	if gap < 0 {
	return nil, ErrInvalidInput
}
	return nil, nil // твой код
}