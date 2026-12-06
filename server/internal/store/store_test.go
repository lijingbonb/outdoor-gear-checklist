package store

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestFloatIsWrittenLikeJavaScript(t *testing.T) {

	a, b := 0.1, 0.2

	for _, c := range []struct {
		value float64
		want  string
	}{
		{0.85, "0.85"},
		{1299, "1299"},
		{0, "0"},
		{math.Copysign(0, -1), "0"},
		{1e-7, "1e-7"},
		{1e-6, "0.000001"},
		{1e20, "100000000000000000000"},
		{1e21, "1e+21"},
		{a + b, "0.30000000000000004"},
		{-2.5, "-2.5"},
		{math.MaxFloat64, "1.7976931348623157e+308"},
	} {
		out, err := json.Marshal(Float(c.value))
		if err != nil || string(out) != c.want {
			t.Errorf("%v: got %s, %v; want %s", c.value, out, err, c.want)
		}
	}

	var e Equipment
	if err := json.Unmarshal([]byte(`{"weight":null,"price":1.5}`), &e); err != nil {
		t.Fatal(err)
	}
	if e.Weight != nil || e.Price == nil || float64(*e.Price) != 1.5 {
		t.Fatalf("weight = %v, price = %v", e.Weight, e.Price)
	}
	out, err := json.Marshal(e)
	if err != nil || !strings.Contains(string(out), `"weight":null,"price":1.5`) {
		t.Errorf("got %s, %v", out, err)
	}
}
