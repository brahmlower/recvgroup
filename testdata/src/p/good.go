package p

type A struct{}
type B struct{}
type C[T any] struct{}

// Non-method function between groups — must not trigger.
func helper() {}

func (a *A) First()  {}
func (a *A) Second() {}

func anotherHelper() {}

func (b B) Only() {}

func (c *C[T]) Do() {}
func (c *C[T]) Go() {}
