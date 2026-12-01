package std

import (
	"github.com/codeshelldev/goplater/pkg/gplt"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/std/container"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/std/conversion"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/std/debug"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/std/encoding"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/std/hash"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/std/http"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/std/json"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/std/math"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/std/regex"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins/std/strings"
)

func Bundle() []gplt.Plugin {
	return []gplt.Plugin{
		encoding.FuncSet,
		hash.FuncSet,
		container.FuncSet,
		conversion.FuncSet,
		json.FuncSet,
		regex.FuncSet,
		strings.FuncSet,
		math.FuncSet,
		debug.FuncSet,
	}
}

func BundlePrivileged() []gplt.Plugin {
	return []gplt.Plugin{
		http.FuncSet,
	}
}