package math

import "github.com/codeshelldev/goplater/pkg/gplt/plugins"

var FuncSet = plugins.NewFuncSet(
	addFunc, 
	subFunc, 
	mulFunc, 
	divFunc, 
	modFunc,

	absFunc,
	minFunc,
	maxFunc,
	powFunc,
	roundFunc,
	floorFunc,
	ceilFunc,
	sqrtFunc,
	clampFunc,
)
