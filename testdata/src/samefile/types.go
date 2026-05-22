package samefile

// M is declared here; its methods live in a different file — violation.
type M struct{}

// N has both declaration and methods in this file — no violation.
type N struct{}

func (n *N) OK() {}
