// pongo2を使ってjinja2を処理
// → intフィルターが使えず不適合

package main

import (
	"fmt"

	"github.com/flosch/pongo2/v6"
)

func main() {
	fmt.Printf("start jinja2 sample1\n")
	tpl, err := pongo2.FromString("{{ chain_sum | int + 1 }}")
	if err != nil {
		panic(err)
	}
	chain_sum := "1"
	chain_sum, err = tpl.Execute(pongo2.Context{"chain_sum": chain_sum})
	if err != nil {
		panic(err)
	}
	fmt.Printf("chain_sum:%s\n", chain_sum)
}
