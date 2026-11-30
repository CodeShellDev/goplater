package encoding

import "github.com/codeshelldev/goplater/pkg/gplt/plugins"

var FuncSet = plugins.NewFuncSet(
	base64EncodeFunc, 
	base64DecodeFunc,

	hexEncodeFunc,
	hexDecodeFunc,
)
