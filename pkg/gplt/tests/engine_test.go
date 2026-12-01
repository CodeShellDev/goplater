package tests

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"text/template"

	"github.com/codeshelldev/goplater/pkg/gplt"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins"
)

// saves its id on Prepare()
type hookPlugin struct {
	gplt.NoFuncs

	id		string
	calls	*[]string
	err		error
	check	func(rt *gplt.Runtime, root *template.Template)
}

func (p hookPlugin) ID() string {
	return p.id
}

func (p hookPlugin) Prepare(rt *gplt.Runtime, _ *gplt.Context, root *template.Template, _ string) error {
	*p.calls = append(*p.calls, p.id)

	if p.check != nil {
		p.check(rt, root)
	}

	return p.err
}

func renderWith(tmpl string, plugins ...gplt.Plugin) (string, error) {
	e := gplt.NewEngine()
	e.Use(plugins...)

	return e.NewRuntime(gplt.EngineOptions{}).Render("test", tmpl, nil, &gplt.Context{})
}

func testRuntime() *gplt.Runtime {
	return gplt.NewEngine().NewRuntime(gplt.EngineOptions{})
}

func TestUseDedupesByID(t *testing.T) {
	calls := []string{}
	p := hookPlugin{id: "a", calls: &calls}

	_, err := renderWith("", p, p, hookPlugin{id: "a", calls: &calls})
	if err != nil {
		t.Fatal(err)
	}

	if len(calls) != 1 {
		t.Fatalf("Prepare ran %d times, want 1", len(calls))
	}
}

func TestPrepareOrder(t *testing.T) {
	calls := []string{}

	_, err := renderWith("", hookPlugin{id: "a", calls: &calls}, hookPlugin{id: "b", calls: &calls})
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(calls, []string{"a", "b"}) {
		t.Fatalf("got %v, want [a b]", calls)
	}
}

func TestPrepareError(t *testing.T) {
	calls := []string{}
	errBoom := errors.New("boom")

	_, err := renderWith("", hookPlugin{id: "bad", calls: &calls, err: errBoom}, hookPlugin{id: "after", calls: &calls})

	if !errors.Is(err, errBoom) {
		t.Fatalf("got %v, want %v", err, errBoom)
	}

	if !strings.Contains(err.Error(), `"bad"`) {
		t.Fatalf("error does not name the plugin: %v", err)
	}

	if len(calls) != 1 {
		t.Fatalf("hooks after a failing one must not run, got %v", calls)
	}
}

func TestPrepareSeesParsedTemplateAndInput(t *testing.T) {
	calls := []string{}
	tmpl := `{{ define "x" }}{{ end }}`

	p := hookPlugin{id: "a", calls: &calls, check: func(rt *gplt.Runtime, root *template.Template) {
		if root.Lookup("x") == nil {
			t.Error("root template is not parsed yet")
		}

		in := rt.Input()
		if in.Name != "test" || in.Body != tmpl {
			t.Errorf("unexpected input %+v", in)
		}
	}}

	_, err := renderWith(tmpl, p)
	if err != nil {
		t.Fatal(err)
	}
}

func TestNoFuncsPlugin(t *testing.T) {
	calls := []string{}

	out, err := renderWith("hello", hookPlugin{id: "a", calls: &calls})
	if err != nil {
		t.Fatal(err)
	}

	if out != "hello" {
		t.Fatalf("got %q, want %q", out, "hello")
	}
}

func TestFuncSetID(t *testing.T) {
	fx := plugins.NewFunc("x", func() string { return "" })
	fy := plugins.NewFunc("y", func() string { return "" })

	a := plugins.NewFuncSet(fx)
	b := plugins.NewFuncSet(fx)
	c := plugins.NewFuncSet(fy)

	if a.ID() == "" {
		t.Fatal("id is empty")
	}

	if a.ID() != b.ID() {
		t.Errorf("same funcs, different ids: %q, %q", a.ID(), b.ID())
	}

	if a.ID() == c.ID() {
		t.Errorf("different funcs, same id %q", a.ID())
	}

	merged := plugins.MergeFuncSets(a, c)

	if len(merged.GetFuncMap()) != 2 || merged.ID() != plugins.NewFuncSet(fx, fy).ID() {
		t.Errorf("unexpected merge result %q", merged.ID())
	}
}

