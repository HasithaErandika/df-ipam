package fortigate

import (
	"encoding/json"
	"testing"
)

func TestDecimalNumbers(t *testing.T) {
	var s IfaceStat
	if err := json.Unmarshal([]byte(`{"name":"wan1","speed":1000.0,"mask":"24","link":true,"tx_bytes":12.0,"rx_bytes":"34"}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Name != "wan1" || s.Speed != 1000 || s.Mask != 24 || !s.Link || s.TxBytes != 12 || s.RxBytes != 34 {
		t.Fatalf("got %+v", s)
	}
	var c IfaceConfig
	if err := json.Unmarshal([]byte(`{"name":"v20","vlanid":20.0,"estimated-upstream-bandwidth":0.0}`), &c); err != nil || c.VLAN != 20 || c.Name != "v20" {
		t.Fatalf("got %+v, %v", c, err)
	}
}
