package tests

import (
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/core"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/core/funcs"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/core/funcs/resolvers"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/std"
	"github.com/codeshelldev/goplater/pkg/gplt/utils/testutils"
)

var tester = testutils.NewTester(append(
	append(
		std.Bundle(), 
		std.BundlePriviliged()...
	),

	core.Bundle(
		funcs.WithResolvers(resolvers.NewHttpResolver()),
		funcs.WithSandbox(std.Bundle()...),
	)...
))