package goplaterfuncs

import "github.com/codeshelldev/goplater/pkg/gplt/plugins"

var FuncSet = plugins.NewFuncSet(
	readFunc, 
	readRawFunc, 
	readArgsFunc, 

	outputToFunc,

	writeFunc,
	appendFileFunc,

	fsExistsFunc,
	isFileFunc,
	isDirFunc,

	listDirFunc,
	walkDirFunc,
	mkdirFunc,
	fsRemoveFunc,

	joinPathFunc,
	basePathFunc,
	pathDirFunc,
	fileExtFunc,

	absPathFunc,
	relPathFunc,
)