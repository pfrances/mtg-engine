//go:build !enginecheck

package engine

// checkTable checks nothing: the build tag enginecheck has it compare the characteristics worked out since something last changed with those computed from scratch.
func (*Game) checkTable() {}