func TestState(t *testing.T) {
	t.Run("round trip", func(t *testing.T) {
		rt := testRuntime()
		key := gplt.NewStateKey[int]("n")

		gplt.SetState(rt, key, 12)

		got, err := gplt.GetState(rt, key)
		if err != nil || got != 12 {
			t.Fatalf("got %v, %v", got, err)
		}
	})

	t.Run("same id does not collide", func(t *testing.T) {
		rt := testRuntime()
		a := gplt.NewStateKey[int]("x")
		b := gplt.NewStateKey[int]("x")

		gplt.SetState(rt, a, 1)
		gplt.SetState(rt, b, 2)

		gotA, _ := gplt.GetState(rt, a)
		gotB, _ := gplt.GetState(rt, b)

		if gotA != 1 || gotB != 2 {
			t.Fatalf("got %d, %d, want 1, 2", gotA, gotB)
		}
	})

	t.Run("missing", func(t *testing.T) {
		rt := testRuntime()
		key := gplt.NewStateKey[int]("missing")

		_, ok := gplt.TryGetState(rt, key)
		if ok {
			t.Fatal("TryGetState found a value")
		}

		_, err := gplt.GetState(rt, key)
		if err == nil || !strings.Contains(err.Error(), "missing") {
			t.Fatalf("expected error naming the key, got %v", err)
		}
	})

	t.Run("get or init once", func(t *testing.T) {
		rt := testRuntime()
		key := gplt.NewStateKey[int]("n")
		inits := 0

		want := 11

		for range 3 {
			got := gplt.GetOrInitState(rt, key, func() int {
				inits++
				return want
			})

			if got != want {
				t.Fatalf("got %d, want %d", got, want)
			}
		}

		if inits != 1 {
			t.Fatalf("init ran %d times, want 1", inits)
		}
	})

	t.Run("runtimes are independent", func(t *testing.T) {
		key := gplt.NewStateKey[int]("n")
		a, b := testRuntime(), testRuntime()

		gplt.SetState(a, key, 1)

		_, ok := gplt.TryGetState(b, key)
		if ok {
			t.Fatal("state leaked between runtimes")
		}
	})
}

func TestMapStore(t *testing.T) {
	s := gplt.NewMapStore[int]("count")

	want := 1

	err := s.Set("b", 2)
	if err != nil {
		t.Fatal(err)
	}

	_ = s.Set("a", want)

	err = s.Set("a", "not an int")
	if err == nil || !strings.Contains(err.Error(), "count") {
		t.Fatalf("expected type error naming the store, got %v", err)
	}

	err = s.Set("nil", nil)
	if err != nil {
		t.Fatalf("nil must be accepted: %v", err)
	}

	v, ok := s.Load("nil")
	if !ok || v != 0 {
		t.Fatalf("got %v, %v", v, ok)
	}

	got, err := s.Get("a")
	if err != nil || got != want {
		t.Fatalf("got %v, %v", got, err)
	}

	_, err = s.Get("missing")
	if err == nil || !strings.Contains(err.Error(), "count") {
		t.Fatalf("expected error naming the store, got %v", err)
	}

	if !slices.Equal(s.Keys(), []string{"a", "b", "nil"}) {
		t.Fatalf("keys not sorted: %v", s.Keys())
	}

	if !s.Delete("a") || s.Delete("a") {
		t.Fatal("Delete must report whether the key existed")
	}
}

func TestStores(t *testing.T) {
	rt := testRuntime()
	inits := 0

	init := func() gplt.StoreContainer {
		inits++
		return gplt.NewMapStore[any]("s")
	}

	first := rt.GetOrRegisterStore("s", init)
	second := rt.GetOrRegisterStore("s", init)

	if first != second || inits != 1 {
		t.Fatalf("store must be created once, created %d", inits)
	}

	err := rt.RegisterStore("s", gplt.NewMapStore[any]("s"))
	if err == nil {
		t.Fatal("registering a duplicate id must fail")
	}

	err = rt.UnregisterStore("nope")
	if err == nil {
		t.Fatal("unregistering an unknown id must fail")
	}

	err = rt.UnregisterStore("s")
	if err != nil {
		t.Fatal(err)
	}

	_, ok := rt.TryGetStore("s")
	if ok {
		t.Fatal("store still registered")
	}
}