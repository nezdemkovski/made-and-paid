package network

import "testing"

func TestOnlyAddressesReachableFromTheInternetArePublic(t *testing.T) {
	for host, want := range map[string]bool{
		"billing.example": true, "Billing.Example.": true, "box.tail1234.ts.net": true, "8.8.8.8": true, "2606:4700::1111": true,
		"mylocal.example": true, "": false, "localhost": false, "umbrel": false, "umbrel.local": false, "Umbrel.LOCAL.": false,
		"app.localhost": false, "nas.home.arpa": false, "box.lan": false, "127.0.0.1": false, "192.168.1.20": false,
		"100.64.0.1": false, "::1": false, "fd00::1": false, "::ffff:10.0.0.1": false,
	} {
		if PublicHost(host) != want {
			t.Errorf("%q: public %t", host, !want)
		}
	}
}
