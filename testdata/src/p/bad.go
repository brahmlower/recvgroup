package p

type X struct{}
type Y struct{}

func (x *X) First() {}

func (y *Y) Only() {}

func (x *X) Second() {} // want `methods of X are not grouped: interrupted at line 8`

type V struct{}
type W struct{}

func (v V) VFirst() {}

func (w W) WOnly() {}

func (v V) VSecond() {} // want `methods of V are not grouped: interrupted at line 17`

type G[T any] struct{}
type H struct{}

func (g *G[T]) GFirst() {}

func (h *H) HOnly() {}

func (g *G[T]) GSecond() {} // want `methods of G are not grouped: interrupted at line 26`

type P struct{}
type Q struct{}
type R struct{}

func (p *P) PFirst() {}

func (q *Q) QFirst() {}

func (r *R) ROnly() {}

func (p *P) PSecond() {} // want `methods of P are not grouped: interrupted at line 36`
func (q *Q) QSecond() {} // want `methods of Q are not grouped: interrupted at line 38`
