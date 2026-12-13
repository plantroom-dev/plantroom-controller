package expr

func Truthy(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case int:
		return v != 0
	case float64:
		return v != 0
	case string:
		return v != ""
	default:
		return false
	}
}

func unaryValue(op string, v any) any {
	if op == "!" {
		return !Truthy(v)
	}
	switch n := v.(type) {
	case int:
		if op == "-" {
			return -n
		}
		return n
	case float64:
		if op == "-" {
			return -n
		}
		return n
	}
	return nil
}

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case float64:
		return n, true
	}
	return 0, false
}

func compare[T int | float64 | string](op string, a, b T) bool {
	switch op {
	case "==":
		return a == b
	case "!=":
		return a != b
	case "<":
		return a < b
	case "<=":
		return a <= b
	case ">":
		return a > b
	case ">=":
		return a >= b
	}
	return false
}

func numeric[T int | float64](op string, a, b T) any {
	switch op {
	case "+":
		return a + b
	case "-":
		return a - b
	case "*":
		return a * b
	case "/":
		if b == 0 {
			return nil
		}
		return float64(a) / float64(b)
	default:
		return compare(op, a, b)
	}
}

func binaryValue(op string, a, b any) any {
	if x, ok := a.(int); ok {
		if y, ok := b.(int); ok {
			return numeric(op, x, y)
		}
	}
	x, xok := number(a)
	y, yok := number(b)
	if xok && yok {
		return numeric(op, x, y)
	}
	switch op {
	case "+", "-", "*", "/":
		return nil
	}
	if s, ok := a.(string); ok {
		if t, ok := b.(string); ok {
			return compare(op, s, t)
		}
	}
	equal := a == nil && b == nil
	if v, ok := a.(bool); ok {
		w, ok := b.(bool)
		equal = ok && v == w
	}
	switch op {
	case "==":
		return equal
	case "!=":
		return !equal
	default:
		return false
	}
}
