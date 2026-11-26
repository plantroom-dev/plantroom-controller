package expr

type node struct {
	value   any
	name    string
	offset  int
	op      string
	a, b, c *node
}

type Expression struct {
	root   *node
	source string
}

func (e *Expression) Source() string { return e.source }

func (e *Expression) Eval(resolve func(name string) any) any {
	if e.root == nil {
		return nil
	}

	return e.root.eval(resolve)
}

func (e *Expression) Dependencies() []string {
	var names []string
	seen := make(map[string]bool)

	var visit func(*node)
	visit = func(n *node) {
		switch {
		case n == nil:
			return
		case n.name != "":
			if !seen[n.name] {
				seen[n.name] = true
				names = append(names, n.name)
			}
		case n.op != "":
			visit(n.a)
			visit(n.b)
			visit(n.c)
		}
	}

	visit(e.root)
	return names
}

func (n *node) eval(resolv func(name string) any) any {
	switch {
	case n.name != "":
		if resolv == nil {
			return nil
		}
		return resolv(n.name)
	case n.op != "":
		left := n.a.eval(resolv)
		if n.b == nil {
			return unaryValue(n.op, left)
		}
		switch n.op {
		case "?:":
			if Truthy(left) {
				return n.b.eval(resolv)
			}
			return n.c.eval(resolv)
		case "&&":
			return Truthy(left) && Truthy(n.b.eval(resolv))
		case "||":
			return Truthy(left) || Truthy(n.b.eval(resolv))
		default:
			return binaryValue(n.op, left, n.b.eval(resolv))
		}
	default:
		return n.value
	}
}
