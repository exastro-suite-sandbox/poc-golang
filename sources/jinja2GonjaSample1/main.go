package main

import (
	"encoding/json"
	"fmt"

	"github.com/nikolalohinski/gonja/v2"
	"github.com/nikolalohinski/gonja/v2/exec"
)

func main() {
	fmt.Printf("start jinja2-gonja sample1\n")

	// パターン１
	j2tmpl, err := gonja.FromString("{{ (chain_sum|int) + 1 }}")
	if err != nil {
		panic(err)
	}

	chain_sum := "1"

	j2cntx := exec.NewContext(map[string]interface{}{"chain_sum": chain_sum})

	chain_sum, err = j2tmpl.ExecuteToString(j2cntx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("chain_sum = %s\n", chain_sum)

	// パターン２
	j2tmpl, err = gonja.FromString("{% if A.start_time %}{{ A.start_time }}{% else %}{{ B.zabbix_clock }}{% endif %}")
	if err != nil {
		panic(err)
	}

	//j2cntx = exec.NewContext(map[string]interface{}{"A.start_time": "2025/09/02", "B.zabbix_clock": "2025/09/03"})
	//j2cntx = exec.NewContext(map[string]interface{}{"A": map[string]interface{}{"start_time": "2025/09/02"}, "B": map[string]interface{}{"zabbix_clock": "2025/09/03"}})
	json_bytes := []byte(`{"A":{"start_time": "2025/09/02"}, "B": {"zabbix_clock": "2025/09/03"}}`)
	var json_map map[string]interface{}
	err = json.Unmarshal(json_bytes, &json_map)
	if err != nil {
		panic(err)
	}

	j2cntx = exec.NewContext(json_map)

	start_time, err := j2tmpl.ExecuteToString(j2cntx)
	if err != nil {
		panic(err)
	}

	fmt.Printf("start_time = %s\n", start_time)
	fmt.Printf("finish jinja2-gonja sample1\n")
}
