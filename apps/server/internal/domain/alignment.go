package domain

import "math/big"

// Basis includes the entire benchmark protocol. Profile ownership is checked
// before constructing a pair. Equal mode labels alone never prove alignment.
type Basis struct{ Mode, Scope, Precision, Sparsity, Method, Workload string }
type Pair struct {
	Basis
	FPS, Watts *big.Rat
	Ambiguous  bool
}

func (p Pair) Complete() bool {
	return !p.Ambiguous && p.Mode != "" && p.Scope != "" && p.Precision != "" && p.Sparsity != "" && p.Method != "" && p.Workload != "" && p.FPS != nil
}
func (p Pair) Efficiency() (string, bool) {
	if !p.Complete() || p.Watts == nil || p.Watts.Sign() <= 0 {
		return "", false
	}
	return new(big.Rat).Quo(p.FPS, p.Watts).FloatString(4), true
}
