package gopher_test

import (
	"fmt"
	"strings"

	"github.com/kytnacode/luaconf/backend"
	"github.com/kytnacode/luaconf/backend/gopher"
)

func ExampleBackend_Expose_functionHandle() {
	b := gopher.New()
	defer func() {
		if err := b.Close(); err != nil {
			panic(err)
		}
	}()

	// Register a destination for the Lua function, not a Go callback.
	var greet func(string) string

	if err := b.Expose("greet", &greet, &backend.ExposeOptions{Handle: true}); err != nil {
		panic(err)
	}

	config := strings.NewReader(`
		local prefix = "Hello, "
		function greet(name)
			return prefix .. name .. "!"
		end
	`)

	if err := b.Source(config); err != nil {
		panic(err)
	}

	// Call the handle while the Lua state is still open.
	fmt.Println(greet("Ada"))
	fmt.Println(greet("Sam"))
	// Output:
	// Hello, Ada!
	// Hello, Sam!
}
