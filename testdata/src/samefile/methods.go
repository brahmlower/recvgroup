package samefile

func (m *M) Do() {}  // want `method on M must be in the same file as the type declaration`
func (m *M) Go() {}  // want `method on M must be in the same file as the type declaration`
